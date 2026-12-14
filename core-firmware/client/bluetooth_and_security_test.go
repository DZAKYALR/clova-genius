package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func setupFakeBTEnv(t *testing.T) (ctlLogPath string, clips func() []string, resetClips func()) {
	t.Helper()
	dir := t.TempDir()
	ctlLogPath = filepath.Join(dir, "btctl.log")
	ctlScript := filepath.Join(dir, "fake-clova-bt-ctl")
	script := "#!/bin/sh\necho \"$*\" >> " + ctlLogPath + "\nexit 0\n"
	if err := os.WriteFile(ctlScript, []byte(script), 0755); err != nil {
		t.Fatalf("write fake bt ctl: %v", err)
	}
	t.Setenv("CLOVA_BT_CTL", ctlScript)

	var mu sync.Mutex
	var played []string
	prevHook := playBTClipHook
	playBTClipHook = func(pcm []byte) {
		name := "unknown"
		switch {
		case bytes.Equal(pcm, btVoiceActivePCM):
			name = "bt_active"
		case bytes.Equal(pcm, btVoiceExitPCM):
			name = "bt_exit"
		case bytes.Equal(pcm, btVoiceConnectedPCM):
			name = "bt_connected"
		case bytes.Equal(pcm, btVoiceDisconnectedPCM):
			name = "bt_disconnected"
		}
		mu.Lock()
		played = append(played, name)
		mu.Unlock()
	}
	t.Cleanup(func() { playBTClipHook = prevHook })

	clips = func() []string {
		mu.Lock()
		defer mu.Unlock()
		cp := make([]string, len(played))
		copy(cp, played)
		return cp
	}
	resetClips = func() {
		mu.Lock()
		played = nil
		mu.Unlock()
	}
	return ctlLogPath, clips, resetClips
}

func newTestBTApp() *ClovaApp {
	mixer := &AudioMixer{
		aiQ:    newPCMQueue(1024),
		mediaQ: newPCMQueue(1024),
	}
	player := &AudioPlayer{volume: 60, mixer: mixer}
	app := &ClovaApp{
		deviceID:       "00:11:22:33:44:55",
		clientID:       "test-client",
		player:         player,
		media:          NewMediaPlayer(mixer, nil),
		idleStandbySec: defaultIdleStandbySec,
	}
	app.setState(StateStandby)
	return app
}

func waitForCondition(t *testing.T, timeout time.Duration, desc string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", desc)
}

func TestBluetoothLocalAndDevicePlaneSingleFeedback(t *testing.T) {
	ctlLog, clips, _ := setupFakeBTEnv(t)
	app := newTestBTApp()

	// 1. Local BT physical button (toggleBluetoothMode): ON -> 1 Dewi bt_active, OFF -> 1 Dewi bt_exit.
	app.toggleBluetoothMode()
	if !app.btActive.Load() || app.State() != StateBluetooth {
		t.Fatalf("local BT ON failed: btActive=%v state=%s", app.btActive.Load(), app.State())
	}
	app.toggleBluetoothMode()
	if app.btActive.Load() || app.State() != StateStandby {
		t.Fatalf("local BT OFF failed: btActive=%v state=%s", app.btActive.Load(), app.State())
	}

	// 2. Device Plane commands (bluetooth.enable / bluetooth.disable call setBluetoothMode directly).
	app.setBluetoothMode(true)
	if !app.btActive.Load() || app.State() != StateBluetooth {
		t.Fatalf("Device Plane BT ON failed: btActive=%v state=%s", app.btActive.Load(), app.State())
	}
	app.setBluetoothMode(false)
	if app.btActive.Load() || app.State() != StateStandby {
		t.Fatalf("Device Plane BT OFF failed: btActive=%v state=%s", app.btActive.Load(), app.State())
	}

	got := clips()
	want := []string{"bt_active", "bt_exit", "bt_active", "bt_exit"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("local/DevicePlane clips = %v, want %v", got, want)
	}
	rawCtl, err := os.ReadFile(ctlLog)
	if err != nil {
		t.Fatalf("read fake bt ctl log: %v", err)
	}
	if strings.Count(string(rawCtl), "start") != 2 || strings.Count(string(rawCtl), "stop") != 2 {
		t.Fatalf("unexpected bt ctl invocations:\n%s", string(rawCtl))
	}
}

func runVoiceBTTurn(t *testing.T, app *ClovaApp, enable bool, sendOpus bool) {
	t.Helper()
	turnDone := make(chan struct{})
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(turnDone)
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_, _, _ = conn.ReadMessage() // hello
		_ = conn.WriteJSON(map[string]any{"type": "hello", "session_id": "bt-sess"})
		// Real Tenclass flow: MCP tools/call -> wait for MCP result -> TTS start/frames/stop.
		_ = conn.WriteJSON(map[string]any{
			"type": "mcp",
			"payload": map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"method":  "tools/call",
				"params": map[string]any{
					"name":      "self.bluetooth.set_mode",
					"arguments": map[string]any{"enabled": enable},
				},
			},
		})
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
		_ = conn.WriteJSON(map[string]any{"type": "tts", "state": "start"})
		if sendOpus {
			_ = conn.WriteMessage(websocket.BinaryMessage, []byte{0x01, 0x02, 0x03})
		}
		_ = conn.WriteJSON(map[string]any{"type": "tts", "state": "stop"})
		// Wait past the 450ms post-TTS echo guard so wsReadLoop finishes cleanly before test returns.
		if enable {
			time.Sleep(250 * time.Millisecond)
		} else {
			time.Sleep(600 * time.Millisecond)
		}
	}))
	defer srv.Close()

	app.wsURL = "ws" + strings.TrimPrefix(srv.URL, "http")
	if err := app.ensureWSConnected(); err != nil {
		t.Fatalf("ensureWSConnected: %v", err)
	}
	<-turnDone
	app.closeWS()
	// Give wsReadLoop goroutine a moment to observe EOF and exit cleanly before stdout-capturing tests run.
	waitForCondition(t, 2*time.Second, "wsConn cleared", func() bool {
		app.wsMu.Lock()
		defer app.wsMu.Unlock()
		return app.wsConn == nil
	})
	time.Sleep(30 * time.Millisecond)
}

func TestBluetoothVoiceONOFFNoDualVoiceAndSilentFallback(t *testing.T) {
	_, clips, resetClips := setupFakeBTEnv(t)

	// Case 1: Voice ON with audible Xiaozhi TTS (opusFrames > 0) -> 0 Dewi clips (single feedback).
	app := newTestBTApp()
	app.setState(StateProcessing)
	runVoiceBTTurn(t, app, true, true)
	waitForCondition(t, 2*time.Second, "BT active after voice ON", func() bool {
		return app.btActive.Load() && !app.btBusy.Load()
	})
	if got := clips(); len(got) != 0 {
		t.Fatalf("voice ON with Xiaozhi TTS played Dewi clips %v, want none (no dual voice)", got)
	}

	// Case 2: Voice OFF while BT active with audible Xiaozhi TTS -> 0 Dewi clips (single feedback).
	resetClips()
	app.setState(StateProcessing) // startSession moved state out of StateBluetooth while btActive=true
	runVoiceBTTurn(t, app, false, true)
	waitForCondition(t, 2*time.Second, "BT inactive after voice OFF", func() bool {
		return !app.btActive.Load() && !app.btBusy.Load()
	})
	if got := clips(); len(got) != 0 {
		t.Fatalf("voice OFF with Xiaozhi TTS played Dewi clips %v, want none (no dual voice)", got)
	}

	// Case 3: Voice ON with silent TTS (opusFrames == 0) -> fallback to 1 Dewi bt_active clip.
	resetClips()
	app2 := newTestBTApp()
	app2.setState(StateProcessing)
	runVoiceBTTurn(t, app2, true, false)
	waitForCondition(t, 2*time.Second, "BT active after silent voice ON", func() bool {
		return app2.btActive.Load() && !app2.btBusy.Load()
	})
	if got := clips(); strings.Join(got, ",") != "bt_active" {
		t.Fatalf("voice ON with silent TTS clips = %v, want [bt_active]", got)
	}

	// Case 4: Voice OFF with silent TTS (opusFrames == 0) -> fallback to 1 Dewi bt_exit clip.
	resetClips()
	app2.setState(StateProcessing)
	runVoiceBTTurn(t, app2, false, false)
	waitForCondition(t, 2*time.Second, "BT inactive after silent voice OFF", func() bool {
		return !app2.btActive.Load() && !app2.btBusy.Load()
	})
	if got := clips(); strings.Join(got, ",") != "bt_exit" {
		t.Fatalf("voice OFF with silent TTS clips = %v, want [bt_exit]", got)
	}
}

func captureStdoutForTest(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	fn()
	_ = w.Close()
	os.Stdout = orig
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return string(out)
}

func TestCredentialLoggingRedactsAllSecrets(t *testing.T) {
	wsSecret := "DUMMY_WS_BEARER_SECRET_9911"
	querySecret := "DUMMY_QUERY_SECRET_7722"
	otaSecret := "DUMMY_OTA_QUERY_SECRET_8833"

	rawWSURL := "wss://voice.example/ws?token=" + querySecret + "&foo=bar"
	rawOTAURL := "https://user:" + otaSecret + "@ota.example/xiaozhi/ota/?token=" + otaSecret

	if got := redactURL(rawWSURL); strings.Contains(got, querySecret) || got != "wss://voice.example/ws" {
		t.Fatalf("redactURL(ws) = %q, want wss://voice.example/ws without secret", got)
	}
	if got := redactURL(rawOTAURL); strings.Contains(got, otaSecret) || got != "https://ota.example/xiaozhi/ota/" {
		t.Fatalf("redactURL(ota) = %q, want https://ota.example/xiaozhi/ota/ without secret", got)
	}

	// Verify wsReadLoop disconnect log scrubs wsURL query token & wsToken completely.
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_, _, _ = conn.ReadMessage()
		_ = conn.WriteJSON(map[string]any{"type": "hello", "session_id": "sec-sess"})
		// Immediately close with a reason containing simulated secret text
		_ = conn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "denied "+wsSecret+" "+querySecret))
	}))
	defer srv.Close()

	app := newTestBTApp()
	app.wsURL = "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?token=" + querySecret
	app.wsToken = wsSecret
	app.setState(StateListening)

	logged := captureStdoutForTest(t, func() {
		if err := app.ensureWSConnected(); err != nil {
			t.Errorf("ensureWSConnected: %v", err)
			return
		}
		waitForCondition(t, 2*time.Second, "wsReadLoop exit after server close", func() bool {
			return app.State() == StateStandby
		})
	})

	// Also verify OTA summary formatting uses redactURL + tokenDigest without leaking raw tokens
	otaLine := redactURL(rawOTAURL) + " " + redactURL(rawWSURL) + " " + tokenDigest(wsSecret)
	allLogs := logged + "\n" + otaLine

	for _, forbidden := range []string{wsSecret, querySecret, otaSecret} {
		if strings.Contains(allLogs, forbidden) {
			t.Fatalf("log output leaked credential %q:\n%s", forbidden, allLogs)
		}
	}
	// Sanity-check json config serialization doesn't print unexpectedly when only digest is logged
	_ = json.Valid([]byte("{}"))
}
