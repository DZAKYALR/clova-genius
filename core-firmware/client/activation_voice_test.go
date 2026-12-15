package main

import (
	"bytes"
	"os"
	"testing"
)

// TestDumpActivationAnnouncement writes the exact bytes the speaker would play
// for a code, so the announcement can be auditioned on a real Clova without
// unbinding it. Test-only: skipped unless CLOVA_ACT_DUMP is set.
func TestDumpActivationAnnouncement(t *testing.T) {
	code := os.Getenv("CLOVA_ACT_DUMP")
	if code == "" {
		t.Skip("set CLOVA_ACT_DUMP=<code> and CLOVA_ACT_OUT=<path> to write a speaker-test fixture")
	}
	pcm := activationAnnouncementPCM(code)
	if len(pcm) == 0 {
		t.Fatalf("code %q produced nothing to play", code)
	}
	if err := os.WriteFile(os.Getenv("CLOVA_ACT_OUT"), pcm, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: %d bytes (%.2f s at 48 kHz stereo)", code, len(pcm), float64(len(pcm))/4/48000)
}

func TestActivationAnnouncementReadsEveryDigitWithPauses(t *testing.T) {
	code := "042197"
	got := activationAnnouncementPCM(code)

	want := append([]byte{}, actVoiceLeadPCM...)
	want = append(want, actSilencePCM(actLeadGapMs)...)
	for i := 0; i < len(code); i++ {
		want = append(want, actVoiceDigitsPCM[code[i]-'0']...)
		if i < len(code)-1 {
			want = append(want, actSilencePCM(actDigitGapMs)...)
		}
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("announcement for %q has %d bytes, want %d", code, len(got), len(want))
	}

	// A leading zero must be spoken: the digit 0 clip has to appear after the lead-in.
	if !bytes.Contains(got, actVoiceDigitsPCM[0]) {
		t.Fatalf("code %q lost its leading zero", code)
	}
}

func TestActivationAnnouncementSkipsNonDigits(t *testing.T) {
	if !bytes.Equal(activationAnnouncementPCM("0 4-2"), activationAnnouncementPCM("042")) {
		t.Fatal("separators in the code changed the spoken digits")
	}
	for _, code := range []string{"", "-", "ABCDEF", "  "} {
		if pcm := activationAnnouncementPCM(code); pcm != nil {
			t.Fatalf("code %q produced %d bytes, want nothing to play", code, len(pcm))
		}
	}
}

func TestAnnounceActivationCodeSpeaksTheLatestCode(t *testing.T) {
	var gotCode string
	var gotPCM []byte
	actAnnounceHook = func(code string, pcm []byte) { gotCode, gotPCM = code, pcm }
	defer func() { actAnnounceHook = nil }()

	app := &ClovaApp{pendingActivationCode: "042197"}
	app.announceActivationCode(app.pendingActivationCode)

	if gotCode != "042197" {
		t.Fatalf("spoke code %q, want 042197", gotCode)
	}
	if !bytes.Equal(gotPCM, activationAnnouncementPCM("042197")) {
		t.Fatal("spoken audio does not match the announced code")
	}

	// An activated device has no pending code, so nothing must be spoken.
	gotCode, gotPCM = "stale", nil
	app.pendingActivationCode = ""
	app.announceActivationCode(app.pendingActivationCode)
	if gotCode != "stale" || gotPCM != nil {
		t.Fatal("an activated device still played an activation announcement")
	}
}

func TestActivationCodeIsForgottenOnceTheDeviceReachesTheServer(t *testing.T) {
	app := &ClovaApp{pendingActivationCode: "042197"}
	if !app.shouldReplayActivationCode() {
		t.Fatal("an unactivated device must replay the code when O is pressed")
	}
	app.markActivated()
	if app.shouldReplayActivationCode() {
		t.Fatal("O must open a session again once the device is activated")
	}
}
