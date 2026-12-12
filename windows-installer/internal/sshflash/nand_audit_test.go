package sshflash

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalECCOnlyClassifiesReadOnlyResult(t *testing.T) {
	const oldReport = "MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n" +
		"MTD1_UBI_SCAN good_ec=895 good_vid=406 empty_ec=0 ec_ecc_err=1 ecc_failed_before=96 ecc_failed_after=100 ecc_corrected_delta=0\nNAND_AUDIT_RO_OK\n"
	const current = "MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n" +
		"MTD1_UBI_SCAN good_ec=895 good_vid=686 empty_ec=0 ec_ecc_err=1 ecc_failed_before=4 ecc_failed_after=8 ecc_corrected_delta=0\nNAND_AUDIT_RO_OK\n"

	folder := t.TempDir()
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte("bootloader fixture")))
	for name, value := range map[string]string{
		"nand-audit.txt": oldReport,
		"mtd0-ecc.bin":   "bootloader fixture",
		"SHA256SUMS.txt": digest + "  mtd0-ecc.bin\n",
	} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name, report, liveDigest string
		historical               bool
	}{
		{"same block with session counters reset", current, digest, true},
		{"different boot partition", current, strings.Repeat("0", 64), false},
		{"different block", strings.ReplaceAll(current, "block=414", "block=415"), digest, false},
		{"additional failures", strings.ReplaceAll(current, "ecc_failed_after=8", "ecc_failed_after=9"), digest, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := makeMockVerifiedClient(t, "")
			original := c.runDetailedHook
			c.runDetailedHook = func(cmd string) ([]byte, []byte, int, error) {
				if cmd == "/tmp/clova-nand-tool audit" {
					return []byte(tc.report), nil, 0, nil
				}
				if strings.Contains(cmd, "dump-ecc /dev/mtd0ro") {
					return []byte(tc.liveDigest + "  -\n"), nil, 0, nil
				}
				return original(cmd)
			}
			hw, err := c.TestRAMBootReadOnly(nil, folder)
			var auditErr *NANDAuditError
			if hw == nil || !errors.As(err, &auditErr) {
				t.Fatalf("expected RAM available with NAND warning, got %v", err)
			}
			if strings.Contains(auditErr.Error(), "backup historis terverifikasi") != tc.historical {
				t.Fatalf("historical classification: %v", auditErr)
			}
			// With no baseline at all, a finding must always block writes.
			if err := c.CheckNANDWriteHealth(nil); !errors.As(err, &auditErr) {
				t.Fatalf("an unproven ECC finding must block writes: %v", err)
			}
			// With a baseline, only a finding that matches it is cleared.
			gated := c.CheckNANDWriteHealth(nil, folder)
			if tc.historical {
				if gated != nil {
					t.Fatalf("a proven-historical finding must not block writes: %v", gated)
				}
			} else if !errors.As(gated, &auditErr) {
				t.Fatalf("a finding that differs from the baseline must block writes: %v", gated)
			}
		})
	}
}

// The device under test: one damaged EC header, the same one on every boot.
const liveECCReport = "MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n" +
	"MTD1_UBI_SCAN good_ec=895 good_vid=686 empty_ec=0 ec_ecc_err=1 ecc_failed_before=0 ecc_failed_after=4 ecc_corrected_delta=0\nNAND_AUDIT_RO_OK\n"

// mockNANDAuditAndBootloader makes the client report the given mtd1 scan and
// answer the live bootloader digest read used to tie a backup to this device.
func mockNANDAuditAndBootloader(c *Client, report, liveDigest string) {
	original := c.runDetailedHook
	c.runDetailedHook = func(cmd string) ([]byte, []byte, int, error) {
		switch {
		case cmd == "/tmp/clova-nand-tool audit":
			return []byte(report), nil, 0, nil
		case strings.Contains(cmd, "dump-ecc /dev/mtd0ro"):
			return []byte(liveDigest + "  -\n"), nil, 0, nil
		}
		return original(cmd)
	}
}

// writeFullBackupFixture lays out the folder a full backup produces, as far as
// the ECC comparison is concerned: the audit report, the bootloader dump the
// manifest pins, and the manifest itself.
func writeFullBackupFixture(t *testing.T, dir, report, content string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
	for name, value := range map[string]string{
		"nand-audit.txt": report,
		"mtd0-ecc.bin":   content,
		"SHA256SUMS.txt": digest + "  mtd0-ecc.bin\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return digest
}

// The operator picks the backup ROOT in the GUI, and every backup the installer
// writes lands in a dated subfolder of it. Reading the audit report from the root
// alone is why a verified full backup never cleared the ECC gate on a real
// device: the gate blocked every write even though the proof was right there.
func TestECCBaselineIsFoundInsideTheBackupRoot(t *testing.T) {
	root := t.TempDir()
	digest := writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-101010"), liveECCReport, "bootloader fixture")

	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, digest)

	if err := c.CheckNANDWriteHealth(nil, root); err != nil {
		t.Fatalf("a verified full backup inside the backup root must clear the gate: %v", err)
	}
}

// Pointing straight at the backup folder must keep working.
func TestECCBaselineIsFoundWhenTheBackupFolderItselfIsSelected(t *testing.T) {
	folder := t.TempDir()
	digest := writeFullBackupFixture(t, folder, liveECCReport, "bootloader fixture")

	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, digest)

	if err := c.CheckNANDWriteHealth(nil, folder); err != nil {
		t.Fatalf("selecting the backup folder itself must clear the gate: %v", err)
	}
}

// A backup that records a different fault proves nothing about this one.
func TestECCGateIgnoresABackupThatRecordsADifferentFault(t *testing.T) {
	root := t.TempDir()
	other := strings.ReplaceAll(liveECCReport, "block=414", "block=415")
	digest := writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-101010"), other, "bootloader fixture")

	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, digest)

	var auditErr *NANDAuditError
	err := c.CheckNANDWriteHealth(nil, root)
	if !errors.As(err, &auditErr) {
		t.Fatalf("a backup recording a different fault must not clear the gate: %v", err)
	}
}

// A backup belonging to another device proves nothing either: the manifest pins
// the bootloader of this device, and that anchor must be checked.
func TestECCGateIgnoresABackupFromAnotherDevice(t *testing.T) {
	root := t.TempDir()
	writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-101010"), liveECCReport, "bootloader fixture")

	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, strings.Repeat("a", 64))

	var auditErr *NANDAuditError
	if err := c.CheckNANDWriteHealth(nil, root); !errors.As(err, &auditErr) {
		t.Fatalf("a backup whose bootloader digest differs must not clear the gate: %v", err)
	}
}

// A corrupt backup must block, and the operator must be told which folder was
// searched and why it did not help — otherwise the block is unexplainable.
func TestECCGateExplainsWhichFolderWasSearched(t *testing.T) {
	root := t.TempDir()
	writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-101010"), liveECCReport, "bootloader fixture")
	// Damage the manifest so the backup can no longer be verified.
	if err := os.WriteFile(filepath.Join(root, "clova-full-backup-20261212-101010", "SHA256SUMS.txt"),
		[]byte(strings.Repeat("0", 64)+"  mtd0-ecc.bin\n"), 0600); err != nil {
		t.Fatal(err)
	}

	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, strings.Repeat("a", 64))

	var auditErr *NANDAuditError
	if err := c.CheckNANDWriteHealth(nil, root); !errors.As(err, &auditErr) {
		t.Fatalf("an unverifiable backup must not clear the gate: %v", err)
	}
	if auditErr.SearchedFolder != root {
		t.Fatalf("the operator must be told which folder was searched, got %q", auditErr.SearchedFolder)
	}
	if auditErr.ProofReason == "" {
		t.Fatalf("the operator must be told why the comparison did not clear the finding")
	}
}

// An empty folder is the common case on a first run: the block must say so and
// name the folder, so the GUI can point the operator at the right place.
func TestECCGateOnAnEmptyFolderNamesTheFolderAndSaysWhatIsMissing(t *testing.T) {
	root := t.TempDir()
	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, strings.Repeat("a", 64))

	var auditErr *NANDAuditError
	if err := c.CheckNANDWriteHealth(nil, root); !errors.As(err, &auditErr) {
		t.Fatalf("an unproven finding must block: %v", err)
	}
	if auditErr.SearchedFolder != root || !strings.Contains(auditErr.ProofReason, "nand-audit.txt") {
		t.Fatalf("expected the folder and the missing report to be named, got %q / %q",
			auditErr.SearchedFolder, auditErr.ProofReason)
	}
}

// A blocked write must never be a dead end: the operator is told which folder
// was searched and both ways to supply a verified baseline.
func TestBlockedWriteTellsTheOperatorWhichFolderToSelect(t *testing.T) {
	root := t.TempDir()
	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, strings.Repeat("a", 64))

	var auditErr *NANDAuditError
	if err := c.CheckNANDWriteHealth(nil, root); !errors.As(err, &auditErr) {
		t.Fatalf("an unproven finding must block: %v", err)
	}
	guidance := auditErr.Guidance()
	for _, want := range []string{root, "Folder Backup / Restore", auditReportName, backupManifestName, "Backup Only"} {
		if !strings.Contains(guidance, want) {
			t.Fatalf("guidance must mention %q, got:\n%s", want, guidance)
		}
	}
}

// The loop that was broken on the device: the installer writes the audit report
// into a dated subfolder of the backup root, so the gate must be able to consume
// a backup the installer itself produced. Otherwise the escape hatch the operator
// is told to use does not actually work.
func TestABackupTheInstallerProducedClearsTheECCGate(t *testing.T) {
	c, _ := makeMockVerifiedClient(t, "")
	original := c.runDetailedHook
	c.runDetailedHook = func(cmd string) ([]byte, []byte, int, error) {
		if cmd == "/tmp/clova-nand-tool audit" {
			return []byte(liveECCReport), nil, 0, nil
		}
		return original(cmd)
	}

	root := t.TempDir()
	hw, err := c.VerifyHardware(nil)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := c.BackupFullNANDComplete(root, hw, nil, nil)
	if err != nil {
		t.Fatalf("full backup must succeed: %v", err)
	}
	if filepath.Dir(receipt.Dir) != root {
		t.Fatalf("expected the backup in a subfolder of %s, got %s", root, receipt.Dir)
	}

	// The live bootloader still hashes to the dump that backup pinned.
	payload := bytes.Repeat([]byte("CLOVA-BACKUP-DATA-"), 128)
	mockNANDAuditAndBootloader(c, liveECCReport, fmt.Sprintf("%x", sha256.Sum256(payload)))

	if err := c.CheckNANDWriteHealth(nil, root); err != nil {
		t.Fatalf("a backup produced by the installer must clear the gate: %v", err)
	}
}

// Configure Only does not create a backup, so an operator can reach the gate with
// the field still empty. The block must still say why, and still tell them which
// field to fill in.
func TestECCGateWithNoFolderSelectedStillTellsTheOperatorWhatToDo(t *testing.T) {
	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, strings.Repeat("a", 64))

	var auditErr *NANDAuditError
	if err := c.CheckNANDWriteHealth(nil, ""); !errors.As(err, &auditErr) {
		t.Fatalf("an unproven finding must block even with no folder selected: %v", err)
	}
	if !strings.Contains(auditErr.ProofReason, "kosong") {
		t.Fatalf("expected the empty field to be named as the reason, got %q", auditErr.ProofReason)
	}
	if !strings.Contains(auditErr.Guidance(), "Folder Backup / Restore") {
		t.Fatalf("guidance must name the field to fill in, got:\n%s", auditErr.Guidance())
	}
}

func TestNANDAuditRejectsFailedCounterWithNoHeaderErrors(t *testing.T) {
	audit, err := readNANDAudit("MTD1_UBI_SCAN good_ec=896 good_vid=688 empty_ec=0 ec_ecc_err=0 ecc_failed_before=0 ecc_failed_after=2 ecc_corrected_delta=0\n")
	if err != nil || audit.eccError() == nil {
		t.Fatalf("expected failed ECC counter to block writes, got %+v, %v", audit, err)
	}
}
