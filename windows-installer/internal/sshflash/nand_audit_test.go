package sshflash

import (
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

func TestNANDAuditRejectsFailedCounterWithNoHeaderErrors(t *testing.T) {
	audit, err := readNANDAudit("MTD1_UBI_SCAN good_ec=896 good_vid=688 empty_ec=0 ec_ecc_err=0 ecc_failed_before=0 ecc_failed_after=2 ecc_corrected_delta=0\n")
	if err != nil || audit.eccError() == nil {
		t.Fatalf("expected failed ECC counter to block writes, got %+v, %v", audit, err)
	}
}
