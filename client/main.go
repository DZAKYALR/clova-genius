package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const (
	otaURL            = "https://api.tenclass.net/xiaozhi/ota/"
	defaultWSURL      = "wss://api.tenclass.net/xiaozhi/v1/"
	userAgent         = "clova-on-a113x/1.6.0"
	frameSamples      = 960  // 60ms @ 16kHz
	frameBytes        = 1920 // 960 * 2 bytes (S16_LE mono)
	preRollMaxFrames  = 6    // 360ms pre-roll so first syllable is never clipped
	dcAlpha           = 0.995
	keyTalk           = 114
	keyVolUp          = 109
	keyVolDown        = 107
	keyMute           = 112
	keyBluetooth      = 111
)

type State int32

const (
	StateStandby State = iota
	StateGreeting
	StateListening
	StateProcessing
	StateSpeaking
	StateFollowUp
	StateGoodbye
	StateMediaPlaying
	StateBluetooth
)

func (s State) String() string {
	switch s {
	case StateStandby:
		return "STANDBY"
	case StateGreeting:
		return "GREETING"
	case StateListening:
		return "LISTENING"
	case StateProcessing:
		return "PROCESSING"
	case StateSpeaking:
		return "SPEAKING"
	case StateFollowUp:
		return "FOLLOWUP"
	case StateGoodbye:
		return "GOODBYE"
	case StateMediaPlaying:
		return "MEDIA_PLAYING"
	case StateBluetooth:
		return "BLUETOOTH"
	default:
		return "UNKNOWN"
	}
}

type OTAResponse struct {
	WebSocket struct {
		URL   string `json:"url"`
		Token string `json:"token"`
	} `json:"websocket"`
	Activation struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"activation"`
	ServerTime struct {
		Timestamp int64 `json:"timestamp"`
	} `json:"server_time"`
}

// ---------- LED Helper ----------

func setLED(color string) {
	_ = exec.Command("/usr/local/bin/clova-led", color).Run()
}

// ---------- Audio Playback (aplay + opus2pcm + volume scaling) ----------

type AudioPlayer struct {
	mu         sync.Mutex
	volume     int32 // 10..100
	mixer      *AudioMixer
	opusCmd    *exec.Cmd
	opusStdin  io.WriteCloser
	streamDone chan struct{}
	playing    atomic.Bool
	lastEndNs  atomic.Int64
}

func NewAudioPlayer() *AudioPlayer {
	p := &AudioPlayer{volume: 60}
	if b, err := os.ReadFile("/etc/xiaozhi/volume"); err == nil {
		if v, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && v >= 10 && v <= 100 {
			p.volume = int32(v)
		}
	}
	p.mixer = NewAudioMixer(p)
	return p
}

func (p *AudioPlayer) Volume() int {
	return int(atomic.LoadInt32(&p.volume))
}

func (p *AudioPlayer) SetVolume(v int) int {
	if v < 10 {
		v = 10
	}
	if v > 100 {
		v = 100
	}
	atomic.StoreInt32(&p.volume, int32(v))
	_ = os.WriteFile("/etc/xiaozhi/volume", []byte(fmt.Sprintf("%d\n", v)), 0644)
	return v
}

func (p *AudioPlayer) AdjustVolume(delta int) int {
	for {
		old := atomic.LoadInt32(&p.volume)
		nv := old + int32(delta)
		if nv < 10 {
			nv = 10
		}
		if nv > 100 {
			nv = 100
		}
		if atomic.CompareAndSwapInt32(&p.volume, old, nv) {
			_ = os.WriteFile("/etc/xiaozhi/volume", []byte(fmt.Sprintf("%d\n", nv)), 0644)
			return int(nv)
		}
	}
}

func (p *AudioPlayer) gainFactor() float64 {
	v := float64(p.Volume()) / 100.0
	return math.Pow(v, 1.5)
}

func scalePCM16InPlace(buf []byte, gain float64) {
	if gain >= 0.995 {
		return
	}
	n := len(buf) &^ 1
	for i := 0; i < n; i += 2 {
		s := int16(binary.LittleEndian.Uint16(buf[i : i+2]))
		v := math.Round(float64(s) * gain)
		if v > 32767 {
			v = 32767
		} else if v < -32768 {
			v = -32768
		}
		binary.LittleEndian.PutUint16(buf[i:i+2], uint16(int16(v)))
	}
}

func (p *AudioPlayer) StartStream() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.opusStdin != nil {
		return nil
	}
	opusCmd := exec.Command("/usr/bin/opus2pcm")
	opusIn, err := opusCmd.StdinPipe()
	if err != nil {
		return err
	}
	opusOut, err := opusCmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := opusCmd.Start(); err != nil {
		return err
	}

	done := make(chan struct{})
	p.opusCmd = opusCmd
	p.opusStdin = opusIn
	p.streamDone = done
	p.playing.Store(true)

	go func() {
		defer close(done)
		buf := make([]byte, 7680)
		for {
			n, rerr := opusOut.Read(buf)
			if n > 0 {
				if werr := p.mixer.aiQ.Write(nil, buf[:n]); werr != nil {
					break
				}
			}
			if rerr != nil {
				break
			}
		}
		_ = opusCmd.Wait()
		p.mixer.DrainAIGraceful(8 * time.Second)
		p.lastEndNs.Store(time.Now().UnixNano())
		p.playing.Store(false)
	}()
	return nil
}

func (p *AudioPlayer) WriteOpus(frame []byte) error {
	p.mu.Lock()
	in := p.opusStdin
	p.mu.Unlock()
	if in == nil {
		if err := p.StartStream(); err != nil {
			return err
		}
		p.mu.Lock()
		in = p.opusStdin
		p.mu.Unlock()
		if in == nil {
			return errors.New("opus stdin nil")
		}
	}
	var hdr [2]byte
	binary.LittleEndian.PutUint16(hdr[:], uint16(len(frame)))
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.opusStdin == nil {
		return nil
	}
	if _, err := p.opusStdin.Write(hdr[:]); err != nil {
		return err
	}
	_, err := p.opusStdin.Write(frame)
	return err
}

// StopStream gracefully drains remaining audio and waits for playback to finish.
func (p *AudioPlayer) StopStream() {
	p.mu.Lock()
	in := p.opusStdin
	done := p.streamDone
	p.opusStdin = nil
	p.opusCmd = nil
	p.streamDone = nil
	p.mu.Unlock()

	if in != nil {
		_ = in.Close()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(15 * time.Second):
		}
	}
	p.lastEndNs.Store(time.Now().UnixNano())
	p.playing.Store(false)
}

// AbortStream immediately kills AI playback (for barge-in on button O or mute).
func (p *AudioPlayer) AbortStream() {
	p.mu.Lock()
	in := p.opusStdin
	oc := p.opusCmd
	done := p.streamDone
	p.opusStdin = nil
	p.opusCmd = nil
	p.streamDone = nil
	p.mu.Unlock()

	if in != nil {
		_ = in.Close()
	}
	if oc != nil && oc.Process != nil {
		_ = oc.Process.Kill()
	}
	p.mixer.aiQ.Clear()
	p.mixer.FlushHardware()
	if done != nil {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
	p.lastEndNs.Store(time.Now().UnixNano())
	p.playing.Store(false)
}

func (p *AudioPlayer) PlayRaw48kStereo(raw []byte) error {
	if len(raw) == 0 {
		return nil
	}
	p.AbortStream()
	p.playing.Store(true)
	defer func() {
		p.lastEndNs.Store(time.Now().UnixNano())
		p.playing.Store(false)
	}()
	if err := p.mixer.aiQ.Write(nil, raw); err != nil {
		return err
	}
	p.mixer.DrainAIGraceful(10 * time.Second)
	return nil
}

func genTone48kStereo(freqs []float64, durMs int, amp float64) []byte {
	const sr = 48000
	perTone := (sr * durMs) / 1000
	out := make([]byte, len(freqs)*perTone*4)
	off := 0
	for _, f := range freqs {
		for i := 0; i < perTone; i++ {
			env := 1.0
			fade := sr / 100 // 10ms fade
			if i < fade {
				env = float64(i) / float64(fade)
			} else if i > perTone-fade {
				env = float64(perTone-i) / float64(fade)
			}
			v := int16(amp * env * math.Sin(2*math.Pi*f*float64(i)/float64(sr)))
			binary.LittleEndian.PutUint16(out[off:off+2], uint16(v))
			binary.LittleEndian.PutUint16(out[off+2:off+4], uint16(v))
			off += 4
		}
	}
	return out
}

func (p *AudioPlayer) PlayPip(f1, f2 float64, ms int) {
	if f2 > 0 {
		_ = p.PlayRaw48kStereo(genTone48kStereo([]float64{f1, f2}, ms, 6000))
	} else {
		_ = p.PlayRaw48kStereo(genTone48kStereo([]float64{f1}, ms, 5000))
	}
}

func (p *AudioPlayer) RecentlyPlayed(d time.Duration) bool {
	if p.playing.Load() || p.mixer.AIRecentlyPlayed(d) {
		return true
	}
	last := p.lastEndNs.Load()
	if last == 0 {
		return false
	}
	return time.Since(time.Unix(0, last)) < d
}

// ---------- DC Blocker + Gain ----------

type DCBlocker struct {
	prevIn  float64
	prevOut float64
	gain    float64
}

func (d *DCBlocker) Process(in []byte, out []byte) float64 {
	n := len(in) / 2
	var sumSq float64
	for i := 0; i < n; i++ {
		x := float64(int16(binary.LittleEndian.Uint16(in[i*2 : i*2+2])))
		y := x - d.prevIn + dcAlpha*d.prevOut
		d.prevIn = x
		d.prevOut = y
		scaled := y * d.gain
		if scaled > 32767 {
			scaled = 32767
		} else if scaled < -32768 {
			scaled = -32768
		}
		s := int16(math.Round(scaled))
		binary.LittleEndian.PutUint16(out[i*2:i*2+2], uint16(s))
		sumSq += float64(s) * float64(s)
	}
	return math.Sqrt(sumSq / float64(n))
}

// ---------- Identity & OTA ----------

func readDeviceID(iface string) string {
	if b, err := os.ReadFile("/etc/xiaozhi/device_id"); err == nil {
		if s := strings.ToLower(strings.TrimSpace(string(b))); len(s) == 17 {
			return s
		}
	}
	if b, err := os.ReadFile(filepath.Join("/sys/class/net", iface, "address")); err == nil {
		if s := strings.ToLower(strings.TrimSpace(string(b))); len(s) == 17 {
			return s
		}
	}
	return "00:00:00:00:00:00"
}

func readClientID() string {
	for _, p := range []string{"/etc/xiaozhi/client-id", "/etc/xiaozhi-client-id"} {
		if b, err := os.ReadFile(p); err == nil {
			if s := strings.TrimSpace(string(b)); s != "" {
				return s
			}
		}
	}
	return "clova-on-default"
}

func syncClockHTTP() {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Head("https://api.tenclass.net/xiaozhi/ota/")
	if err != nil {
		return
	}
	_ = resp.Body.Close()
	if hdr := resp.Header.Get("Date"); hdr != "" {
		if t, err := http.ParseTime(hdr); err == nil {
			_ = exec.Command("date", "-u", "-s", t.UTC().Format("2006-01-02 15:04:05")).Run()
			fmt.Printf("[TIME] Jam disinkronkan via HTTP: %s UTC\n", t.UTC().Format("2006-01-02 15:04:05"))
		}
	}
}

func checkOTA(deviceID, clientID string) (*OTAResponse, error) {
	serial := "CLOVA-" + strings.ToUpper(strings.ReplaceAll(deviceID, ":", ""))
	payload := map[string]any{
		"version":         2,
		"mac_address":     deviceID,
		"uuid":            clientID,
		"serial_number":   serial,
		"chip_model_name": "a113x",
		"application": map[string]any{
			"name":    "clova-on",
			"version": "1.6.0",
		},
		"board": map[string]any{
			"type": "clova-on",
			"name": "clova-on",
			"mac":  deviceID,
		},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", otaURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Device-Id", deviceID)
	req.Header.Set("Client-Id", clientID)
	req.Header.Set("Serial-Number", serial)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Activation-Version", "1")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("OTA HTTP %d", resp.StatusCode)
	}
	var out OTAResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out.WebSocket.URL == "" {
		out.WebSocket.URL = defaultWSURL
	}
	return &out, nil
}

// ---------- Main Clova Client Controller ----------

type ClovaApp struct {
	iface     string
	deviceID  string
	clientID  string
	wsURL     string
	wsToken   string
	player    *AudioPlayer
	media     *MediaPlayer
	genius    *GeniusPlaneClient
	greetRaw  []byte
	byeRaw    []byte

	stateInt           atomic.Int32
	micMuted           atomic.Bool
	btBusy             atomic.Bool
	btMuted            atomic.Bool
	btActive           atomic.Bool
	pendingBTAction    atomic.Int32 // 1 = enable BT after TTS stop, -1 = disable BT
	mediaStartedInSess atomic.Int32 // 1 = media.play_url / resume triggered during active voice turn
	goodbyeLock        atomic.Bool

	wsMu      sync.Mutex
	wsConn    *websocket.Conn
	sessionID string
	wsWriteMu sync.Mutex
	wsCancel  context.CancelFunc

	// Session timing & counters
	stateSinceNs atomic.Int64
	turnsInSess  atomic.Int32

	// Settings
	idleStandbySec int
	wakeWaitMs     int
	silenceMs      int
	maxUtteranceMs int
	micGain        float64

	// Channels
	wakeCh   chan string
	btnOCh   chan struct{}
	btVolCh  chan int
	opusTxCh chan []byte
	pcmEncIn io.WriteCloser
	pcmEncMu sync.Mutex
}

func (a *ClovaApp) startBTVolumeWorker() {
	go func() {
		var pending int
		var hasPending bool
		timer := time.NewTimer(time.Hour)
		timer.Stop()
		for {
			select {
			case v := <-a.btVolCh:
				pending = v
				hasPending = true
				timer.Reset(100 * time.Millisecond)
			case <-timer.C:
				if hasPending {
					hasPending = false
					_ = exec.Command("/opt/bt/bin/clova-bt-ctl", "volume", strconv.Itoa(pending)).Run()
				}
			}
		}
	}()
}

func (a *ClovaApp) queueBTVolume(v int) {
	select {
	case a.btVolCh <- v:
	default:
		select {
		case <-a.btVolCh:
		default:
		}
		a.btVolCh <- v
	}
}

func (a *ClovaApp) State() State {
	return State(a.stateInt.Load())
}

func (a *ClovaApp) setMasterVolume(v int) int {
	nv := a.player.SetVolume(v)
	fmt.Printf("[VOL] Master volume -> %d%%\n", nv)
	if a.btActive.Load() {
		a.btMuted.Store(false)
		a.queueBTVolume(nv)
	}
	return nv
}

func (a *ClovaApp) adjustMasterVolume(delta int) int {
	nv := a.player.AdjustVolume(delta)
	fmt.Printf("[VOL] Master volume (%+d) -> %d%%\n", delta, nv)
	if a.btActive.Load() {
		a.btMuted.Store(false)
		a.queueBTVolume(nv)
	}
	return nv
}

func (a *ClovaApp) getDeviceStatus() map[string]any {
	ms := a.media.Status()
	return map[string]any{
		"ok":        true,
		"device_id": a.deviceID,
		"name":      "clova-on-plus",
		"state":     a.State().String(),
		"volume":    a.player.Volume(),
		"mic_muted": a.micMuted.Load(),
		"bluetooth": a.btActive.Load(),
		"media":     ms,
	}
}

func (a *ClovaApp) returnToIdleState() {
	if a.btActive.Load() {
		a.player.mixer.SetSuspended(true)
		_ = exec.Command("/opt/bt/bin/clova-bt-ctl", "resume-audio").Run()
		a.setState(StateBluetooth)
		return
	}
	// Auto-resume ONLY if media was temporarily paused due to a voice interrupt
	// (explicit stop or explicit user pause NEVER auto-resumes!)
	if a.media.IsActive() {
		if a.media.IsInterruptPaused() {
			a.media.InterruptResume()
			a.setState(StateMediaPlaying)
			return
		}
		if a.media.IsUserPaused() {
			a.setState(StateStandby)
			return
		}
		a.media.ReleasePreHold()
		a.setState(StateMediaPlaying)
		return
	}
	a.setState(StateStandby)
}

func (a *ClovaApp) enterMediaPlayingFromSession(reason string) {
	fmt.Printf("[ARBIT] %s -> tutup sesi AI & masuk MEDIA_PLAYING\n", reason)
	a.mediaStartedInSess.Store(0)
	a.closeWS()
	a.media.ReleasePreHold()
	a.setState(StateMediaPlaying)
}

func (a *ClovaApp) startGeniusMedia(url, title, kind string) error {
	// Automatically exit Bluetooth mode if active so Genius media takes over speaker cleanly
	a.ensureExitBluetoothForGenius()

	st := a.State()
	// If AI is currently processing or speaking its short confirmation ("Oke, memutar..."),
	// buffer the stream silently (preHold=true) and hand off cleanly right on TTS:stop.
	if st == StateProcessing || st == StateSpeaking || st == StateGreeting {
		a.mediaStartedInSess.Store(1)
		if err := a.media.PlayURL(url, title, kind, true); err != nil {
			a.mediaStartedInSess.Store(0)
			return err
		}
		// Safety watchdog: if Tenclass sends no TTS within 5s, release hold & enter MEDIA_PLAYING anyway
		go func() {
			time.Sleep(5 * time.Second)
			if a.mediaStartedInSess.Load() == 1 && a.media.IsActive() {
				cur := a.State()
				if cur != StateSpeaking {
					a.enterMediaPlayingFromSession("watchdog media.play_url")
				}
			}
		}()
		return nil
	}

	// If in FollowUp / Listening / Standby / MediaPlaying (e.g. slow async YouTube resolve or console trigger),
	// immediately close any lingering AI session and enter MEDIA_PLAYING!
	a.mediaStartedInSess.Store(0)
	a.player.AbortStream()
	a.closeWS()
	if err := a.media.PlayURL(url, title, kind, false); err != nil {
		return err
	}
	a.setState(StateMediaPlaying)
	return nil
}

func (a *ClovaApp) stopGeniusMedia(emitEvent bool) {
	a.mediaStartedInSess.Store(0)
	a.media.Stop(emitEvent)
	if a.State() == StateMediaPlaying {
		a.setState(StateStandby)
	}
}

func (a *ClovaApp) pauseGeniusMedia() bool {
	a.mediaStartedInSess.Store(0)
	ok := a.media.Pause()
	if ok && a.State() == StateMediaPlaying {
		a.setState(StateStandby)
	}
	return ok
}

func (a *ClovaApp) resumeGeniusMedia() bool {
	st := a.State()
	if st == StateProcessing || st == StateSpeaking || st == StateGreeting {
		if a.media.Resume(true) {
			a.mediaStartedInSess.Store(1)
			return true
		}
		return false
	}
	if a.media.Resume(false) {
		a.closeWS()
		a.setState(StateMediaPlaying)
		return true
	}
	return false
}

func (a *ClovaApp) setState(st State) {
	prev := State(a.stateInt.Swap(int32(st)))
	a.stateSinceNs.Store(time.Now().UnixNano())
	if prev != st {
		fmt.Printf("[STATE] %s -> %s\n", prev, st)
	}
	switch st {
	case StateStandby:
		a.player.mixer.SetDuckTarget(1.0)
		if a.micMuted.Load() {
			setLED("red")
		} else {
			setLED("green")
		}
	case StateMediaPlaying:
		a.player.mixer.SetDuckTarget(1.0)
		setLED("cyan")
	case StateGreeting, StateSpeaking, StateGoodbye:
		a.player.mixer.SetDuckTarget(0.0)
		setLED("cyan")
	case StateListening:
		a.player.mixer.SetDuckTarget(0.0)
		setLED("blue")
	case StateProcessing:
		a.player.mixer.SetDuckTarget(0.0)
		setLED("yellow")
	case StateFollowUp:
		a.player.mixer.SetDuckTarget(0.0)
		setLED("magenta")
	case StateBluetooth:
		a.player.mixer.SetDuckTarget(0.0)
		setLED("cyan")
	}
}

func (a *ClovaApp) sendWSJSON(msg map[string]any) error {
	a.wsMu.Lock()
	conn := a.wsConn
	sid := a.sessionID
	a.wsMu.Unlock()
	if conn == nil {
		return errors.New("ws not connected")
	}
	if _, ok := msg["session_id"]; !ok && sid != "" {
		msg["session_id"] = sid
	}
	a.wsWriteMu.Lock()
	defer a.wsWriteMu.Unlock()
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return conn.WriteJSON(msg)
}

func (a *ClovaApp) sendWSBinary(frame []byte) error {
	a.wsMu.Lock()
	conn := a.wsConn
	a.wsMu.Unlock()
	if conn == nil {
		return nil
	}
	a.wsWriteMu.Lock()
	defer a.wsWriteMu.Unlock()
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return conn.WriteMessage(websocket.BinaryMessage, frame)
}

func (a *ClovaApp) closeWS() {
	a.wsMu.Lock()
	conn := a.wsConn
	cancel := a.wsCancel
	a.wsConn = nil
	a.sessionID = ""
	a.wsCancel = nil
	a.wsMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if conn != nil {
		a.wsWriteMu.Lock()
		_ = conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "standby"))
		_ = conn.Close()
		a.wsWriteMu.Unlock()
		fmt.Println("[WS] Koneksi ditutup bersih (standby)")
	}
}

func (a *ClovaApp) ensureWSConnected() error {
	a.wsMu.Lock()
	if a.wsConn != nil {
		a.wsMu.Unlock()
		return nil
	}
	a.wsMu.Unlock()

	dialer := websocket.Dialer{HandshakeTimeout: 8 * time.Second}
	hdr := http.Header{}
	if a.wsToken != "" {
		hdr.Set("Authorization", "Bearer "+a.wsToken)
	}
	hdr.Set("Protocol-Version", "1")
	hdr.Set("Device-Id", a.deviceID)
	hdr.Set("Client-Id", a.clientID)

	t0 := time.Now()
	conn, resp, err := dialer.Dial(a.wsURL, hdr)
	if err != nil {
		// Refresh OTA token once on auth failure
		if resp != nil && (resp.StatusCode == 401 || resp.StatusCode == 403) {
			if ota, oerr := checkOTA(a.deviceID, a.clientID); oerr == nil && ota.WebSocket.URL != "" {
				a.wsURL = ota.WebSocket.URL
				a.wsToken = ota.WebSocket.Token
				if a.wsToken != "" {
					hdr.Set("Authorization", "Bearer "+a.wsToken)
				}
				conn, _, err = dialer.Dial(a.wsURL, hdr)
			}
		}
		if err != nil {
			return err
		}
	}

	hello := map[string]any{
		"type":      "hello",
		"version":   1,
		"transport": "websocket",
		"features": map[string]any{
			"mcp": true,
		},
		"audio_params": map[string]any{
			"format":         "opus",
			"sample_rate":    16000,
			"channels":       1,
			"frame_duration": 60,
		},
	}
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := conn.WriteJSON(hello); err != nil {
		_ = conn.Close()
		return err
	}

	// Wait for hello ack from Tenclass
	_ = conn.SetReadDeadline(time.Now().Add(8 * time.Second))
	var sid string
	for {
		mt, raw, err := conn.ReadMessage()
		if err != nil {
			_ = conn.Close()
			return fmt.Errorf("hello ack: %w", err)
		}
		if mt == websocket.TextMessage {
			var m map[string]any
			if json.Unmarshal(raw, &m) == nil && m["type"] == "hello" {
				if s, ok := m["session_id"].(string); ok {
					sid = s
				}
				break
			}
		}
	}
	_ = conn.SetReadDeadline(time.Time{})

	ctx, cancel := context.WithCancel(context.Background())
	a.wsMu.Lock()
	a.wsConn = conn
	a.sessionID = sid
	a.wsCancel = cancel
	a.wsMu.Unlock()

	fmt.Printf("[WS] Handshake OK on-demand (%dms)\n", time.Since(t0).Milliseconds())

	// Keepalive Ping loop (every 20s while active session is open)
	go func(c *websocket.Conn, cx context.Context) {
		tk := time.NewTicker(20 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-cx.Done():
				return
			case <-tk.C:
				a.wsWriteMu.Lock()
				_ = c.SetWriteDeadline(time.Now().Add(3 * time.Second))
				err := c.WriteMessage(websocket.PingMessage, nil)
				a.wsWriteMu.Unlock()
				if err != nil {
					return
				}
			}
		}
	}(conn, ctx)

	// WS Receiver loop
	go a.wsReadLoop(conn)
	return nil
}

func (a *ClovaApp) wsReadLoop(conn *websocket.Conn) {
	var opusFrames int
	for {
		mt, raw, err := conn.ReadMessage()
		if err != nil {
			a.wsMu.Lock()
			isCurrent := (a.wsConn == conn)
			if isCurrent {
				a.wsConn = nil
				a.sessionID = ""
				if a.wsCancel != nil {
					a.wsCancel()
					a.wsCancel = nil
				}
			}
			a.wsMu.Unlock()
			if isCurrent {
				st := a.State()
				if st != StateStandby && st != StateGoodbye && st != StateBluetooth && st != StateMediaPlaying {
					fmt.Printf("[WS] Koneksi selesai/terputus saat %s -> kembali idle\n", st)
					a.player.StopStream()
					a.returnToIdleState()
				}
			}
			return
		}

		if mt == websocket.BinaryMessage {
			opusFrames++
			if a.State() == StateSpeaking || a.State() == StateProcessing || a.State() == StateListening {
				if a.State() != StateSpeaking {
					a.setState(StateSpeaking)
				}
				_ = a.player.WriteOpus(raw)
			}
			continue
		}

		var m map[string]any
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		typ, _ := m["type"].(string)
		switch typ {
		case "stt":
			text, _ := m["text"].(string)
			fmt.Printf("[ANDA (STT)] %s\n", text)
			if a.State() == StateListening {
				a.setState(StateProcessing)
			}
		case "llm":
			emo, _ := m["emotion"].(string)
			txt, _ := m["text"].(string)
			fmt.Printf("[XIAOZHI (LLM)] %s %s\n", emo, txt)
		case "mcp":
			go a.handleDeviceMCP(m["payload"])
		case "tts":
			state, _ := m["state"].(string)
			switch state {
			case "start":
				opusFrames = 0
				a.turnsInSess.Add(1)
				a.setState(StateSpeaking)
				_ = a.player.StartStream()
				fmt.Println("[XIAOZHI (TTS:start)]")
			case "sentence_start":
				txt, _ := m["text"].(string)
				fmt.Printf("[XIAOZHI (TTS:sentence_start)] %s\n", txt)
			case "stop":
				a.player.StopStream()
				fmt.Printf("[XIAOZHI (TTS:stop)] (frames=%d)\n", opusFrames)
				// 1. If voice command requested Bluetooth ON, switch cleanly right after confirmation TTS!
				if a.pendingBTAction.Swap(0) == 1 {
					a.closeWS()
					go a.setBluetoothMode(true)
					continue
				}
				// 2. If radio/music/playlist was started or resumed during this turn,
				// immediately close AI conversation and enter MEDIA_PLAYING (no FOLLOWUP mic open!).
				if a.mediaStartedInSess.Swap(0) != 0 && a.media.IsActive() {
					a.enterMediaPlayingFromSession("perintah putar/lanjutkan media selesai")
					continue
				}
				// Wait 450ms echo guard after speaker finishes draining before opening follow-up
				time.Sleep(450 * time.Millisecond)
				if a.State() == StateSpeaking {
					a.setState(StateFollowUp)
				}
			}
		case "goodbye":
			fmt.Println("[WS] Server mengirim goodbye")
			a.player.StopStream()
			a.closeWS()
			a.returnToIdleState()
		}
	}
}

func (a *ClovaApp) beginListening(reason string, preRoll [][]byte) {
	if err := a.sendWSJSON(map[string]any{
		"type":  "listen",
		"state": "start",
		"mode":  "auto",
	}); err != nil {
		fmt.Printf("[MIC] Gagal kirim listen/start: %v\n", err)
		a.closeWS()
		a.setState(StateStandby)
		return
	}
	fmt.Printf("[MIC] Mulai mendengar (%s)\n", reason)
	a.setState(StateListening)
	// Flush pre-roll frames so first syllable is preserved
	for _, fr := range preRoll {
		a.writePCMToOpus(fr)
	}
}

func (a *ClovaApp) startSession(withGreeting bool, reason string) {
	if a.micMuted.Load() {
		return
	}
	a.mediaStartedInSess.Store(0)
	// 1. Pause Genius media cleanly BEFORE opening mic (temporary interrupt pause -> auto-resumes if not stopped)
	if a.media.IsActive() && !a.media.IsUserPaused() {
		a.media.InterruptPause()
	}
	// 2. If currently in Bluetooth mode, temporarily pause BT audio output so AI voice can speak cleanly
	if a.btActive.Load() {
		fmt.Println("[BT] Jeda sementara audio Bluetooth untuk perintah suara ...")
		_ = exec.Command("/opt/bt/bin/clova-bt-ctl", "pause-audio").Run()
		a.player.mixer.SetSuspended(false)
	}
	a.turnsInSess.Store(0)
	a.setState(StateGreeting)

	// Connect WebSocket on-demand IN PARALLEL with instant greeting audio!
	wsErrCh := make(chan error, 1)
	go func() {
		wsErrCh <- a.ensureWSConnected()
	}()

	if withGreeting && len(a.greetRaw) > 0 {
		fmt.Println("[GREET] Memutar sapaan instan ('Iya?')")
		_ = a.player.PlayRaw48kStereo(a.greetRaw)
		time.Sleep(350 * time.Millisecond) // clean room reverberation guard so mic NEVER hears own "Iya?"
	} else {
		a.player.PlayPip(740, 980, 55)
		time.Sleep(250 * time.Millisecond)
	}

	if err := <-wsErrCh; err != nil {
		fmt.Printf("[WS] Gagal koneksi on-demand: %v\n", err)
		setLED("yellow")
		time.Sleep(800 * time.Millisecond)
		a.returnToIdleState()
		return
	}

	if a.State() != StateGreeting {
		return
	}
	a.beginListening(reason, nil)
}

func (a *ClovaApp) endSessionWithGoodbye(reason string) {
	st := a.State()
	if st == StateStandby || st == StateGoodbye || st == StateBluetooth || st == StateMediaPlaying {
		return
	}
	if !a.goodbyeLock.CompareAndSwap(false, true) {
		return
	}
	defer a.goodbyeLock.Store(false)

	// If media was interrupted solely for a quick voice question, skip long goodbye so music resumes crisply!
	if a.media.IsInterruptPaused() {
		fmt.Printf("[CONV] %s -> tutup sesi & lanjutkan media\n", reason)
		a.closeWS()
		a.returnToIdleState()
		return
	}
	fmt.Printf("[CONV] %s -> memutar sapaan penutup & kembali idle\n", reason)
	a.setState(StateGoodbye)
	if len(a.byeRaw) > 0 {
		_ = a.player.PlayRaw48kStereo(a.byeRaw)
	} else {
		a.player.PlayPip(660, 440, 80)
	}
	a.closeWS()
	time.Sleep(250 * time.Millisecond)
	a.returnToIdleState()
}

func (a *ClovaApp) ensureExitBluetoothForGenius() {
	if !a.btActive.Load() {
		return
	}
	fmt.Println("[BT] Media Genius diminta -> otomatis keluar mode Bluetooth ...")
	a.btActive.Store(false)
	a.btMuted.Store(false)
	_ = exec.Command("/opt/bt/bin/clova-bt-ctl", "stop").Run()
	a.player.mixer.SetSuspended(false)
	if a.State() == StateBluetooth {
		a.setState(StateStandby)
	}
}

func (a *ClovaApp) setBluetoothMode(enable bool) {
	if !a.btBusy.CompareAndSwap(false, true) {
		fmt.Println("[BT] Transisi Bluetooth sedang berjalan, abaikan tekan ganda")
		return
	}
	defer a.btBusy.Store(false)

	if enable {
		if a.btActive.Load() {
			return
		}
		fmt.Println("[BT] Masuk mode Bluetooth Speaker (Clova ON+) ...")
		a.btMuted.Store(false)
		a.media.Stop(true) // stop Genius music cleanly before BT takes speaker
		a.setState(StateBluetooth)
		a.player.AbortStream()
		a.closeWS()
		// Play rising tone BEFORE releasing mixer & starting bluealsa-aplay
		a.player.PlayPip(523, 880, 90)
		a.player.mixer.SetSuspended(true)
		out, err := exec.Command("/opt/bt/bin/clova-bt-ctl", "start").CombinedOutput()
		if err != nil {
			fmt.Printf("[BT] Gagal aktifkan Bluetooth: %v (%s)\n", err, strings.TrimSpace(string(out)))
			_ = exec.Command("/opt/bt/bin/clova-bt-ctl", "stop").Run()
			a.player.mixer.SetSuspended(false)
			a.player.PlayPip(440, 330, 90)
			a.setState(StateStandby)
			return
		}
		a.btActive.Store(true)
		fmt.Println("[BT] Bluetooth Speaker aktif! Pair ke 'Clova ON+' (tahan tombol BT atau ucapkan 'Alexa, matikan bluetooth' untuk keluar)")
	} else {
		if !a.btActive.Load() && a.State() != StateBluetooth {
			return
		}
		fmt.Println("[BT] Keluar mode Bluetooth Speaker -> kembali ke Xiaozhi ...")
		a.btActive.Store(false)
		a.btMuted.Store(false)
		_ = exec.Command("/opt/bt/bin/clova-bt-ctl", "stop").Run()
		a.player.mixer.SetSuspended(false)
		if a.State() == StateBluetooth {
			a.player.PlayPip(784, 523, 80)
			a.setState(StateStandby)
		}
		fmt.Println("[BT] Kembali ke mode Xiaozhi STANDBY")
	}
}

func (a *ClovaApp) toggleBluetoothMode() {
	a.setBluetoothMode(!a.btActive.Load())
}

// ---------- Persistent pcm2opus Encoder ----------

func (a *ClovaApp) startPCM2Opus() error {
	cmd := exec.Command("/usr/bin/pcm2opus")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	a.pcmEncMu.Lock()
	a.pcmEncIn = in
	a.pcmEncMu.Unlock()

	go func() {
		var hdr [2]byte
		for {
			if _, err := io.ReadFull(out, hdr[:]); err != nil {
				return
			}
			ln := binary.LittleEndian.Uint16(hdr[:])
			if ln == 0 || ln > 4096 {
				continue
			}
			frame := make([]byte, ln)
			if _, err := io.ReadFull(out, frame); err != nil {
				return
			}
			if a.State() == StateListening {
				_ = a.sendWSBinary(frame)
			}
		}
	}()
	return nil
}

func (a *ClovaApp) writePCMToOpus(pcm []byte) {
	a.pcmEncMu.Lock()
	in := a.pcmEncIn
	a.pcmEncMu.Unlock()
	if in != nil {
		_, _ = in.Write(pcm)
	}
}

// ---------- Button Listener (/dev/input/event0) ----------

func (a *ClovaApp) startButtonListener() {
	go func() {
		f, err := os.Open("/dev/input/event0")
		if err != nil {
			fmt.Printf("[BTN] Gagal buka /dev/input/event0: %v\n", err)
			return
		}
		defer f.Close()
		fmt.Println("[BTN] Listener tombol fisik aktif (/dev/input/event0)")
		// aarch64 struct input_event = 24 bytes (tv_sec 8, tv_usec 8, type 2, code 2, value 4)
		ev := make([]byte, 24)
		var btHoldMu sync.Mutex
		var btPressed bool
		var btHoldGen uint64
		var lastOtherKeyTime time.Time

		var talkClickMu sync.Mutex
		var talkClicks int
		var talkClickGen uint64

		handleTalkSingle := func() {
			st := a.State()
			if st == StateBluetooth || st == StateStandby || st == StateMediaPlaying {
				fmt.Printf("[BTN] Tombol 'o' (single-click saat %s) -> Mulai sesi percakapan\n", st)
				go a.startSession(false, "button_o_single")
			} else if st == StateSpeaking {
				fmt.Println("[BTN] Tombol 'o' (single-click) -> Interupsi TTS & mulai mendengar")
				_ = a.sendWSJSON(map[string]any{"type": "abort", "reason": "wake_word_detected"})
				a.player.AbortStream()
				time.Sleep(150 * time.Millisecond)
				a.beginListening("button_interrupt", nil)
			} else if st == StateFollowUp {
				fmt.Println("[BTN] Tombol 'o' (single-click) -> Lanjut mendengar")
				a.beginListening("button_followup", nil)
			} else if st == StateListening {
				// Guard against accidental quick tap right after entering listening
				if time.Since(time.Unix(0, a.stateSinceNs.Load())) >= 800*time.Millisecond {
					fmt.Println("[BTN] Tombol 'o' (single-click) -> Stop mendengar")
					_ = a.sendWSJSON(map[string]any{"type": "listen", "state": "stop"})
					a.setState(StateProcessing)
				}
			}
		}

		// K10-style Double-Click 'O': permanently stop media, abort active TTS, and enter LISTENING!
		handleTalkDouble := func() {
			fmt.Println("[BTN] Tombol 'o' (DOUBLE-CLICK) -> Hentikan media permanen, batalkan TTS, masuk LISTENING!")
			a.stopGeniusMedia(true) // permanent stop (NEVER auto-resumes!)
			if a.btActive.Load() {
				_ = exec.Command("/opt/bt/bin/clova-bt-ctl", "pause-audio").Run()
				a.player.mixer.SetSuspended(false)
			}
			a.player.AbortStream()
			st := a.State()
			if st == StateSpeaking || st == StateProcessing || st == StateFollowUp || st == StateListening {
				_ = a.sendWSJSON(map[string]any{"type": "abort", "reason": "wake_word_detected"})
				time.Sleep(150 * time.Millisecond)
				a.beginListening("double_click_o", nil)
				return
			}
			go a.startSession(false, "double_click_o")
		}

		for {
			if _, err := io.ReadFull(f, ev); err != nil {
				time.Sleep(200 * time.Millisecond)
				continue
			}
			evType := binary.LittleEndian.Uint16(ev[16:18])
			code := binary.LittleEndian.Uint16(ev[18:20])
			val := int32(binary.LittleEndian.Uint32(ev[20:24]))
			if evType != 1 { // EV_KEY only
				continue
			}
			// Handle Bluetooth button (keycode=111) with 500ms hold debounce so resistor-ladder
			// ADC voltage transitions from +/-/mute NEVER falsely disconnect Bluetooth!
			if code == keyBluetooth {
				btHoldMu.Lock()
				if val == 1 {
					if time.Since(lastOtherKeyTime) < 600*time.Millisecond {
						fmt.Println("[BTN] Abaikan bounce ADC keycode=111 sesaat setelah tombol lain")
						btHoldMu.Unlock()
						continue
					}
					btPressed = true
					btHoldGen++
					myGen := btHoldGen
					btHoldMu.Unlock()
					go func(gen uint64) {
						time.Sleep(500 * time.Millisecond)
						btHoldMu.Lock()
						stillHeld := btPressed && btHoldGen == gen
						if stillHeld {
							btPressed = false
							btHoldGen++
						}
						btHoldMu.Unlock()
						if stillHeld {
							fmt.Println("[BTN] Tombol Bluetooth ditahan (>=500ms) -> toggle mode Bluetooth")
							a.toggleBluetoothMode()
						}
					}(myGen)
				} else if val == 0 {
					btPressed = false
					btHoldGen++
					btHoldMu.Unlock()
				} else {
					btHoldMu.Unlock()
				}
				continue
			}
			if val != 1 { // Press only for other buttons
				continue
			}
			// Any other physical key press cancels pending BT hold & sets 600ms bounce guard
			btHoldMu.Lock()
			lastOtherKeyTime = time.Now()
			btPressed = false
			btHoldGen++
			btHoldMu.Unlock()

			switch code {
			case keyTalk:
				talkClickMu.Lock()
				talkClicks++
				talkClickGen++
				clicks := talkClicks
				gen := talkClickGen
				if clicks >= 2 {
					talkClicks = 0
					talkClickMu.Unlock()
					go handleTalkDouble()
				} else {
					talkClickMu.Unlock()
					go func(myGen uint64) {
						time.Sleep(350 * time.Millisecond)
						talkClickMu.Lock()
						fire := (talkClickGen == myGen && talkClicks == 1)
						if fire {
							talkClicks = 0
						}
						talkClickMu.Unlock()
						if fire {
							handleTalkSingle()
						}
					}(gen)
				}
			case keyVolUp:
				v := a.adjustMasterVolume(10)
				fmt.Printf("[BTN] Volume+ -> %d%%\n", v)
				if !a.btActive.Load() && !a.media.IsActive() && (a.State() == StateStandby || a.State() == StateFollowUp) {
					go a.player.PlayPip(880, 0, 45)
				}
			case keyVolDown:
				v := a.adjustMasterVolume(-10)
				fmt.Printf("[BTN] Volume- -> %d%%\n", v)
				if !a.btActive.Load() && !a.media.IsActive() && (a.State() == StateStandby || a.State() == StateFollowUp) {
					go a.player.PlayPip(580, 0, 45)
				}
			case keyMute:
				if a.State() == StateBluetooth {
					bm := !a.btMuted.Load()
					a.btMuted.Store(bm)
					fmt.Printf("[BTN] Bluetooth Audio Mute -> %v\n", bm)
					if bm {
						a.queueBTVolume(0)
					} else {
						a.queueBTVolume(a.player.Volume())
					}
					continue
				}
				muted := !a.micMuted.Load()
				a.micMuted.Store(muted)
				fmt.Printf("[BTN] Mic Mute -> %v\n", muted)
				if muted {
					a.player.AbortStream()
					a.closeWS()
					if a.media.IsActive() && !a.media.IsUserPaused() {
						setLED("red")
					} else {
						a.setState(StateStandby) // shows red
					}
				} else {
					if a.State() == StateMediaPlaying {
						setLED("cyan")
					} else {
						a.setState(StateStandby) // shows green
					}
				}
			default:
				fmt.Printf("[BTN] Keycode=%d\n", code)
			}
		}
	}()
}

// ---------- Mic + DC Blocker + Wake Word + VAD Loop ----------

func (a *ClovaApp) runMicLoop() error {
	if err := a.startPCM2Opus(); err != nil {
		return fmt.Errorf("pcm2opus: %w", err)
	}

	// Start microWakeWord Alexa subprocess (/usr/bin/kws_stdin)
	// Override KWS_GAIN=1.5 because our DCBlocker already applies clean 2.5x gain
	kwsCmd := exec.Command("/usr/bin/kws_stdin")
	kwsCmd.Env = append(os.Environ(), "KWS_GAIN=1.5")
	kwsIn, err := kwsCmd.StdinPipe()
	var kwsOut io.ReadCloser
	if err == nil {
		kwsOut, err = kwsCmd.StdoutPipe()
	}
	if err == nil {
		err = kwsCmd.Start()
	}
	if err != nil {
		fmt.Printf("[KWS] Gagal start kws_stdin (%v), fallback ke tombol 'o'\n", err)
		kwsIn = nil
	} else {
		fmt.Println("[KWS] Wake word lokal aktif (Alexa / microWakeWord)")
		go func() {
			sc := bufio.NewScanner(kwsOut)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if strings.HasPrefix(line, "WAKE:") {
					w := strings.TrimPrefix(line, "WAKE:")
					select {
					case a.wakeCh <- w:
					default:
					}
				}
			}
		}()
	}

	arecCmd := exec.Command("/usr/bin/arecord", "-q", "-D", "plughw:0,2", "-t", "raw", "-f", "S16_LE", "-r", "16000", "-c", "1", "-")
	arecOut, err := arecCmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("arecord pipe: %w", err)
	}
	if err := arecCmd.Start(); err != nil {
		return fmt.Errorf("arecord start: %w", err)
	}
	defer func() {
		if arecCmd.Process != nil {
			_ = arecCmd.Process.Kill()
			_ = arecCmd.Wait()
		}
		if kwsCmd != nil && kwsCmd.Process != nil {
			_ = kwsCmd.Process.Kill()
			_ = kwsCmd.Wait()
		}
	}()
	fmt.Println("[MIC] Mikrofon aktif (plughw:0,2 -> DC-blocker 2.5x -> pcm2opus + Alexa)")

	blocker := &DCBlocker{gain: a.micGain}
	rawFrame := make([]byte, frameBytes)
	cleanFrame := make([]byte, frameBytes)
	preRoll := make([][]byte, 0, preRollMaxFrames)

	var frameCount int64
	noiseFloor := 70.0
	voiceFrames := 0
	listenFrames := 0
	listenSpeechFrames := 0
	listenSilentFrames := 0
	hasSpokenInTurn := false

	wakeWaitFrames := a.wakeWaitMs / 60
	silenceStopFrames := a.silenceMs / 60
	maxUttFrames := a.maxUtteranceMs / 60

	for {
		if _, err := io.ReadFull(arecOut, rawFrame); err != nil {
			return fmt.Errorf("arecord ReadFull: %w", err)
		}
		rms := blocker.Process(rawFrame, cleanFrame)
		frameCount++

		// Ignore first 1.5s (25 frames) after startup so PDM hardware DC transient settles completely
		if frameCount <= 25 {
			continue
		}

		// Handle wake word trigger in Standby, MediaPlaying (wake-word ONLY, zero STT!), and Bluetooth mode
		st := a.State()
		mediaEntryReady := (st != StateMediaPlaying) || time.Since(time.Unix(0, a.stateSinceNs.Load())) >= 1500*time.Millisecond
		if (st == StateStandby || st == StateMediaPlaying || st == StateBluetooth) && mediaEntryReady && !a.micMuted.Load() && !a.player.RecentlyPlayed(400*time.Millisecond) {
			select {
			case <-a.btnOCh:
				go a.startSession(false, "manual_button")
				continue
			case w := <-a.wakeCh:
				fmt.Printf("[KWS] Wake word terdeteksi saat %s: %s\n", st, w)
				go a.startSession(true, "wake="+w)
				continue
			default:
			}
		} else {
			// Drain stale triggers while not in wake-word-listening states
			select {
			case <-a.wakeCh:
			default:
			}
			select {
			case <-a.btnOCh:
			default:
			}
		}

		if a.micMuted.Load() || a.player.RecentlyPlayed(350*time.Millisecond) {
			voiceFrames = 0
			continue
		}

		// Compute robust speech threshold (clamped noise floor so it NEVER blows up)
		speechThresh := math.Max(280.0, noiseFloor*2.8)
		silenceThresh := math.Max(210.0, noiseFloor*2.1)

		switch st {
		case StateStandby, StateMediaPlaying, StateBluetooth:
			// Update ambient noise floor gently only when truly quiet (NEVER during media/BT playback!)
			if st == StateStandby && !a.media.IsActive() && rms < speechThresh {
				noiseFloor = 0.97*noiseFloor + 0.03*rms
				if noiseFloor < 30.0 {
					noiseFloor = 30.0
				} else if noiseFloor > 160.0 {
					noiseFloor = 160.0
				}
			}
			// Feed microWakeWord Alexa ONLY (NO STT/VAD active in Standby, MediaPlaying, or Bluetooth!)
			if kwsIn != nil {
				if st == StateMediaPlaying && a.media.IsAudible() {
					// Gently attenuate (0.60x) during loud media playback to prevent KWS feature clipping & false wakes
					kwsFrame := make([]byte, frameBytes)
					copy(kwsFrame, cleanFrame)
					scalePCM16InPlace(kwsFrame, 0.60)
					_, _ = kwsIn.Write(kwsFrame)
				} else {
					_, _ = kwsIn.Write(cleanFrame)
				}
			}
			voiceFrames = 0
			listenFrames = 0
			hasSpokenInTurn = false

		case StateFollowUp:
			// Maintain 360ms pre-roll ring buffer
			cp := make([]byte, frameBytes)
			copy(cp, cleanFrame)
			if len(preRoll) >= preRollMaxFrames {
				preRoll = append(preRoll[1:], cp)
			} else {
				preRoll = append(preRoll, cp)
			}

			// Check idle standby timeout (30s normal; 10s when media is temporarily paused by barge-in so music resumes crisply)
			idleLimit := a.idleStandbySec
			if a.media.IsInterruptPaused() && idleLimit > 10 {
				idleLimit = 10
			}
			elapsed := time.Since(time.Unix(0, a.stateSinceNs.Load()))
			if elapsed >= time.Duration(idleLimit)*time.Second {
				preRoll = preRoll[:0]
				voiceFrames = 0
				go a.endSessionWithGoodbye(fmt.Sprintf("Idle %ds tercapai", idleLimit))
				continue
			}

			// Detect follow-up voice (2 consecutive 60ms frames = 120ms above threshold)
			if rms > speechThresh {
				voiceFrames++
				if voiceFrames >= 2 {
					voiceFrames = 0
					listenFrames = 0
					listenSpeechFrames = 2
					listenSilentFrames = 0
					hasSpokenInTurn = true
					pr := make([][]byte, len(preRoll))
					copy(pr, preRoll)
					preRoll = preRoll[:0]
					a.beginListening("followUp", pr)
				}
			} else {
				voiceFrames = 0
			}

		case StateListening:
			a.writePCMToOpus(cleanFrame)
			listenFrames++

			// Ignore first 180ms (3 frames) of LISTENING for VAD speech trigger so residual
			// button release clicks or room echo never falsely end the utterance!
			if listenFrames > 3 && rms > speechThresh {
				listenSpeechFrames++
				listenSilentFrames = 0
				if listenSpeechFrames >= 3 {
					hasSpokenInTurn = true
				}
			} else if rms < silenceThresh {
				if hasSpokenInTurn {
					listenSilentFrames++
				}
			} else {
				if hasSpokenInTurn {
					listenSilentFrames++
				}
			}

			if hasSpokenInTurn {
				if listenSilentFrames >= silenceStopFrames || listenFrames >= maxUttFrames {
					fmt.Printf("[MIC] Selesai mendengar (silence after %.1fs, rms=%.0f, floor=%.0f)\n",
						float64(listenFrames)*0.06, rms, noiseFloor)
					_ = a.sendWSJSON(map[string]any{"type": "listen", "state": "stop"})
					a.setState(StateProcessing)
					listenFrames = 0
					listenSpeechFrames = 0
					listenSilentFrames = 0
					hasSpokenInTurn = false
				}
			} else if listenFrames >= wakeWaitFrames {
				// User did not speak within 8s after wake/"Iya?"
				fmt.Printf("[MIC] Tidak ada ucapan dalam %.1fs (rms=%.0f, floor=%.0f)\n",
					float64(listenFrames)*0.06, rms, noiseFloor)
				_ = a.sendWSJSON(map[string]any{"type": "listen", "state": "stop"})
				listenFrames = 0
				listenSpeechFrames = 0
				listenSilentFrames = 0
				if a.turnsInSess.Load() == 0 {
					go a.endSessionWithGoodbye("Tidak ada ucapan setelah sapaan")
				} else {
					a.setState(StateFollowUp)
				}
			}

		case StateProcessing:
			// Safety watchdog: never get stuck on yellow if server sends no TTS reply within 12s
			if time.Since(time.Unix(0, a.stateSinceNs.Load())) > 12*time.Second {
				if a.mediaStartedInSess.Swap(0) != 0 && a.media.IsActive() {
					a.enterMediaPlayingFromSession("timeout TTS setelah perintah media")
				} else {
					fmt.Println("[PROC] Timeout tunggu respons server (12s) -> kembali FOLLOWUP")
					a.setState(StateFollowUp)
				}
			}

		default:
			// Greeting / Speaking / Goodbye: ignore mic
			voiceFrames = 0
			listenFrames = 0
			hasSpokenInTurn = false
		}
	}
}

func envIntDef(name string, def int) int {
	if s := os.Getenv(name); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			return v
		}
	}
	return def
}

func envFloatDef(name string, def float64) float64 {
	if s := os.Getenv(name); s != "" {
		if v, err := strconv.ParseFloat(s, 64); err == nil && v > 0 {
			return v
		}
	}
	return def
}

func main() {
	iface := flag.String("iface", "wlan0", "Wi-Fi interface")
	flag.Parse()

	fmt.Println("========================================")
	fmt.Println("  Clova ON+ Xiaozhi Client v2 (Tenclass)")
	fmt.Println("  On-Demand WS | Instant Greet | 30s | Goodbye")
	fmt.Println("========================================")

	setLED("yellow")
	syncClockHTTP()

	devID := readDeviceID(*iface)
	cliID := readClientID()

	var ota *OTAResponse
	var err error
	for attempt := 1; attempt <= 5; attempt++ {
		fmt.Printf("[OTA] Menghubungi %s (percobaan %d) ...\n", otaURL, attempt)
		ota, err = checkOTA(devID, cliID)
		if err == nil {
			break
		}
		fmt.Printf("[OTA] Gagal: %v — coba lagi dalam 3s\n", err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		fmt.Printf("[OTA] Fatal: %v\n", err)
		os.Exit(1)
	}
	if ota.Activation.Code != "" {
		fmt.Printf("[OTA] Perangkat belum teraktivasi! Kode: %s\n", ota.Activation.Code)
	} else {
		fmt.Println("[OTA] Perangkat sudah teraktivasi!")
	}
	fmt.Printf("[OTA] WebSocket URL: %s (mode on-demand, nol idle drop)\n", ota.WebSocket.URL)

	greetRaw, _ := os.ReadFile("/opt/xiaozhi/sounds/greet.raw")
	byeRaw, _ := os.ReadFile("/opt/xiaozhi/sounds/goodbye.raw")
	fmt.Printf("[AUDIO] Sounds loaded: greet=%d bytes, goodbye=%d bytes\n", len(greetRaw), len(byeRaw))

	app := &ClovaApp{
		iface:          *iface,
		deviceID:       devID,
		clientID:       cliID,
		wsURL:          ota.WebSocket.URL,
		wsToken:        ota.WebSocket.Token,
		player:         NewAudioPlayer(),
		greetRaw:       greetRaw,
		byeRaw:         byeRaw,
		idleStandbySec: envIntDef("IDLE_STANDBY_TIMEOUT", 30),
		wakeWaitMs:     envIntDef("WAKE_WAIT_MS", 8000),
		silenceMs:      envIntDef("SILENCE_STOP_MS", 1200),
		maxUtteranceMs: envIntDef("MAX_UTTERANCE_MS", 25000),
		micGain:        envFloatDef("MIC_GAIN", 2.5),
		wakeCh:         make(chan string, 4),
		btnOCh:         make(chan struct{}, 4),
		btVolCh:        make(chan int, 2),
	}
	app.genius = NewGeniusPlaneClient(app)
	app.media = NewMediaPlayer(app.player.mixer, func(state, url, title, kind, errMsg string) {
		app.genius.SendPlaybackEvent(state, url, title, kind, errMsg)
		if state == "completed" || state == "error" {
			// Wait 3.5s for Genius V3 playlist auto-advance; if no next track starts, return to STANDBY
			go func() {
				time.Sleep(3500 * time.Millisecond)
				if app.State() == StateMediaPlaying && !app.media.IsActive() {
					app.setState(StateStandby)
				}
			}()
		}
	})

	geniusCtx, geniusCancel := context.WithCancel(context.Background())
	app.genius.Start(geniusCtx)

	// Play 1x pleasant ready chime ONLY ONCE at cold boot (never repeats!)
	app.player.PlayPip(523, 784, 90)
	app.setState(StateStandby)
	app.startBTVolumeWorker()
	app.startButtonListener()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		geniusCancel()
		app.media.Stop(false)
		if app.btActive.Load() || app.State() == StateBluetooth {
			_ = exec.Command("/opt/bt/bin/clova-bt-ctl", "stop").Run()
		}
		app.player.AbortStream()
		app.closeWS()
		app.player.mixer.SetSuspended(true)
		setLED("off")
		os.Exit(0)
	}()

	if err := app.runMicLoop(); err != nil {
		fmt.Printf("[FATAL] micLoop exited: %v\n", err)
		os.Exit(1)
	}
}
