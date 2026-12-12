package sshflash

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	ubiScanPattern = regexp.MustCompile(`(?m)^MTD1_UBI_SCAN good_ec=(\d+) good_vid=\d+ empty_ec=(\d+) ec_ecc_err=(\d+) ecc_failed_before=(\d+) ecc_failed_after=(\d+) ecc_corrected_delta=\d+\r?$`)
	ecErrorPattern = regexp.MustCompile(`(?m)^MTD1_EC_ECC_ERR (block=\d+ offset=0x[0-9a-f]+ r=-?\d+ errno=\d+ failed_delta=\d+)\r?$`)
)

type nandAudit struct {
	goodHeaders    int
	emptyHeaders   int
	eccBlocks      int
	failedDelta    int
	errorLocations []string
}

// NANDAuditError means that the installer reached RAM Linux, but its
// read-only NAND audit did not clear the device for write operations.
type NANDAuditError struct {
	Detail string
}

func (e *NANDAuditError) Error() string { return e.Detail }

func readNANDAudit(output string) (nandAudit, error) {
	var audit nandAudit
	lines := ubiScanPattern.FindAllStringSubmatch(output, -1)
	if len(lines) != 1 {
		return audit, fmt.Errorf("ringkasan scan UBI mtd1 hilang atau duplikat")
	}
	values := make([]int, 5)
	for i, field := range lines[0][1:] {
		value, err := strconv.Atoi(field)
		if err != nil {
			return audit, fmt.Errorf("angka audit NAND tidak valid: %w", err)
		}
		values[i] = value
	}
	if values[4] < values[3] {
		return audit, fmt.Errorf("penghitung kegagalan ECC tidak konsisten")
	}
	audit.goodHeaders, audit.emptyHeaders, audit.eccBlocks = values[0], values[1], values[2]
	audit.failedDelta = values[4] - values[3]
	for _, match := range ecErrorPattern.FindAllStringSubmatch(output, -1) {
		audit.errorLocations = append(audit.errorLocations, match[1])
	}
	return audit, nil
}

func (a nandAudit) eccError() error {
	if a.eccBlocks == 0 && a.failedDelta == 0 {
		return nil
	}
	return &NANDAuditError{Detail: fmt.Sprintf(
		"Audit NAND mtd1 menemukan %d blok dengan error ECC pada header EC; penghitung kegagalan bertambah %d.",
		a.eccBlocks, a.failedDelta)}
}

func (c *Client) scanNANDReadOnly(logFn LogFunc) (nandAudit, error) {
	if err := c.EnsureNANDTool(logFn); err != nil {
		return nandAudit{}, fmt.Errorf("gagal menyiapkan alat audit NAND di RAM: %w", err)
	}
	out, stderr, code, err := c.RunDetailed("/tmp/clova-nand-tool audit")
	report := string(out)
	if logFn != nil {
		for _, line := range strings.Split(strings.TrimSpace(report), "\n") {
			logFn("[NAND-AUDIT] " + line)
		}
		if len(stderr) != 0 {
			logFn("[NAND-AUDIT-STDERR] " + strings.TrimSpace(string(stderr)))
		}
	}
	if err != nil {
		return nandAudit{}, fmt.Errorf("audit NAND read-only gagal (exit=%d): %w", code, err)
	}
	if code != 0 || !strings.HasSuffix(strings.TrimSpace(report), "NAND_AUDIT_RO_OK") {
		return nandAudit{}, fmt.Errorf("audit NAND read-only tidak selesai (exit=%d)", code)
	}
	return readNANDAudit(report)
}

// CheckNANDWriteHealth gates NAND-backed operations on the ECC audit.
//
// A clean scan clears the device for writing. A finding blocks the write
// unless the caller supplies a checksum-verified historical backup that proves
// the finding is byte-for-byte the one already recorded there — in that case
// the write proceeds with a warning, because the damage predates this session
// and refusing forever would make a device with one bad EC header permanently
// unserviceable. Anything that cannot be proven historical, or that differs
// from the baseline, still blocks.
func (c *Client) CheckNANDWriteHealth(logFn LogFunc, historicalBackup ...string) error {
	audit, err := c.scanNANDReadOnly(logFn)
	if err != nil {
		return err
	}
	finding := audit.eccError()
	if finding == nil {
		return nil
	}
	if len(historicalBackup) != 0 && strings.TrimSpace(historicalBackup[0]) != "" {
		matched, compareErr := c.matchesHistoricalECC(historicalBackup[0], audit)
		switch {
		case compareErr != nil:
			if logFn != nil {
				logFn("[NAND] Pembanding backup historis tidak dapat diverifikasi: " + compareErr.Error())
			}
		case matched:
			if logFn != nil {
				logFn("[NAND] PERINGATAN: " + finding.Error())
				logFn("[NAND] Pola ECC identik dengan backup historis terverifikasi — temuan lama, bukan kerusakan baru. Operasi tulis dilanjutkan.")
			}
			return nil
		}
	}
	return finding
}

func (c *Client) matchesHistoricalECC(folder string, current nandAudit) (bool, error) {
	if folder == "" || current.eccBlocks == 0 || len(current.errorLocations) != current.eccBlocks {
		return false, nil
	}
	report, err := os.ReadFile(filepath.Join(folder, "nand-audit.txt"))
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	previous, err := readNANDAudit(string(report))
	if err != nil {
		return false, err
	}
	if previous.goodHeaders != current.goodHeaders || previous.emptyHeaders != current.emptyHeaders ||
		previous.eccBlocks != current.eccBlocks || previous.failedDelta != current.failedDelta ||
		!slices.Equal(previous.errorLocations, current.errorLocations) {
		return false, nil
	}
	verified, err := VerifySHA256SumsFile(folder, "SHA256SUMS.txt")
	if err != nil {
		return false, err
	}
	expected, ok := verified["mtd0-ecc.bin"]
	if !ok {
		return false, fmt.Errorf("manifest backup tidak memuat mtd0-ecc.bin")
	}

	// Verify the backup against the live device's bootloader partition.
	// Pipe failure must fail the comparison rather than hashing a partial dump.
	out, err := c.Run("set -e; set -o pipefail; /tmp/clova-nand-tool dump-ecc /dev/mtd0ro 2>/dev/null | sha256sum")
	if err != nil {
		return false, err
	}
	actual, _, _ := strings.Cut(strings.TrimSpace(out), " ")
	return strings.EqualFold(actual, expected), nil
}
