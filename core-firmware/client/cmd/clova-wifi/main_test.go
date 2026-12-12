package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMuteEVDEV(t *testing.T) {
	trigger := make(chan struct{}, 3)
	input, events := io.Pipe()
	defer events.Close()
	hold := 75 * time.Millisecond
	go readMute(input, trigger, hold)
	event := func(kind, code uint16, val uint32) {
		t.Helper()
		var value [24]byte
		binary.LittleEndian.PutUint16(value[16:18], kind)
		binary.LittleEndian.PutUint16(value[18:20], code)
		binary.LittleEndian.PutUint32(value[20:24], val)
		if _, err := events.Write(value[:]); err != nil {
			t.Fatal(err)
		}
	}

	event(1, 112, 1)
	event(1, 112, 0)
	event(1, 112, 1)
	event(1, 109, 1)
	event(1, 112, 0)
	event(1, 112, 1)
	event(0, 3, 0)
	event(1, 112, 1)
	event(0, 0, 0)
	select {
	case <-trigger:
		t.Fatal("short, simultaneous, or dropped event started provisioning")
	case <-time.After(2 * hold):
	}

	event(1, 112, 1)
	event(1, 112, 2)
	event(1, 112, 1)
	select {
	case <-trigger:
	case <-time.After(time.Second):
		t.Fatal("hold did not start provisioning")
	}
	select {
	case <-trigger:
		t.Fatal("autorepeat started provisioning twice")
	case <-time.After(2 * hold):
	}
	event(1, 112, 0)
}

func TestSafePortal(t *testing.T) {
	const nonce = "only-a-test-nonce"
	var sent []credentials
	p := &portal{nonce: nonce, aps: []accessPoint{{Name: "<script>alert(1)</script>", Mode: "WPA2", DBM: "-68"}},
		submit: func(c credentials) error { sent = append(sent, c); return nil }}
	req := func(method, host, path, ip, origin string, body url.Values) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body.Encode()))
		r.RemoteAddr = ip + ":10001"
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		return w
	}
	if w := req(http.MethodGet, "example.invalid", "/generate_204", "192.168.4.10", "", nil); w.Code != http.StatusFound ||
		w.Header().Get("Location") != "http://192.168.4.1/" {
		t.Fatal("mobile captive probe was not redirected")
	}
	w := req(http.MethodGet, portalHost, "/", "192.168.4.10", "", nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" ||
		strings.Contains(w.Body.String(), "<script>") || !strings.Contains(w.Body.String(), "&lt;script&gt;") {
		t.Fatal("portal did not render escaped scan results with no-store")
	}
	if w := req(http.MethodGet, portalHost, "/", "192.168.4.11", "", nil); w.Code != http.StatusLocked {
		t.Fatal("second client reached authenticated form")
	}
	form := url.Values{"ssid": {"TestNetwork"}, "password": {"fixture-passphrase"}, "nonce": {nonce}}
	if w := req(http.MethodPost, portalHost, "/save", "192.168.4.10", "http://example.invalid", form); w.Code != http.StatusForbidden {
		t.Fatal("cross-origin form accepted")
	}
	if w := req(http.MethodPost, portalHost, "/save", "192.168.4.10", "", url.Values{"ssid": {"bad"}}); w.Code != http.StatusForbidden {
		t.Fatal("missing nonce accepted")
	}
	w = req(http.MethodPost, portalHost, "/save", "192.168.4.10", "http://"+portalHost, form)
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "fixture-passphrase") || len(sent) != 1 {
		t.Fatal("save did not hand off credentials privately")
	}
	if w := req(http.MethodPost, portalHost, "/save", "192.168.4.10", "", form); w.Code != http.StatusConflict || len(sent) != 1 {
		t.Fatal("submitted the same candidate twice")
	}
}

func TestProfilesReplaceAndProtectLegacy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	c := credentials{SSID: "lab\nnetwork", Password: "fixture-passphrase"}
	p := encodeProfile(c)
	result, err := saveProfile(path, []profile{{SSID: "74657374"}}, p)
	if err != nil || len(result) != 2 {
		t.Fatal("adding profile lost prior profile")
	}
	data, _ := os.ReadFile(path)
	info, _ := os.Stat(path)
	if bytes.Contains(data, []byte(c.Password)) || info.Mode().Perm() != 0600 {
		t.Fatal("stored profile is not private")
	}
	loaded, err := readProfiles(path)
	if err != nil || !reflect.DeepEqual(loaded, result) {
		t.Fatal("saved profiles did not round trip")
	}
	if again, err := saveProfile(path, result, p); err != nil || len(again) != 2 {
		t.Fatal("replacing the same SSID duplicated the profile")
	}
	var buf bytes.Buffer
	legacy := []byte("ctrl_interface=/other\nupdate_config=1\nnetwork={\nssid=74657374\nkey_mgmt=NONE\n}")
	if err := writeSupplicant(&buf, legacy, "/tmp/test/wpa", []profile{p}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "ssid=74657374") || strings.Contains(buf.String(), c.SSID) ||
		strings.Contains(buf.String(), "/other") || !strings.Contains(buf.String(), "update_config=0") {
		t.Fatal("supplicant config lost a stored SSID or exposed an unencoded input")
	}
}

func TestScanKeepsActualSSID(t *testing.T) {
	data := "bssid / frequency / signal level / flags / ssid\n" +
		"example\t2437\t-65\t[WPA2-PSK-CCMP][ESS]\tClova\\x20Lab\n" +
		"duplicate\t2437\t-70\t[WPA2-PSK-CCMP][ESS]\tClova Lab\n"
	got := parseScan([]byte(data))
	if len(got) != 1 || got[0] != (accessPoint{Name: "Clova Lab", DBM: "-65", Mode: "WPA2"}) {
		t.Fatalf("unexpected scan entries: %#v", got)
	}
}

func TestHostapdReadinessUsesControlState(t *testing.T) {
	dir := t.TempDir()
	if hostapdEnabled(dir) {
		t.Fatal("missing control socket reported AP ready")
	}
	control := filepath.Join(dir, "hostapd")
	if err := os.Mkdir(control, 0700); err != nil {
		t.Fatal(err)
	}
	conn, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: filepath.Join(control, device), Net: "unixgram"})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	go func() {
		var request [64]byte
		for _, response := range []string{"state=DISABLED\n", "state=ENABLED\n"} {
			n, peer, err := conn.ReadFromUnix(request[:])
			if err != nil {
				return
			}
			if string(request[:n]) == "STATUS" {
				_, _ = conn.WriteToUnix([]byte(response), peer)
			}
		}
	}()
	if hostapdEnabled(dir) || !hostapdEnabled(dir) {
		t.Fatal("expected only ENABLED to accept the AP")
	}
}

func TestAPFirewallRollsBackWhenIPv4IsolationFails(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "calls")
	t.Setenv("CLOVA_TEST_FIREWALL_RECORD", record)
	fake := filepath.Join(dir, "fake-firewall")
	body := `#!/bin/sh
printf '%s %s\n' "${0##*/}" "$*" >> "$CLOVA_TEST_FIREWALL_RECORD"
case "${0##*/} $1 $2" in "iptables -I INPUT") exit 1;; esac
`
	if err := os.WriteFile(fake, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	r := &radio{dir: dir, bins: make(map[string]string)}
	for _, name := range []string{"iptables", "ip6tables"} {
		r.bins[name] = filepath.Join(dir, name)
		if err := os.Symlink(fake, r.bins[name]); err != nil {
			t.Fatal(err)
		}
	}
	if closeAP, err := r.protectAP(context.Background()); err == nil || closeAP != nil {
		t.Fatal("partial firewall setup allowed AP to start")
	}
	calls, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	got := string(calls)
	if strings.Count(got, " -D ") != 5 || !strings.Contains(got, "ip6tables -D INPUT -i wlan0") ||
		!strings.Contains(got, "iptables -D FORWARD -o wlan0") {
		t.Fatalf("partial rules not cleaned up: %s", got)
	}
}

type scriptedRadio struct {
	t              *testing.T
	events         []string
	attempt        int
	portalAttempts int
	session        apSession
	succeed        bool
	timeout        bool
}

func (r *scriptedRadio) station(_ context.Context, _ []byte, saved []profile, trial bool, _ <-chan struct{}) (endStation, []accessPoint, error) {
	if trial {
		r.attempt++
		if len(saved) != 1 {
			r.t.Fatal("candidate mixed with saved profiles")
		}
		if r.succeed && r.attempt == 2 {
			return stationValidated, nil, nil
		}
		return stationProvision, nil, nil
	}
	if len(r.events) == 0 {
		r.events = append(r.events, "station")
		return stationProvision, nil, nil
	}
	r.events = append(r.events, "restored")
	return stationStopped, nil, nil
}

func (r *scriptedRadio) hotspot(ctx context.Context, session apSession, _ []accessPoint, first bool) (credentials, error) {
	r.portalAttempts++
	if r.timeout {
		<-ctx.Done()
		return credentials{}, ctx.Err()
	}
	if first {
		r.session = session
	} else if r.session != session {
		r.t.Fatal("retry rotated the active AP session credentials")
	}
	if !r.succeed && r.portalAttempts == 2 {
		return credentials{Cancel: true}, nil
	}
	return credentials{SSID: "NewNetwork", Password: "fixture-passphrase"}, nil
}

func (r *scriptedRadio) voice(_ context.Context, clips ...string) {
	r.events = append(r.events, clips...)
}

func TestSessionRecovery(t *testing.T) {
	for _, tc := range []struct {
		name             string
		success, timeout bool
		portals          int
		notice           string
	}{
		{"bad-passphrase", false, false, 2, "cancel"},
		{"five-minute-window", false, true, 1, "timeout"},
		{"second-candidate-valid", true, false, 2, "saved"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			saved := filepath.Join(dir, "profiles.json")
			legacy := filepath.Join(dir, "legacy.conf")
			old := []byte("network={\nssid=4f6c64\nkey_mgmt=NONE\n}\n")
			if err := os.WriteFile(legacy, old, 0600); err != nil {
				t.Fatal(err)
			}
			r := &scriptedRadio{t: t, succeed: tc.success, timeout: tc.timeout}
			duration := time.Second
			if tc.timeout {
				duration = 10 * time.Millisecond
			}
			if err := run(context.Background(), r, nil, legacy, saved, duration); err != nil {
				t.Fatal(err)
			}
			if r.portalAttempts != tc.portals || !strings.Contains(strings.Join(r.events, ","), tc.notice+",restored") {
				t.Fatalf("unexpected state transitions: %v", r.events)
			}
			data, _ := os.ReadFile(legacy)
			if !bytes.Equal(data, old) {
				t.Fatal("legacy profile changed")
			}
			if tc.success {
				ps, err := readProfiles(saved)
				if err != nil || len(ps) != 1 {
					t.Fatal("tested candidate not committed")
				}
			} else if _, err := os.Stat(saved); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("failed or timed-out candidate was persisted")
			}
		})
	}
}

func TestHotspotIsOpen(t *testing.T) {
	config := hostapdConfig("/tmp/clova-wifi", apSession{ssid: "Clova-Setup-0042"})
	if strings.Contains(config, "wpa") || strings.Contains(config, "passphrase") {
		t.Fatalf("provisioning AP must be open, got:\n%s", config)
	}
	for _, want := range []string{
		"ssid=Clova-Setup-0042", "auth_algs=1", "ignore_broadcast_ssid=0", "max_num_sta=1",
	} {
		if !strings.Contains(config, want) {
			t.Fatalf("hostapd config missing %q:\n%s", want, config)
		}
	}
}

func TestAPSessionName(t *testing.T) {
	for i := 0; i < 20; i++ {
		session, err := newAPSession()
		if err != nil {
			t.Fatal(err)
		}
		if len(session.ssid) != len("Clova-Setup-0000") || !strings.HasPrefix(session.ssid, "Clova-Setup-") {
			t.Fatalf("unexpected hotspot name %q", session.ssid)
		}
		for _, digit := range strings.TrimPrefix(session.ssid, "Clova-Setup-") {
			if digit < '0' || digit > '9' {
				t.Fatalf("hotspot name is not four digits: %q", session.ssid)
			}
		}
	}
}

func TestParseScanSortsBySignal(t *testing.T) {
	raw := []byte("aa:aa:aa:aa:aa:aa\t2437\t-88\t[WPA2-PSK-CCMP][ESS]\tFar\n" +
		"bb:bb:bb:bb:bb:bb\t2412\t-41\t[WPA2-PSK-CCMP][ESS]\tNear\n" +
		"cc:cc:cc:cc:cc:cc\t2462\t-63\t[ESS]\tMiddle\n")
	aps := parseScan(raw)
	if len(aps) != 3 {
		t.Fatalf("expected 3 access points, got %d", len(aps))
	}
	if aps[0].Name != "Near" || aps[1].Name != "Middle" || aps[2].Name != "Far" {
		t.Fatalf("scan results are not strongest-first: %v", aps)
	}
	if aps[1].Mode != "Terbuka" || aps[0].Mode != "WPA2" {
		t.Fatalf("security labels wrong: %v", aps)
	}
}

// TestParseScanFromDevice replays a wpa_cli scan_results dump captured on
// Clova #1 (SSIDs replaced) so the parser keeps working against real vendor
// output: duplicate SSIDs collapse, the hidden entry is dropped, and the list
// is ordered strongest signal first.
func TestParseScanFromDevice(t *testing.T) {
	raw, err := os.ReadFile("testdata/scan-results.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := []accessPoint{
		{Name: "Rumah-Ku", DBM: "-51", Mode: "WPA2"},
		{Name: "Wifi-Tetangga ", DBM: "-69", Mode: "WPA2"},
		{Name: "Warkop", DBM: "-71", Mode: "WPA2"},
		{Name: "Rumah-Ku-5G", DBM: "-74", Mode: "WPA2"},
		{Name: "Kantor", DBM: "-82", Mode: "WPA2"},
		{Name: "Apartemen", DBM: "-83", Mode: "WPA2"},
		{Name: "Tersembunyi-5G", DBM: "-85", Mode: "WPA2"},
		{Name: "Kos", DBM: "-86", Mode: "WPA2"},
	}
	aps := parseScan(raw)
	if len(aps) != len(want) {
		t.Fatalf("got %d access points, want %d: %v", len(aps), len(want), aps)
	}
	for i := range want {
		if aps[i] != want[i] {
			t.Fatalf("entry %d = %v, want %v", i, aps[i], want[i])
		}
		if i > 0 && signalDBM(aps[i-1].DBM) < signalDBM(aps[i].DBM) {
			t.Fatalf("scan results are not strongest-first at %d: %v", i, aps)
		}
	}
}

func TestPortalAcceptsAndroidCaptivePortalPost(t *testing.T) {
	const nonce = "android-session-nonce"
	var sent []credentials
	p := &portal{nonce: nonce, submit: func(c credentials) error { sent = append(sent, c); return nil }}
	open := httptest.NewRequest(http.MethodGet, "http://"+portalHost+"/", nil)
	open.RemoteAddr = "192.168.4.10:40001"
	w := httptest.NewRecorder()
	p.ServeHTTP(w, open)
	if w.Code != http.StatusOK {
		t.Fatalf("captive portal page did not render: %d", w.Code)
	}
	// Android's captive portal WebView reports the origin as "null" and marks
	// the submit as cross-site; both used to be rejected with "Sesi portal
	// tidak valid", which blocked every phone.
	form := url.Values{"ssid": {"Contoh-WiFi"}, "password": {"fixture-passphrase"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40001"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post.Header.Set("Origin", "null")
	post.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusOK || len(sent) != 1 || sent[0].SSID != "Contoh-WiFi" || sent[0].Open {
		t.Fatalf("Android captive portal post was rejected: code=%d sent=%#v", w.Code, sent)
	}
}

func TestPortalRendersTappableNetworks(t *testing.T) {
	p := &portal{nonce: "tap-nonce", aps: []accessPoint{
		{Name: "Contoh-WiFi", Mode: "WPA2", DBM: "-54"},
		{Name: "Warung Kopi", Mode: "Terbuka", DBM: "-80"},
	}}
	r := httptest.NewRequest(http.MethodGet, "http://"+portalHost+"/", nil)
	r.RemoteAddr = "192.168.4.10:40002"
	w := httptest.NewRecorder()
	p.ServeHTTP(w, r)
	body := w.Body.String()
	for _, want := range []string{`data-ssid="Contoh-WiFi"`, `data-ssid="Warung Kopi"`, `data-open="1"`, `data-open="0"`, "getElementById('ssid')"} {
		if !strings.Contains(body, want) {
			t.Fatalf("portal page is missing %q", want)
		}
	}
	csp := w.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'nonce-") || strings.Contains(csp, "script-src 'unsafe-inline'") {
		t.Fatalf("script nonce missing from CSP: %q", csp)
	}
	start := strings.Index(csp, "script-src 'nonce-") + len("script-src 'nonce-")
	scriptNonce := csp[start : start+strings.Index(csp[start:], "'")]
	if !strings.Contains(body, `<script nonce="`+scriptNonce+`">`) {
		t.Fatal("script tag does not carry the CSP nonce")
	}
}

func TestVoicePromptsUseTheDevicePlaybackFormat(t *testing.T) {
	args := strings.Join(voiceArgs("start"), " ")
	for _, want := range []string{"-D plughw:0,0", "-f S16_LE", "-r 48000", "-c 2"} {
		if !strings.Contains(args, want) {
			t.Fatalf("aplay arguments are missing %q: %s", want, args)
		}
	}
	dir := t.TempDir()
	good := filepath.Join(dir, "good.wav")
	writeTestWav(t, good, 48000, 2, 16, 480)
	if format, err := readWavFormat(good); err != nil || !format.playable() {
		t.Fatalf("48 kHz stereo prompt rejected: %v %#v", err, format)
	}
	// The chipmunk regression: 16 kHz mono is what the device used to be fed.
	bad := filepath.Join(dir, "bad.wav")
	writeTestWav(t, bad, 16000, 1, 16, 480)
	if format, err := readWavFormat(bad); err != nil || format.playable() {
		t.Fatalf("16 kHz mono prompt accepted: %v %#v", err, format)
	}
}

func TestBundledVoicePromptsArePlayable(t *testing.T) {
	entries, err := os.ReadDir("../../../wifi-voice")
	if err != nil {
		t.Skip("bundled prompts are not part of this checkout")
	}
	seen := 0
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".wav" {
			continue
		}
		format, err := readWavFormat(filepath.Join("../../../wifi-voice", entry.Name()))
		if err != nil || !format.playable() {
			t.Fatalf("%s is not a 48 kHz stereo prompt: %v %#v", entry.Name(), err, format)
		}
		seen++
	}
	if seen < 16 {
		t.Fatalf("expected 16 bundled prompts, found %d", seen)
	}
}

// The IEEE 802.11i test vector for PBKDF2(HMAC-SHA1, passphrase, SSID, 4096, 256).
func TestProfilePSKMatchesTheStandardVector(t *testing.T) {
	const want = "f42c6fc52df0ebef9ebb4b90b38a5f902e83fe1b135a70e23aed762e9710a12e"
	if got := encodeProfile(credentials{SSID: "IEEE", Password: "password"}).PSK; got != want {
		t.Fatalf("derived PSK = %s, want %s", got, want)
	}
}

func TestSupplicantUsesTheProvenKeyManagement(t *testing.T) {
	var buf bytes.Buffer
	stored := encodeProfile(credentials{SSID: "Contoh-WiFi", Password: "fixture-passphrase"})
	if err := writeSupplicant(&buf, nil, "/tmp/wpa", []profile{stored}); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	// The vendor profile that already works on this device sets only
	// key_mgmt=WPA-PSK; proto/pairwise restrictions only narrowed the set of
	// networks the wizard could join.
	if strings.Contains(got, "proto=") || strings.Contains(got, "pairwise=") {
		t.Fatalf("supplicant config narrows the cipher set: %s", got)
	}
	for _, want := range []string{"key_mgmt=WPA-PSK", "scan_ssid=1", "ssid=" + stored.SSID, "psk=" + stored.PSK} {
		if !strings.Contains(got, want) {
			t.Fatalf("supplicant config is missing %q: %s", want, got)
		}
	}
}

func writeTestWav(t *testing.T, path string, rate, channels, bits uint16, frames int) {
	t.Helper()
	block := int(channels) * int(bits) / 8
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+frames*block))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, channels)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(rate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(rate)*uint32(block))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(block))
	_ = binary.Write(&buf, binary.LittleEndian, bits)
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(frames*block))
	buf.Write(make([]byte, frames*block))
	if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestServerURLIsValidatedBeforeItIsStored(t *testing.T) {
	valid := []string{
		"",
		"   ",
		"https://api.tenclass.net/xiaozhi/ota/",
		"https://xiaozhi.example.com/ota",
		"https://192.168.1.100:8443/xiaozhi/ota/",
		"http://192.168.1.100:8003/xiaozhi/ota/",
		"http://10.0.0.5/ota",
		"http://127.0.0.1:8989/xiaozhi/ota/",
		"http://localhost:8989/xiaozhi/ota/",
	}
	for _, value := range valid {
		if _, err := normalizeServerURL(value); err != nil {
			t.Fatalf("normalizeServerURL(%q) rejected a usable endpoint: %v", value, err)
		}
	}
	// Plain http to a public host would leak the activation token, and anything
	// that is not an http(s) endpoint has no OTA client behind it.
	invalid := []string{
		"api.tenclass.net/xiaozhi/ota/",
		"ftp://api.tenclass.net/xiaozhi/ota/",
		"ws://api.tenclass.net/xiaozhi/ota/",
		"https://",
		"https://user:secret@api.tenclass.net/ota",
		"http://api.tenclass.net/xiaozhi/ota/",
		"http://xiaozhi.example.com/ota",
		"https://api.tenclass.net/ota#frag",
		"https://api.tenclass.net:0/ota",
		"https://api.tenclass.net:99999/ota",
		"https://api.tenclass.net/o ta",
		"https://" + strings.Repeat("a", 250) + ".example.com/ota",
	}
	for _, value := range invalid {
		if got, err := normalizeServerURL(value); err == nil {
			t.Fatalf("normalizeServerURL(%q) accepted an unusable endpoint as %q", value, got)
		}
	}
	if got, err := normalizeServerURL("  https://xiaozhi.example.com/ota  "); err != nil || got != "https://xiaozhi.example.com/ota" {
		t.Fatalf("surrounding whitespace was not trimmed: %q %v", got, err)
	}
}

func TestServerConfigRoundTripAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.json")
	if got := readServerConfigAt(path); got != "" {
		t.Fatalf("missing file should mean the built-in default, got %q", got)
	}
	if err := writeServerConfigAt(path, "https://self.example.com/xiaozhi/ota/"); err != nil {
		t.Fatal(err)
	}
	if got := readServerConfigAt(path); got != "https://self.example.com/xiaozhi/ota/" {
		t.Fatalf("stored endpoint did not come back: %q", got)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("server.json must stay private, got %v", info.Mode().Perm())
	}
	// Clearing the field must restore the default instead of storing "".
	if err := writeServerConfigAt(path, "  "); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cleared endpoint should remove the file, stat err=%v", err)
	}
	if got := readServerConfigAt(path); got != "" {
		t.Fatalf("cleared endpoint should fall back to the default, got %q", got)
	}
	// A hand-edited file with a public http endpoint must not be honoured.
	if err := os.WriteFile(path, []byte(`{"ota_url":"http://api.tenclass.net/ota"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := readServerConfigAt(path); got != "" {
		t.Fatalf("unsafe stored endpoint was honoured: %q", got)
	}
}

func TestPortalSavesServerWithoutTouchingWiFi(t *testing.T) {
	const nonce = "server-nonce"
	submitRead, submitWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	replyRead, replyWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer submitWrite.Close()
	defer replyWrite.Close()
	var sent []credentials
	p := &portal{
		nonce: nonce, aps: []accessPoint{{Name: "Contoh-WiFi", Mode: "WPA2", DBM: "-54"}},
		server: "", reply: bufio.NewReader(replyRead),
		submit: func(c credentials) error {
			sent = append(sent, c)
			return json.NewEncoder(submitWrite).Encode(c)
		},
	}
	// The manager acknowledges the change on the reply pipe.
	acknowledged := make(chan struct{})
	go func() {
		defer close(acknowledged)
		var request credentials
		if err := json.NewDecoder(submitRead).Decode(&request); err != nil {
			return
		}
		reply := portalReply{}
		if !request.ServerOnly {
			reply.Error = "not a server change"
		} else {
			reply.Server = request.Server
		}
		_ = json.NewEncoder(replyWrite).Encode(reply)
	}()
	form := url.Values{"server": {"https://self.example.com/xiaozhi/ota/"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-server", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40003"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post.Header.Set("Origin", "null")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusOK {
		t.Fatalf("server-only save failed: %d %s", w.Code, w.Body.String())
	}
	<-acknowledged
	if len(sent) != 1 || !sent[0].ServerOnly || sent[0].Server != "https://self.example.com/xiaozhi/ota/" || sent[0].SSID != "" {
		t.Fatalf("server change was not forwarded as a server-only request: %#v", sent)
	}
	if !strings.Contains(w.Body.String(), "Server OTA disimpan: https://self.example.com/xiaozhi/ota/") {
		t.Fatalf("saved endpoint was not confirmed to the user: %s", w.Body.String())
	}
	// Reopening the portal must show the stored endpoint, and the Wi-Fi form
	// must still be usable afterwards.
	open := httptest.NewRequest(http.MethodGet, "http://"+portalHost+"/", nil)
	open.RemoteAddr = "192.168.4.10:40003"
	w = httptest.NewRecorder()
	p.ServeHTTP(w, open)
	if !strings.Contains(w.Body.String(), `value="https://self.example.com/xiaozhi/ota/"`) {
		t.Fatal("stored endpoint is not shown when the portal is reopened")
	}
	if !strings.Contains(w.Body.String(), `action="/save"`) {
		t.Fatal("Wi-Fi form disappeared after a server change")
	}
}

func TestPortalRejectsUnusableServer(t *testing.T) {
	const nonce = "server-nonce"
	p := &portal{nonce: nonce, server: "", submit: func(credentials) error {
		t.Fatal("an unusable endpoint must not reach the manager")
		return nil
	}}
	form := url.Values{"server": {"http://api.tenclass.net/xiaozhi/ota/"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-server", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40004"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("plain http to a public host should be refused, got %d", w.Code)
	}
	// A stale nonce must still be rejected on the new endpoint.
	form.Set("nonce", "wrong")
	post = httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-server", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40004"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusForbidden {
		t.Fatalf("server endpoint must keep the nonce check, got %d", w.Code)
	}
}

func TestPortalKeepsHostileSSIDOutOfTheLayout(t *testing.T) {
	// A network name can carry bidirectional overrides and zero-width joiners
	// that would otherwise reorder or break the whole page.
	hostile := "Kafe\u202e\u200b\nWi\u0301fi\u0007  Bersama"
	clean := displaySSID(hostile)
	for _, bad := range []string{"\u202e", "\u200b", "\n", "\u0007"} {
		if strings.Contains(clean, bad) {
			t.Fatalf("display label still contains %q: %q", bad, clean)
		}
	}
	if clean != "Kafe Wi\u0301fi Bersama" {
		t.Fatalf("unexpected display label: %q", clean)
	}
	if got := displaySSID("   "); got != "(tanpa nama)" {
		t.Fatalf("empty name should be labelled, got %q", got)
	}
	if got := displaySSID(strings.Repeat("x", 40)); len([]rune(got)) != maxDisplaySSID+1 {
		t.Fatalf("long name should be truncated with an ellipsis, got %q", got)
	}

	p := &portal{nonce: "ssid-nonce", aps: []accessPoint{{Name: hostile, Mode: "WPA2", DBM: "-61"}}}
	r := httptest.NewRequest(http.MethodGet, "http://"+portalHost+"/", nil)
	r.RemoteAddr = "192.168.4.10:40005"
	w := httptest.NewRecorder()
	p.ServeHTTP(w, r)
	body := w.Body.String()
	if !strings.Contains(body, "Kafe Wi\u0301fi Bersama") {
		t.Fatalf("portal did not render the sanitized label: %s", body)
	}
	// The tappable entry must still fill in the exact network name.
	if !strings.Contains(body, "data-ssid=\"Kafe") {
		t.Fatalf("raw SSID was lost from the tappable entry: %s", body)
	}
}

func TestWakeWordConfigRoundTripAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wakeword.json")
	if got := readWakeWordConfigAt(path); got != "" {
		t.Fatalf("missing file should mean the default, got %q", got)
	}
	if err := writeWakeWordConfigAt(path, "jarvis"); err != nil {
		t.Fatal(err)
	}
	if got := readWakeWordConfigAt(path); got != "jarvis" {
		t.Fatalf("stored wake word did not come back: %q", got)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("wakeword.json must stay private, got %v", info.Mode().Perm())
	}
	// The default is represented by the absence of the file.
	for _, reset := range []string{"", "  ", "alexa", "ALEXA"} {
		if err := writeWakeWordConfigAt(path, "jarvis"); err != nil {
			t.Fatal(err)
		}
		if err := writeWakeWordConfigAt(path, reset); err != nil {
			t.Fatalf("reset via %q failed: %v", reset, err)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("reset via %q should remove the file, stat err=%v", reset, err)
		}
	}
	// A model that is not shipped must never be persisted.
	if err := writeWakeWordConfigAt(path, "jason"); err == nil {
		t.Fatal("an unshipped wake word was accepted")
	}
	if err := os.WriteFile(path, []byte(`{"wake_word":"jason"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := readWakeWordConfigAt(path); got != "" {
		t.Fatalf("unshipped stored wake word was honoured: %q", got)
	}
	if err := writeWakeWordConfigAt(path, "jarvis"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("not json"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := readWakeWordConfigAt(path); got != "" {
		t.Fatalf("corrupt file should fall back to the default, got %q", got)
	}
}

func TestPortalSavesWakeWordWithoutTouchingWiFi(t *testing.T) {
	const nonce = "wake-nonce"
	submitRead, submitWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	replyRead, replyWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer submitWrite.Close()
	defer replyWrite.Close()
	var sent []credentials
	p := &portal{
		nonce: nonce, aps: []accessPoint{{Name: "Contoh-WiFi", Mode: "WPA2", DBM: "-54"}},
		wake: "", reply: bufio.NewReader(replyRead),
		submit: func(c credentials) error {
			sent = append(sent, c)
			return json.NewEncoder(submitWrite).Encode(c)
		},
	}
	acknowledged := make(chan struct{})
	go func() {
		defer close(acknowledged)
		var request credentials
		if err := json.NewDecoder(submitRead).Decode(&request); err != nil {
			return
		}
		reply := portalReply{}
		if !request.WakeOnly {
			reply.Error = "not a wake word change"
		} else {
			reply.WakeWord = request.WakeWord
		}
		_ = json.NewEncoder(replyWrite).Encode(reply)
	}()
	form := url.Values{"wakeword": {"jarvis"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-wakeword", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40006"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post.Header.Set("Origin", "null")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusOK {
		t.Fatalf("wake word save failed: %d %s", w.Code, w.Body.String())
	}
	<-acknowledged
	if len(sent) != 1 || !sent[0].WakeOnly || sent[0].WakeWord != "jarvis" || sent[0].SSID != "" {
		t.Fatalf("wake word change was not forwarded as a wake-only request: %#v", sent)
	}
	// The confirmation must tell the user the phrase to actually say.
	if !strings.Contains(w.Body.String(), `Kata pemicu disimpan: panggil Clova dengan &#34;Hey Jarvis&#34;`) &&
		!strings.Contains(w.Body.String(), `Kata pemicu disimpan: panggil Clova dengan "Hey Jarvis"`) {
		t.Fatalf("saved wake word was not confirmed with the spoken phrase: %s", w.Body.String())
	}
	// Reopening the portal must show the stored choice and keep the Wi-Fi form.
	open := httptest.NewRequest(http.MethodGet, "http://"+portalHost+"/", nil)
	open.RemoteAddr = "192.168.4.10:40006"
	w = httptest.NewRecorder()
	p.ServeHTTP(w, open)
	body := w.Body.String()
	if !strings.Contains(body, `<option value="jarvis" selected>Jarvis</option>`) {
		t.Fatalf("stored wake word is not selected when the portal is reopened: %s", body)
	}
	if !strings.Contains(body, `<option value="alexa">Alexa</option>`) {
		t.Fatalf("the default wake word is missing from the list: %s", body)
	}
	// Only the shipped models are offered: the select must hold exactly two
	// options, so exactly one model can ever be active.
	start := strings.Index(body, `<select id="wakeword"`)
	end := strings.Index(body[start:], "</select>")
	if start < 0 || end < 0 {
		t.Fatalf("wake word select is missing: %s", body)
	}
	if n := strings.Count(body[start:start+end], "<option value="); n != 2 {
		t.Fatalf("wake word select offers %d models, want 2: %s", n, body[start:start+end])
	}
	if !strings.Contains(body, `action="/save"`) {
		t.Fatal("Wi-Fi form disappeared after a wake word change")
	}
}

// A save that never reached the flash must never be reported as a success. The
// manager answers with the value it read back from the file, so a mismatch —
// the exact failure that left "Hey Jarvis" doing nothing while the portal said
// the change was saved — becomes a visible error instead of a green notice.
func TestPortalRefusesUnconfirmedWakeWord(t *testing.T) {
	const nonce = "wake-nonce"
	replyRead, replyWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer replyWrite.Close()
	p := &portal{
		nonce: nonce, wake: "", reply: bufio.NewReader(replyRead),
		submit: func(credentials) error {
			// Claim success but report the old value: nothing was written.
			return json.NewEncoder(replyWrite).Encode(portalReply{WakeWord: ""})
		},
	}
	form := url.Values{"wakeword": {"jarvis"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-wakeword", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40008"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("unconfirmed wake word save must fail, got %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "tidak tersimpan di perangkat") {
		t.Fatalf("the error must say the setting did not reach the device: %s", w.Body.String())
	}
	if p.wake != "" {
		t.Fatalf("the portal adopted an unconfirmed wake word: %q", p.wake)
	}
}

// A manager that never answers must not be read as a success either.
func TestPortalRefusesWakeWordWhenManagerIsSilent(t *testing.T) {
	const nonce = "wake-nonce"
	p := &portal{
		nonce: nonce, wake: "",
		submit: func(credentials) error { return nil },
	}
	form := url.Values{"wakeword": {"jarvis"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-wakeword", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40009"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("a silent manager must not be treated as success, got %d %s", w.Code, w.Body.String())
	}
	if p.wake != "" {
		t.Fatalf("the portal adopted an unconfirmed wake word: %q", p.wake)
	}
}

func TestPortalRejectsUnshippedWakeWord(t *testing.T) {
	const nonce = "wake-nonce"
	p := &portal{nonce: nonce, submit: func(credentials) error {
		t.Fatal("an unshipped wake word must not reach the manager")
		return nil
	}}
	form := url.Values{"wakeword": {"jason"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-wakeword", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40007"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("an unshipped wake word should be refused, got %d", w.Code)
	}
	form.Set("nonce", "wrong")
	post = httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-wakeword", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40007"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusForbidden {
		t.Fatalf("wake word endpoint must keep the nonce check, got %d", w.Code)
	}
}

// The default wake word is represented by the absence of the file, so the
// manager reads it back as "" while the portal asked for "alexa". Comparing the
// raw strings made switching back to Alexa look like a failed save — which is
// exactly what the on-device portal log showed: "wake word set to alexa" then
// "reads back as \"\"", three times, with the phone showing an error each time.
// This drives the real file helpers the manager uses, not a stub.
func TestPortalSavesDefaultWakeWordAfterSwitchingAway(t *testing.T) {
	const nonce = "wake-nonce"
	path := filepath.Join(t.TempDir(), "wakeword.json")

	submitRead, submitWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	replyRead, replyWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer submitWrite.Close()
	defer replyWrite.Close()

	p := &portal{
		nonce: nonce, wake: "jarvis", reply: bufio.NewReader(replyRead),
		submit: func(c credentials) error { return json.NewEncoder(submitWrite).Encode(c) },
	}
	go func() {
		var request credentials
		if err := json.NewDecoder(submitRead).Decode(&request); err != nil {
			return
		}
		reply := portalReply{}
		if err := writeWakeWordConfigAt(path, request.WakeWord); err != nil {
			reply.Error = err.Error()
		} else {
			reply.WakeWord = readWakeWordConfigAt(path)
		}
		_ = json.NewEncoder(replyWrite).Encode(reply)
	}()

	form := url.Values{"wakeword": {"alexa"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-wakeword", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40010"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post.Header.Set("Origin", "null")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, post)

	if w.Code != http.StatusOK {
		t.Fatalf("switching back to the default wake word must succeed, got %d: %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("choosing the default must remove the file, stat err = %v", err)
	}
	if p.wake != "alexa" {
		t.Fatalf("portal did not adopt the default wake word: %q", p.wake)
	}
}

// Saving the wake word the device already uses is a no-op, and must say so
// rather than failing the read-back comparison.
func TestPortalReportsUnchangedDefaultWakeWord(t *testing.T) {
	const nonce = "wake-nonce"
	p := &portal{
		nonce: nonce, wake: "",
		submit: func(credentials) error {
			t.Fatal("an unchanged wake word must not be written again")
			return nil
		},
	}
	form := url.Values{"wakeword": {"alexa"}, "nonce": {nonce}}
	post := httptest.NewRequest(http.MethodPost, "http://"+portalHost+"/save-wakeword", strings.NewReader(form.Encode()))
	post.RemoteAddr = "192.168.4.10:40011"
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, post)
	if w.Code != http.StatusOK {
		t.Fatalf("an unchanged wake word should be a benign no-op, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "tidak berubah") {
		t.Fatalf("the portal must say the wake word was already set: %s", w.Body.String())
	}
	// The no-op must still tell the user which phrase the device is listening
	// for; "not changed" on its own reads like a failure on a phone screen.
	if !strings.Contains(w.Body.String(), "Alexa") {
		t.Fatalf("the no-op must name the active phrase: %s", w.Body.String())
	}
}
