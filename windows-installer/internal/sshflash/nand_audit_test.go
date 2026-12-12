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
//
// These numbers are the ones the installer recorded on Clova #2 in the backup
// `clova-full-backup-20261212-155231` (nand-audit.txt, CreatedUTC
// 2026-12-12T08:52:31Z), so the fixtures below match the real device rather
// than an invented shape.
const liveECCReport = "MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n" +
	"MTD1_UBI_SCAN good_ec=895 good_vid=697 empty_ec=0 ec_ecc_err=1 ecc_failed_before=8 ecc_failed_after=12 ecc_corrected_delta=0\nNAND_AUDIT_RO_OK\n"

// The same device after Configure Only saved Wi-Fi/Xiaozhi/SSH settings into
// /mnt/sys. Writing to UBIFS on mtd1 erases and rewrites erase blocks, so the
// allocation counters move — good_ec down, empty_ec up, good_vid rearranged —
// while the physically damaged block 414 is untouched and still fails exactly
// as before. Total blocks stay 896: 894 UBI + 1 erased + 1 damaged.
const afterConfigureOnlyReport = "MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n" +
	"MTD1_UBI_SCAN good_ec=894 good_vid=701 empty_ec=1 ec_ecc_err=1 ecc_failed_before=8 ecc_failed_after=12 ecc_corrected_delta=0\nNAND_AUDIT_RO_OK\n"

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

// Guard the fixture pair itself: if someone "fixes" a failing test by making the
// two reports identical, the regression test stops testing anything. The pair
// must differ in the volatile allocation counters and agree on the damage.
func TestConfigurationWriteFixtureDiffersOnlyInAllocationCounters(t *testing.T) {
	before, err := readNANDAudit(liveECCReport)
	if err != nil {
		t.Fatal(err)
	}
	after, err := readNANDAudit(afterConfigureOnlyReport)
	if err != nil {
		t.Fatal(err)
	}
	if before.goodHeaders == after.goodHeaders && before.emptyHeaders == after.emptyHeaders {
		t.Fatalf("the fixture pair must differ in the UBIFS allocation counters, "+
			"otherwise it does not reproduce the Clova #2 sequence: good_ec=%d/%d empty_ec=%d/%d",
			before.goodHeaders, after.goodHeaders, before.emptyHeaders, after.emptyHeaders)
	}
	if difference := damageDifference(before, after); difference != "" {
		t.Fatalf("the fixture pair must record the same damage, got: %s", difference)
	}
}

// A baseline that records the same damage must clear the gate no matter where the
// file system happens to have moved its blocks to.
func TestECCBaselineSurvivesAnyAllocationShift(t *testing.T) {
	for _, shift := range []string{
		"good_ec=893 good_vid=697 empty_ec=2",
		"good_ec=894 good_vid=701 empty_ec=1",
		"good_ec=800 good_vid=640 empty_ec=95",
		"good_ec=895 good_vid=690 empty_ec=0",
	} {
		report := strings.Replace(afterConfigureOnlyReport,
			"good_ec=894 good_vid=701 empty_ec=1", shift, 1)
		root := t.TempDir()
		digest := writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-155231"),
			liveECCReport, "bootloader fixture")

		c, _ := makeMockVerifiedClient(t, "")
		mockNANDAuditAndBootloader(c, report, digest)

		if err := c.CheckNANDWriteHealth(nil, root); err != nil {
			t.Fatalf("allocation shift %q must not block a recorded fault: %v", shift, err)
		}
	}
}

// The exact sequence that failed on Clova #2: a full backup records the damaged
// block, Configure Only saves settings into /mnt/sys, the device reboots, and the
// next write is refused because "the ECC pattern differs". It did not differ —
// only the file system had moved. A baseline must survive that.
func TestECCBaselineSurvivesAConfigurationWrite(t *testing.T) {
	root := t.TempDir()
	digest := writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-155231"),
		liveECCReport, "bootloader fixture")

	c, _ := makeMockVerifiedClient(t, "")
	// The device now reports the post-Configure Only scan.
	mockNANDAuditAndBootloader(c, afterConfigureOnlyReport, digest)

	if err := c.CheckNANDWriteHealth(nil, root); err != nil {
		t.Fatalf("a verified baseline must still match after normal UBIFS churn: %v", err)
	}
}

// The same must hold for the RAM boot diagnostic, which shares the comparison.
func TestRAMBootDiagnosticAlsoAcceptsABaselineAfterAConfigurationWrite(t *testing.T) {
	root := t.TempDir()
	digest := writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-155231"),
		liveECCReport, "bootloader fixture")

	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, afterConfigureOnlyReport, digest)

	hw, err := c.TestRAMBootReadOnly(nil, root)
	if hw == nil {
		t.Fatalf("a healthy RAM session must still be reported")
	}
	var auditErr *NANDAuditError
	if !errors.As(err, &auditErr) {
		t.Fatalf("the ECC finding must still be surfaced separately: %v", err)
	}
	if auditErr.ProofReason != "" {
		t.Fatalf("the fault is the recorded one and must not be called unproven: %s", auditErr.ProofReason)
	}
	if !strings.Contains(auditErr.Detail, "cocok dengan backup historis") {
		t.Fatalf("the diagnostic must say the fault matches the verified backup, got: %s", auditErr.Detail)
	}
}

// A genuinely new bad block is not churn: it must block, and the reason must name
// the block so the operator can tell new damage from old.
func TestECCGateBlocksANewlyDamagedBlock(t *testing.T) {
	root := t.TempDir()
	digest := writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-155231"),
		liveECCReport, "bootloader fixture")

	// A second block now fails its EC header read as well.
	newFault := strings.Replace(afterConfigureOnlyReport,
		"MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n",
		"MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n"+
			"MTD1_EC_ECC_ERR block=612 offset=0x04c80000 r=2048 errno=0 failed_delta=4\n", 1)
	newFault = strings.Replace(newFault, "ec_ecc_err=1", "ec_ecc_err=2", 1)
	newFault = strings.Replace(newFault, "good_ec=894", "good_ec=893", 1)

	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, newFault, digest)

	var auditErr *NANDAuditError
	if err := c.CheckNANDWriteHealth(nil, root); !errors.As(err, &auditErr) {
		t.Fatalf("a newly damaged block must block the write: %v", err)
	}
	if !strings.Contains(auditErr.ProofReason, "block=612") {
		t.Fatalf("the reason must name the new block, got: %s", auditErr.ProofReason)
	}
}

// The same block failing harder is also not churn: the recorded failure count is
// part of the evidence, so a block that starts producing more ECC failures blocks.
func TestECCGateBlocksWhenARecordedBlockDegrades(t *testing.T) {
	root := t.TempDir()
	digest := writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-155231"),
		liveECCReport, "bootloader fixture")

	worse := strings.Replace(afterConfigureOnlyReport,
		"block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4",
		"block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=12", 1)
	worse = strings.Replace(worse, "ecc_failed_after=12", "ecc_failed_after=20", 1)

	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, worse, digest)

	var auditErr *NANDAuditError
	if err := c.CheckNANDWriteHealth(nil, root); !errors.As(err, &auditErr) {
		t.Fatalf("a recorded block that now fails harder must block the write: %v", err)
	}
	if !strings.Contains(auditErr.ProofReason, "penghitung kegagalan ECC berubah dari 4 menjadi 12") {
		t.Fatalf("the reason must report the failure-count change, got: %s", auditErr.ProofReason)
	}
}

// The finding itself must carry the evidence, so the GUI log answers "which
// blocks?" without anyone having to reproduce the scan.
func TestNANDFindingNamesTheDamagedBlocks(t *testing.T) {
	c, _ := makeMockVerifiedClient(t, "")
	mockNANDAuditAndBootloader(c, liveECCReport, strings.Repeat("a", 64))

	var auditErr *NANDAuditError
	if err := c.CheckNANDWriteHealth(nil); !errors.As(err, &auditErr) {
		t.Fatalf("an unproven finding must block: %v", err)
	}
	if !strings.Contains(auditErr.Detail, "block=414 offset=0x033c0000") {
		t.Fatalf("the finding must name the damaged block, got: %s", auditErr.Detail)
	}
}

// The RAM boot diagnostic and the write gate must classify a finding identically,
// in every operation mode: they run the same comparison. Whatever the gate
// accepts, the diagnostic must call historical, and whatever the gate refuses,
// the diagnostic must call unproven.
func TestRAMDiagnosticAndWriteGateAgreeOnEveryFixture(t *testing.T) {
	extraBlock := strings.Replace(afterConfigureOnlyReport,
		"MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n",
		"MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4\n"+
			"MTD1_EC_ECC_ERR block=612 offset=0x04c80000 r=2048 errno=0 failed_delta=4\n", 1)
	extraBlock = strings.Replace(extraBlock, "ec_ecc_err=1", "ec_ecc_err=2", 1)
	extraBlock = strings.Replace(extraBlock, "good_ec=894", "good_ec=893", 1)

	harder := strings.Replace(afterConfigureOnlyReport,
		"block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4",
		"block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=12", 1)
	harder = strings.Replace(harder, "ecc_failed_after=12", "ecc_failed_after=20", 1)

	cases := []struct {
		name       string
		report     string
		historical bool
	}{
		{"recorded damage, allocation counters unmoved", liveECCReport, true},
		{"recorded damage after a configuration write", afterConfigureOnlyReport, true},
		{"an additional damaged block", extraBlock, false},
		{"a recorded block failing harder", harder, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			digest := writeFullBackupFixture(t, filepath.Join(root, "clova-full-backup-20261212-155231"),
				liveECCReport, "bootloader fixture")

			gateClient, _ := makeMockVerifiedClient(t, "")
			mockNANDAuditAndBootloader(gateClient, tc.report, digest)
			gateBlocked := gateClient.CheckNANDWriteHealth(nil, root) != nil

			ramClient, _ := makeMockVerifiedClient(t, "")
			mockNANDAuditAndBootloader(ramClient, tc.report, digest)
			hw, ramErr := ramClient.TestRAMBootReadOnly(nil, root)
			var ramAudit *NANDAuditError
			if hw == nil || !errors.As(ramErr, &ramAudit) {
				t.Fatalf("the diagnostic must report the RAM session and the finding separately")
			}
			ramCalledUnproven := ramAudit.ProofReason != ""

			if gateBlocked == tc.historical {
				t.Fatalf("gate blocked=%v, want blocked=%v", gateBlocked, !tc.historical)
			}
			if ramCalledUnproven == tc.historical {
				t.Fatalf("diagnostic called it unproven=%v, want unproven=%v (reason: %s)",
					ramCalledUnproven, !tc.historical, ramAudit.ProofReason)
			}
		})
	}
}

func TestNANDAuditRejectsFailedCounterWithNoHeaderErrors(t *testing.T) {
	audit, err := readNANDAudit("MTD1_UBI_SCAN good_ec=896 good_vid=688 empty_ec=0 ec_ecc_err=0 ecc_failed_before=0 ecc_failed_after=2 ecc_corrected_delta=0\n")
	if err != nil || audit.eccError() == nil {
		t.Fatalf("expected failed ECC counter to block writes, got %+v, %v", audit, err)
	}
}
