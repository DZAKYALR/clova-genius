package orchestrator

import (
	"os"
	"path/filepath"
	"testing"

	"clova-xiaozhi-installer/internal/sshflash"
)

// Every mode that writes mtd1 must clear the ECC audit first, and the two
// read-only modes must stay outside the gate: they are what produces the audit
// report a later write compares against, so gating them would make a device with
// a historical fault unable to obtain the proof that clears it.
func TestOnlyWritingModesAreGatedByTheECCAudit(t *testing.T) {
	for _, mode := range []OperationMode{ModeFreshInstall, ModeUpdateKeepConfig, ModeConfigureOnly, ModeRestoreBackup} {
		if !writesNAND(mode) {
			t.Errorf("mode %d writes mtd1 and must pass the ECC audit", mode)
		}
	}
	for _, mode := range []OperationMode{ModeBackupOnly, ModeTestRAMBootOnly} {
		if writesNAND(mode) {
			t.Errorf("mode %d is read-only and must stay able to create the audit baseline", mode)
		}
	}
}

func TestValidateJobOptionsRequiresSSIDForFreshInstall(t *testing.T) {
	if err := ValidateJobOptions(JobOptions{Mode: ModeFreshInstall}); err == nil {
		t.Fatalf("expected Fresh Install with empty SSID to be rejected")
	}
	if err := ValidateJobOptions(JobOptions{
		Mode:    ModeFreshInstall,
		UserCfg: sshflash.UserConfig{WiFiSSID: "MyHome24G"},
	}); err != nil {
		t.Fatalf("expected Fresh Install with valid SSID to pass: %v", err)
	}
}

func TestFindRootfsAcceptsAnyShippedVersion(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"clova-xiaozhi-v1.2.1-rootfs.tar.gz"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := findRootfs(dir)
	if err != nil {
		t.Fatalf("findRootfs failed for a v1.2.1 rootfs: %v", err)
	}
	if filepath.Base(got) != "clova-xiaozhi-v1.2.1-rootfs.tar.gz" {
		t.Fatalf("findRootfs=%q want the v1.2.1 rootfs", got)
	}
}

func TestFindRootfsRefusesAmbiguousOrMissing(t *testing.T) {
	empty := t.TempDir()
	if _, err := findRootfs(empty); err == nil {
		t.Fatalf("expected an error when no rootfs is present")
	}

	two := t.TempDir()
	for _, name := range []string{"clova-xiaozhi-v1.0-rootfs.tar.gz", "clova-xiaozhi-v1.1-rootfs.tar.gz"} {
		if err := os.WriteFile(filepath.Join(two, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := findRootfs(two); err == nil {
		t.Fatalf("expected an error when two rootfs images are present")
	}
}

// The shipped package must satisfy both the filename pattern findRootfs uses
// and the SHA256SUMS.txt the installer verifies. Checking the real artifact
// catches a rename or a stale checksum that unit fixtures cannot.
func TestShippedPackageFirmwareIsDiscoverable(t *testing.T) {
	home, _ := os.UserHomeDir()
	matches, _ := filepath.Glob(filepath.Join(home, "Clova-Genius", "release-staging", "Clova-Xiaozhi-*", "firmware"))
	if len(matches) == 0 {
		t.Skip("release package not present in this environment")
	}
	for _, fwDir := range matches {
		rootfs, err := findRootfs(fwDir)
		if err != nil {
			t.Fatalf("findRootfs(%s): %v", fwDir, err)
		}
		checked, err := sshflash.VerifySHA256SumsFile(fwDir, "SHA256SUMS.txt")
		if err != nil {
			t.Fatalf("VerifySHA256SumsFile(%s): %v", fwDir, err)
		}
		if _, ok := checked[filepath.Base(rootfs)]; !ok {
			t.Fatalf("%s: rootfs %s is not listed in SHA256SUMS.txt", fwDir, filepath.Base(rootfs))
		}
	}
}
