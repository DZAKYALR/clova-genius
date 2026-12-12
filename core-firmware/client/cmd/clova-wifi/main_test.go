package main

import (
	"bytes"
	"context"
	"encoding/binary"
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
