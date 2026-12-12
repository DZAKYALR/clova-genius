package sshflash

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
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
	// SearchedFolder is the folder the operator selected, which the installer
	// searched for a verified historical baseline.
	SearchedFolder string
	// ProofReason explains why no verified historical baseline cleared the
	// finding: no report was found, the backup records a different fault, or the
	// backup no longer verifies.
	ProofReason string
}

func (e *NANDAuditError) Error() string { return e.Detail }

// Guidance is the operator-facing instruction for a finding that blocked a
// write. It names the folder that was searched and the two ways to supply a
// verified baseline, so a block is never a dead end.
func (e *NANDAuditError) Guidance() string {
	var b strings.Builder
	b.WriteString("Audit NAND mtd1 tidak dapat membuka izin tulis untuk perangkat ini.\n\n")
	if e.SearchedFolder != "" {
		b.WriteString("Folder backup yang diperiksa:\n" + e.SearchedFolder + "\n\n")
	}
	if e.ProofReason != "" {
		b.WriteString("Hasil pemeriksaan: " + e.ProofReason + "\n\n")
	}
	b.WriteString("Yang bisa dilakukan:\n")
	b.WriteString("1. Bila Anda sudah punya backup lengkap terverifikasi, isi kolom \"Folder Backup / Restore\" dengan " +
		"folder yang memuatnya — folder itu berisi " + auditReportName + " dan " + backupManifestName +
		" (mis. clova-full-backup-*). Installer mencari di folder itu beserta subfolder backup di dalamnya. " +
		"Ulangi operasi setelah itu.\n")
	b.WriteString("2. Bila belum ada, jalankan mode \"Backup Only\" lebih dahulu ke folder yang sama. Backup lengkap " +
		"itu merekam pola ECC mtd1 saat ini, sehingga temuan yang sama dapat dibuktikan sebagai kerusakan lama " +
		"dan bukan kerusakan baru.\n\n")
	b.WriteString("Proteksi ECC ini tidak dapat dilewati: temuan yang baru atau yang belum terbukti tetap memblokir " +
		"penulisan ke NAND, dan bootloader serta mtd0/mtd2/mtd3 tetap tidak pernah disentuh.")
	return b.String()
}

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

func (a nandAudit) eccError() *NANDAuditError {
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

const (
	// auditReportName is the read-only NAND audit report a full backup writes.
	auditReportName = "nand-audit.txt"
	// backupManifestName is the checksum manifest that makes a backup verifiable.
	backupManifestName = "SHA256SUMS.txt"
)

// historicalBackupCandidates lists the folders that may hold a verified
// historical audit report, newest first.
//
// The folder the operator selects is the backup ROOT: every backup the installer
// writes lands in a dated subfolder of it, so the root itself holds no audit
// report. Reading the report from the root alone is why the historical
// comparison never matched a real backup — the gate blocked every write even
// though the proof sat one level down. Selecting a backup folder directly still
// works, because the root is considered first.
func historicalBackupCandidates(root string) []string {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil
	}
	var candidates []string
	if isRegularFile(filepath.Join(root, auditReportName)) {
		candidates = append(candidates, root)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return candidates
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	// Backup folders are named after a timestamp, so descending order is newest first.
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for _, name := range names {
		dir := filepath.Join(root, name)
		if isRegularFile(filepath.Join(dir, auditReportName)) {
			candidates = append(candidates, dir)
		}
	}
	return candidates
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// proveHistoricalECC looks for a checksum-verified backup that already records
// exactly the ECC pattern seen now. It returns the folder that matched, or the
// reason nothing matched so the operator can be told what to do next.
func (c *Client) proveHistoricalECC(root string, current nandAudit) (string, string) {
	if current.eccBlocks == 0 || len(current.errorLocations) != current.eccBlocks {
		return "", "temuan ECC tidak menyertakan lokasi tiap blok, sehingga tidak dapat dibandingkan dengan backup"
	}
	candidates := historicalBackupCandidates(root)
	if len(candidates) == 0 {
		return "", fmt.Sprintf("tidak ada %s di %s maupun di subfolder backup mana pun di dalamnya",
			auditReportName, root)
	}
	var reasons []string
	for _, candidate := range candidates {
		same, err := c.backupRecordsSameFault(candidate, current)
		switch {
		case err != nil:
			reasons = append(reasons, fmt.Sprintf("backup %s tidak dapat diverifikasi: %v", candidate, err))
		case same:
			return candidate, ""
		default:
			reasons = append(reasons, fmt.Sprintf("pola ECC di %s berbeda dari kondisi perangkat sekarang", candidate))
		}
	}
	return "", strings.Join(reasons, "; ")
}

func (c *Client) backupRecordsSameFault(dir string, current nandAudit) (bool, error) {
	report, err := os.ReadFile(filepath.Join(dir, auditReportName))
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
	verified, err := VerifySHA256SumsFile(dir, backupManifestName)
	if err != nil {
		return false, err
	}
	expected, ok := verified["mtd0-ecc.bin"]
	if !ok {
		return false, fmt.Errorf("%s tidak memuat mtd0-ecc.bin", backupManifestName)
	}

	// Tie the backup to this device: the manifest pins the bootloader dump, so
	// the live bootloader must still hash to it. Pipe failure must fail the
	// comparison rather than hash a partial dump.
	out, err := c.Run("set -e; set -o pipefail; /tmp/clova-nand-tool dump-ecc /dev/mtd0ro 2>/dev/null | sha256sum")
	if err != nil {
		return false, err
	}
	actual, _, _ := strings.Cut(strings.TrimSpace(out), " ")
	return strings.EqualFold(actual, expected), nil
}

// CheckNANDWriteHealth gates NAND-backed operations on the ECC audit.
//
// A clean scan clears the device for writing. A finding blocks the write unless
// the selected folder holds a checksum-verified backup that already records the
// same fault — in that case the write proceeds with a warning, because the
// damage predates this session and refusing forever would make a device with one
// bad EC header permanently unserviceable. Anything that cannot be proven
// historical, or that differs from the baseline, still blocks.
func (c *Client) CheckNANDWriteHealth(logFn LogFunc, historicalBackup ...string) error {
	audit, err := c.scanNANDReadOnly(logFn)
	if err != nil {
		return err
	}
	finding := audit.eccError()
	if finding == nil {
		return nil
	}
	if len(historicalBackup) == 0 {
		finding.ProofReason = "tidak ada folder backup yang diberikan, sehingga tidak ada pembanding historis yang dapat diperiksa"
		return finding
	}
	folder := strings.TrimSpace(historicalBackup[0])
	if folder == "" {
		finding.ProofReason = "kolom Folder Backup / Restore masih kosong, sehingga tidak ada pembanding historis yang dapat diperiksa"
		return finding
	}
	finding.SearchedFolder = folder
	matched, reason := c.proveHistoricalECC(folder, audit)
	if matched != "" {
		if logFn != nil {
			logFn("[NAND] PERINGATAN: " + finding.Detail)
			logFn("[NAND] Pola ECC identik dengan backup historis terverifikasi (" + matched +
				") — temuan lama, bukan kerusakan baru. Operasi tulis dilanjutkan.")
		}
		return nil
	}
	finding.ProofReason = reason
	if logFn != nil {
		logFn("[NAND] Temuan ECC belum terbukti historis: " + reason)
		logFn("[NAND] Arahkan folder backup ke folder yang berisi backup lengkap terverifikasi " +
			"(" + auditReportName + " + " + backupManifestName + "), atau jalankan mode Backup Only lebih dahulu.")
	}
	return finding
}
