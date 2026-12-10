package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ---------- 2-Channel Software Audio Mixer (AI Voice + Genius Media + Smooth Ducking) ----------

const (
	mixerChunkFrames = 960                 // 20ms @ 48kHz
	mixerChunkBytes  = mixerChunkFrames * 4 // stereo S16_LE = 3840 bytes
	aiMaxBufBytes    = 48000 * 4 * 2       // 2s AI voice buffer
	mediaMaxBufBytes = 48000 * 4 * 3       // 3s Genius media buffer
)

type pcmQueue struct {
	mu      sync.Mutex
	cond    *sync.Cond
	buf     []byte
	maxSize int
	closed  bool
}

func newPCMQueue(maxSize int) *pcmQueue {
	q := &pcmQueue{
		buf:     make([]byte, 0, maxSize),
		maxSize: maxSize,
	}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *pcmQueue) Write(ctx context.Context, data []byte) error {
	for len(data) > 0 {
		q.mu.Lock()
		for len(q.buf) >= q.maxSize && !q.closed {
			if ctx != nil && ctx.Err() != nil {
				q.mu.Unlock()
				return ctx.Err()
			}
			// Wake periodically to check ctx cancellation
			done := make(chan struct{})
			go func() {
				select {
				case <-time.After(40 * time.Millisecond):
					q.mu.Lock()
					q.cond.Broadcast()
					q.mu.Unlock()
				case <-done:
				}
			}()
			q.cond.Wait()
			close(done)
		}
		if q.closed {
			q.mu.Unlock()
			return io.ErrClosedPipe
		}
		space := q.maxSize - len(q.buf)
		n := len(data)
		if n > space {
			n = space
		}
		q.buf = append(q.buf, data[:n]...)
		data = data[n:]
		q.cond.Broadcast()
		q.mu.Unlock()
	}
	return nil
}

func (q *pcmQueue) ReadUpTo(dst []byte) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.buf) == 0 {
		return 0
	}
	n := len(q.buf)
	if n > len(dst) {
		n = len(dst)
	}
	n &^= 3 // keep stereo S16_LE frame alignment
	if n == 0 {
		return 0
	}
	copy(dst[:n], q.buf[:n])
	q.buf = append(q.buf[:0], q.buf[n:]...)
	q.cond.Broadcast()
	return n
}

func (q *pcmQueue) DropUpTo(n int) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.buf) == 0 {
		return 0
	}
	if n > len(q.buf) {
		n = len(q.buf)
	}
	n &^= 3
	if n == 0 {
		return 0
	}
	q.buf = append(q.buf[:0], q.buf[n:]...)
	q.cond.Broadcast()
	return n
}

func (q *pcmQueue) Clear() {
	q.mu.Lock()
	q.buf = q.buf[:0]
	q.cond.Broadcast()
	q.mu.Unlock()
}

func (q *pcmQueue) Len() int {
	q.mu.Lock()
	n := len(q.buf)
	q.mu.Unlock()
	return n
}

func (q *pcmQueue) WaitEmpty(timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if q.Len() == 0 {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
}

type AudioMixer struct {
	player     *AudioPlayer
	aiQ        *pcmQueue
	mediaQ     *pcmQueue
	duckTarget atomic.Uint64 // float64 bits: 1.0 normal, 0.0 paused/muted
	mediaPause atomic.Bool   // true when userPaused OR interruptPaused OR preHold
	mediaLive  atomic.Bool   // true for live radio (?live=1) -> drop muted frames while paused
	suspended  atomic.Bool   // true during Bluetooth mode -> release plughw:0,0 completely

	aplayMu   sync.Mutex
	aplayCmd  *exec.Cmd
	aplayIn   io.WriteCloser
	lastAIEnd atomic.Int64
	aiActive  atomic.Bool
}

func NewAudioMixer(p *AudioPlayer) *AudioMixer {
	m := &AudioMixer{
		player: p,
		aiQ:    newPCMQueue(aiMaxBufBytes),
		mediaQ: newPCMQueue(mediaMaxBufBytes),
	}
	m.SetDuckTarget(1.0)
	go m.pumpLoop()
	return m
}

func (m *AudioMixer) SetDuckTarget(f float64) {
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	m.duckTarget.Store(math.Float64bits(f))
}

func (m *AudioMixer) DuckTarget() float64 {
	return math.Float64frombits(m.duckTarget.Load())
}

func (m *AudioMixer) SetSuspended(s bool) {
	m.suspended.Store(s)
	if s {
		m.aiQ.Clear()
		m.closeAplay()
	}
}

func (m *AudioMixer) AIRecentlyPlayed(window time.Duration) bool {
	if m.aiActive.Load() || m.aiQ.Len() > 0 {
		return true
	}
	last := m.lastAIEnd.Load()
	if last == 0 {
		return false
	}
	return time.Since(time.Unix(0, last)) < window
}

func (m *AudioMixer) ensureAplay() (io.WriteCloser, error) {
	m.aplayMu.Lock()
	defer m.aplayMu.Unlock()
	if m.aplayIn != nil {
		return m.aplayIn, nil
	}
	// -R 1 (--start-delay=1us): start PCM playback IMMEDIATELY on first chunk, never wait for full buffer_size/EOF!
	cmd := exec.Command("/usr/bin/aplay", "-q", "-B", "100000", "-F", "20000", "-R", "1", "-D", "plughw:0,0", "-t", "raw", "-f", "S16_LE", "-r", "48000", "-c", "2", "-")
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	m.aplayCmd = cmd
	m.aplayIn = in
	return in, nil
}

// DrainAIGraceful waits until aiQ empties AND physical ALSA playback of AI audio finishes completely.
func (m *AudioMixer) DrainAIGraceful(timeout time.Duration) {
	m.aiQ.WaitEmpty(timeout)
	// Let pumpLoop finish writing the final 20ms chunk into aplay before closing stdin for snd_pcm_drain
	time.Sleep(40 * time.Millisecond)
	if m.mediaPause.Load() || m.mediaQ.Len() == 0 {
		m.closeAplay()
	} else {
		time.Sleep(150 * time.Millisecond)
	}
}

// FlushHardware immediately kills aplay to drop any audio sitting in ALSA's kernel ring buffer.
func (m *AudioMixer) FlushHardware() {
	m.aplayMu.Lock()
	in := m.aplayIn
	cmd := m.aplayCmd
	m.aplayIn = nil
	m.aplayCmd = nil
	m.aplayMu.Unlock()
	if in != nil {
		_ = in.Close()
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

func (m *AudioMixer) closeAplay() {
	m.aplayMu.Lock()
	in := m.aplayIn
	cmd := m.aplayCmd
	m.aplayIn = nil
	m.aplayCmd = nil
	m.aplayMu.Unlock()
	if in != nil {
		_ = in.Close()
	}
	if cmd != nil {
		_ = cmd.Wait()
	}
}

func (m *AudioMixer) pumpLoop() {
	aiBuf := make([]byte, mixerChunkBytes)
	medBuf := make([]byte, mixerChunkBytes)
	outBuf := make([]byte, mixerChunkBytes)
	duckCur := 1.0
	idleTicks := 0
	var nextTick time.Time

	for {
		if m.suspended.Load() {
			m.closeAplay()
			nextTick = time.Time{}
			time.Sleep(30 * time.Millisecond)
			continue
		}

		// Smooth duck ramp per 20ms chunk (~120ms fade down, ~280ms fade up)
		target := m.DuckTarget()
		if duckCur > target {
			duckCur -= 0.16
			if duckCur < target {
				duckCur = target
			}
		} else if duckCur < target {
			duckCur += 0.08
			if duckCur > target {
				duckCur = target
			}
		}

		aiN := m.aiQ.ReadUpTo(aiBuf)
		medN := 0
		if !m.mediaPause.Load() && duckCur > 0.005 {
			medN = m.mediaQ.ReadUpTo(medBuf)
		} else if m.mediaLive.Load() {
			// Live radio: drop muted frames while paused/ducked so resume stays at live edge
			m.mediaQ.DropUpTo(mixerChunkBytes)
		}

		if aiN > 0 {
			m.aiActive.Store(true)
		} else if m.aiActive.Load() {
			m.aiActive.Store(false)
			m.lastAIEnd.Store(time.Now().UnixNano())
		}

		outN := aiN
		if medN > outN {
			outN = medN
		}
		if outN == 0 {
			idleTicks++
			if idleTicks >= 20 { // 400ms idle -> release plughw:0,0 cleanly
				m.closeAplay()
				idleTicks = 20
			}
			nextTick = time.Time{}
			time.Sleep(20 * time.Millisecond)
			continue
		}
		idleTicks = 0

		masterGain := m.player.gainFactor()
		medGain := masterGain * duckCur

		for i := 0; i < outN; i += 2 {
			var acc float64
			if i+1 < aiN {
				s := int16(binary.LittleEndian.Uint16(aiBuf[i : i+2]))
				acc += float64(s) * masterGain
			}
			if i+1 < medN {
				s := int16(binary.LittleEndian.Uint16(medBuf[i : i+2]))
				acc += float64(s) * medGain
			}
			v := math.Round(acc)
			if v > 32767 {
				v = 32767
			} else if v < -32768 {
				v = -32768
			}
			binary.LittleEndian.PutUint16(outBuf[i:i+2], uint16(int16(v)))
		}

		in, err := m.ensureAplay()
		if err != nil {
			nextTick = time.Time{}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if _, err := in.Write(outBuf[:outN]); err != nil {
			m.closeAplay()
			nextTick = time.Time{}
			continue
		}

		// Real-time pacer: pace writes to aplay pipe at exact audio rate (192 bytes/ms @ 48kHz stereo S16_LE)
		// so the 64KB Linux pipe never buffers 340ms ahead of real time (prevents premature WaitEmpty & "Iya?" echo!).
		chunkDur := time.Duration(outN) * time.Millisecond / 192
		now := time.Now()
		if nextTick.IsZero() || now.Sub(nextTick) > 100*time.Millisecond {
			// Allow a tiny 40ms lead so ALSA never underruns
			nextTick = now.Add(chunkDur)
		} else {
			nextTick = nextTick.Add(chunkDur)
		}
		if wait := time.Until(nextTick); wait > 2*time.Millisecond {
			time.Sleep(wait)
		}
	}
}

// ---------- Genius Media Player (Ogg/Opus HTTP(S) -> opus2pcm -> AudioMixer) ----------

type MediaStatus struct {
	State string `json:"state"` // idle, playing, paused
	Title string `json:"title,omitempty"`
	Kind  string `json:"kind,omitempty"`
	URL   string `json:"url,omitempty"`
}

type MediaPlayer struct {
	mixer   *AudioMixer
	onEvent func(state, url, title, kind, errMsg string)

	mu              sync.Mutex
	cancel          context.CancelFunc
	doneCh          chan struct{}
	playing         bool
	userPaused      bool // explicit user pause (NEVER auto-resumes)
	interruptPaused bool // temporary pause for voice barge-in (auto-resumes)
	preHold         bool // held silently while AI finishes "Oke, memutar..." TTS
	title           string
	kind            string
	url             string
}

func NewMediaPlayer(mixer *AudioMixer, onEvent func(state, url, title, kind, errMsg string)) *MediaPlayer {
	return &MediaPlayer{
		mixer:   mixer,
		onEvent: onEvent,
	}
}

func (mp *MediaPlayer) syncMixerPauseLocked() {
	mp.mixer.mediaPause.Store(mp.userPaused || mp.interruptPaused || mp.preHold)
}

func (mp *MediaPlayer) IsActive() bool {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	return mp.playing
}

func (mp *MediaPlayer) IsAudible() bool {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	return mp.playing && !mp.userPaused && !mp.interruptPaused && !mp.preHold
}

func (mp *MediaPlayer) IsUserPaused() bool {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	return mp.playing && mp.userPaused
}

func (mp *MediaPlayer) IsInterruptPaused() bool {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	return mp.playing && mp.interruptPaused && !mp.userPaused
}

func (mp *MediaPlayer) Status() MediaStatus {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	st := "idle"
	if mp.playing {
		if mp.userPaused || mp.interruptPaused {
			st = "paused"
		} else {
			st = "playing"
		}
	}
	return MediaStatus{
		State: st,
		Title: mp.title,
		Kind:  mp.kind,
		URL:   mp.url,
	}
}

func (mp *MediaPlayer) PlayURL(url, title, kind string, preHold bool) error {
	mp.Stop(false)

	ctx, cancel := context.WithCancel(context.Background())
	doneCh := make(chan struct{})
	isLive := (kind == "radio") || strings.Contains(url, "live=1")

	mp.mu.Lock()
	mp.cancel = cancel
	mp.doneCh = doneCh
	mp.playing = true
	mp.userPaused = false
	mp.interruptPaused = false
	mp.preHold = preHold
	mp.title = title
	mp.kind = kind
	mp.url = url
	mp.syncMixerPauseLocked()
	mp.mu.Unlock()

	mp.mixer.mediaLive.Store(isLive)
	mp.mixer.mediaQ.Clear()

	go mp.streamWorker(ctx, doneCh, url, title, kind, isLive)
	return nil
}

// ReleasePreHold unmutes media that was held while AI finished confirmation TTS.
func (mp *MediaPlayer) ReleasePreHold() {
	mp.mu.Lock()
	if mp.playing && mp.preHold {
		mp.preHold = false
		mp.syncMixerPauseLocked()
		fmt.Println("[MEDIA] Pre-hold dilepas -> audio media aktif 100%")
	}
	mp.mu.Unlock()
}

// InterruptPause temporarily pauses active media before opening mic for voice barge-in.
// Waits briefly so ALSA buffer drains completely to silence before recording starts.
func (mp *MediaPlayer) InterruptPause() bool {
	mp.mu.Lock()
	if !mp.playing || mp.userPaused {
		mp.mu.Unlock()
		return false
	}
	mp.interruptPaused = true
	mp.preHold = false
	mp.syncMixerPauseLocked()
	mp.mu.Unlock()

	if mp.mixer.mediaLive.Load() {
		mp.mixer.mediaQ.Clear()
	}
	mp.mixer.FlushHardware()
	fmt.Println("[MEDIA] Dijeda sementara untuk percakapan suara (barge-in)")
	time.Sleep(120 * time.Millisecond) // clean acoustic settle after hardware flush
	return true
}

// InterruptResume resumes media ONLY if it was temporarily paused by a voice interrupt.
func (mp *MediaPlayer) InterruptResume() bool {
	mp.mu.Lock()
	if !mp.playing || !mp.interruptPaused || mp.userPaused {
		mp.mu.Unlock()
		return false
	}
	mp.interruptPaused = false
	mp.preHold = false
	mp.syncMixerPauseLocked()
	mp.mu.Unlock()
	fmt.Println("[MEDIA] Melanjutkan media otomatis setelah percakapan selesai")
	return true
}

// Pause is an explicit user pause; media will NOT auto-resume after conversation ends.
func (mp *MediaPlayer) Pause() bool {
	mp.mu.Lock()
	if !mp.playing {
		mp.mu.Unlock()
		return false
	}
	mp.userPaused = true
	mp.interruptPaused = false
	mp.preHold = false
	mp.syncMixerPauseLocked()
	mp.mu.Unlock()
	fmt.Println("[MEDIA] Playback dijeda eksplisit oleh pengguna (userPaused)")
	return true
}

// Resume clears explicit user pause; if preHold is true, stays silent until AI confirmation finishes.
func (mp *MediaPlayer) Resume(preHold bool) bool {
	mp.mu.Lock()
	if !mp.playing {
		mp.mu.Unlock()
		return false
	}
	mp.userPaused = false
	mp.interruptPaused = false
	mp.preHold = preHold
	mp.syncMixerPauseLocked()
	mp.mu.Unlock()
	fmt.Printf("[MEDIA] Playback dilanjutkan oleh pengguna (preHold=%v)\n", preHold)
	return true
}

func (mp *MediaPlayer) Stop(emitEvent bool) {
	mp.mu.Lock()
	cancel := mp.cancel
	done := mp.doneCh
	wasPlaying := mp.playing
	url := mp.url
	title := mp.title
	kind := mp.kind
	mp.cancel = nil
	mp.doneCh = nil
	mp.playing = false
	mp.userPaused = false
	mp.interruptPaused = false
	mp.preHold = false
	mp.title = ""
	mp.kind = ""
	mp.url = ""
	mp.syncMixerPauseLocked()
	mp.mu.Unlock()

	mp.mixer.mediaLive.Store(false)
	if cancel != nil {
		cancel()
	}
	mp.mixer.mediaQ.Clear()
	mp.mixer.FlushHardware()
	if done != nil {
		select {
		case <-done:
		case <-time.After(1500 * time.Millisecond):
		}
	}
	if emitEvent && wasPlaying && mp.onEvent != nil {
		mp.onEvent("stopped", url, title, kind, "")
	}
}

func (mp *MediaPlayer) emit(state, url, title, kind, errMsg string) {
	if mp.onEvent != nil {
		mp.onEvent(state, url, title, kind, errMsg)
	}
}

func (mp *MediaPlayer) streamWorker(ctx context.Context, doneCh chan struct{}, url, title, kind string, isLive bool) {
	defer close(doneCh)
	fmt.Printf("[MEDIA] Mulai stream (%s): %s (%s)\n", kind, title, url)
	mp.emit("starting", url, title, kind, "")

	maxAttempts := 1
	if isLive {
		maxAttempts = 3
	}

	var lastErr error
	sentPlaying := false
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if ctx.Err() != nil {
			return
		}
		err := mp.playOggOnce(ctx, url, func() {
			if !sentPlaying {
				sentPlaying = true
				mp.emit("playing", url, title, kind, "")
			}
		})
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			// Natural EOF: wait briefly for remaining audio in mediaQ to drain
			mp.mixer.mediaQ.WaitEmpty(3 * time.Second)
			if ctx.Err() != nil {
				return
			}
			mp.mu.Lock()
			mp.playing = false
			mp.userPaused = false
			mp.interruptPaused = false
			mp.preHold = false
			mp.syncMixerPauseLocked()
			mp.mu.Unlock()
			fmt.Printf("[MEDIA] Selesai alami (completed): %s\n", title)
			mp.emit("completed", url, title, kind, "")
			return
		}
		lastErr = err
		fmt.Printf("[MEDIA] Stream terputus (percobaan %d/%d): %v\n", attempt, maxAttempts, err)
		if attempt < maxAttempts {
			select {
			case <-ctx.Done():
				return
			case <-time.After(1500 * time.Millisecond):
			}
		}
	}

	mp.mu.Lock()
	mp.playing = false
	mp.userPaused = false
	mp.interruptPaused = false
	mp.preHold = false
	mp.syncMixerPauseLocked()
	mp.mu.Unlock()
	errText := ""
	if lastErr != nil {
		errText = lastErr.Error()
	}
	mp.emit("error", url, title, kind, errText)
}

func (mp *MediaPlayer) playOggOnce(ctx context.Context, url string, onFirstAudio func()) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	client := &http.Client{Timeout: 0} // streaming response; cancelled via ctx
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	opusCmd := exec.CommandContext(ctx, "/usr/bin/opus2pcm")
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

	// Reader goroutine: opus2pcm stdout (48kHz stereo S16_LE) -> mixer.mediaQ
	decDone := make(chan struct{})
	go func() {
		defer close(decDone)
		buf := make([]byte, 7680) // 40ms chunks
		first := true
		for {
			n, rerr := opusOut.Read(buf)
			if n > 0 {
				if first {
					first = false
					if onFirstAudio != nil {
						onFirstAudio()
					}
				}
				if werr := mp.mixer.mediaQ.Write(ctx, buf[:n]); werr != nil {
					break
				}
			}
			if rerr != nil {
				break
			}
		}
	}()

	// Parse Ogg/Opus pages from HTTP body and write [u16le len][packet] to opus2pcm
	parseErr := demuxOggOpus(ctx, resp.Body, opusIn, mp)
	_ = opusIn.Close()
	<-decDone
	_ = opusCmd.Wait()
	return parseErr
}

// demuxOggOpus parses a standard RFC 3533 Ogg stream containing Opus packets
// and writes length-prefixed Opus frames ([2-byte LE len][payload]) to dst.
func demuxOggOpus(ctx context.Context, src io.Reader, dst io.Writer, mp *MediaPlayer) error {
	br := bufio.NewReaderSize(src, 16384)
	var pkt bytes.Buffer
	var hdr [27]byte
	var lenHdr [2]byte
	segTable := make([]byte, 255)
	pageBuf := make([]byte, 0, 65536)

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Sync to "OggS" page capture pattern
		if _, err := io.ReadFull(br, hdr[:4]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return nil
			}
			return err
		}
		for !(hdr[0] == 'O' && hdr[1] == 'g' && hdr[2] == 'g' && hdr[3] == 'S') {
			b, err := br.ReadByte()
			if err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
			hdr[0], hdr[1], hdr[2], hdr[3] = hdr[1], hdr[2], hdr[3], b
		}
		if _, err := io.ReadFull(br, hdr[4:27]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return nil
			}
			return err
		}
		numSegs := int(hdr[26])
		if numSegs > 0 {
			if _, err := io.ReadFull(br, segTable[:numSegs]); err != nil {
				return err
			}
		}
		bodyLen := 0
		for i := 0; i < numSegs; i++ {
			bodyLen += int(segTable[i])
		}
		if cap(pageBuf) < bodyLen {
			pageBuf = make([]byte, bodyLen)
		} else {
			pageBuf = pageBuf[:bodyLen]
		}
		if bodyLen > 0 {
			if _, err := io.ReadFull(br, pageBuf); err != nil {
				if err == io.EOF || err == io.ErrUnexpectedEOF {
					return nil
				}
				return err
			}
		}

		// If page does not continue a packet, reset any partial packet buffer
		if (hdr[5] & 0x01) == 0 {
			pkt.Reset()
		}

		off := 0
		for i := 0; i < numSegs; i++ {
			sl := int(segTable[i])
			if sl > 0 {
				pkt.Write(pageBuf[off : off+sl])
				off += sl
			}
			if sl < 255 {
				// Complete Opus packet
				data := pkt.Bytes()
				if len(data) > 0 && !bytes.HasPrefix(data, []byte("OpusHead")) && !bytes.HasPrefix(data, []byte("OpusTags")) {
					if len(data) <= 4096 {
						// Only pause demuxing during explicit user pause; during short preHold/interrupt,
						// let opus2pcm pre-buffer up to 3s into mediaQ so HTTP stays alive & start is instant!
						for !mp.mixer.mediaLive.Load() && mp.IsUserPaused() {
							if ctx.Err() != nil {
								return ctx.Err()
							}
							time.Sleep(40 * time.Millisecond)
						}
						binary.LittleEndian.PutUint16(lenHdr[:], uint16(len(data)))
						if _, err := dst.Write(lenHdr[:]); err != nil {
							return err
						}
						if _, err := dst.Write(data); err != nil {
							return err
						}
					}
				}
				pkt.Reset()
			}
		}
	}
}
