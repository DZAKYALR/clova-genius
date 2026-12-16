package sshflash

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"golang.org/x/crypto/ssh"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed fresh121.json
var freshProfile []byte

//go:embed decode.ps1
var decodeScript string

type record121 struct {
	H, S string
	M    int64
}
type profile121 struct {
	F                   map[string]record121
	L                   map[string]string
	Pack, Welcome, Tone string
}
type image121 struct {
	files map[string][]byte
	modes map[string]int64
	links map[string]string
}

const bootSound = "var/lib/clova/assets/sound/system/b_bootUp.mp3"
const system121 = "mtd1-system-backup.tar.gz"

func profile() (profile121, error) {
	var p profile121
	err := json.Unmarshal(freshProfile, &p)
	return p, err
}

// Only copy regular, explicitly named members into memory. No archived path,
// ownership, link or permission is used for writes to the PC or target.
func select121(r io.Reader, want map[string]string, stock bool) (map[string][]byte, error) {
	gz, e := gzip.NewReader(r)
	if e != nil {
		return nil, e
	}
	defer gz.Close()
	raw := &io.LimitedReader{R: gz, N: 160 << 20}
	t := tar.NewReader(raw)
	got := map[string][]byte{}
	seen := map[string]bool{}
	layout := map[string]string{"lib": "usr/lib", "bin": "usr/bin", "sbin": "usr/sbin"}
	for i := 0; ; i++ {
		h, e := t.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		n := strings.TrimPrefix(h.Name, "./")
		n = strings.TrimSuffix(n, "/")
		if n == "" || n == "." {
			continue
		}
		if i > 20000 || path.Clean(n) != n || strings.HasPrefix(n, "/") || strings.HasPrefix(n, "../") || n == ".." || strings.ContainsAny(n, "\\\r\n") || seen[n] {
			return nil, fmt.Errorf("arsip tidak aman atau ganda")
		}
		seen[n] = true
		if target, ok := layout[n]; stock && ok && (h.Typeflag != tar.TypeSymlink || h.Linkname != target) {
			return nil, fmt.Errorf("struktur pabrik tidak cocok")
		}
		if stock && (n == "etc/clova-release" || n == "usr/local/bin/clova-xiaozhi-v2" || n == "etc/xiaozhi") {
			return nil, fmt.Errorf("Xiaozhi sudah terpasang. Gunakan Update Firmware")
		}
		hash, ok := want[n]
		if !ok {
			if stock {
				continue
			}
			return nil, fmt.Errorf("aset tidak terdaftar")
		}
		if h.Typeflag != tar.TypeReg || h.Size > 32<<20 {
			return nil, fmt.Errorf("tipe/ukuran komponen salah")
		}
		v, e := io.ReadAll(t)
		if e != nil {
			return nil, e
		}
		if digest121(v) != hash {
			return nil, fmt.Errorf("profil tidak cocok: %s", n)
		}
		got[n] = v
	}
	if _, e := io.Copy(io.Discard, raw); e != nil {
		return nil, e
	}
	if raw.N == 0 || len(got) != len(want) {
		return nil, fmt.Errorf("arsip terlalu besar atau profil tidak lengkap (%d/%d)", len(got), len(want))
	}
	if stock {
		for n := range layout {
			if !seen[n] {
				return nil, fmt.Errorf("struktur pabrik tidak dikenal")
			}
		}
	}
	return got, nil
}

func wav121(b []byte) ([]byte, error) {
	le := binary.LittleEndian
	if len(b) < 44 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, fmt.Errorf("format audio Windows salah")
	}
	valid := false
	for i := 12; i+8 <= len(b); {
		typ := string(b[i : i+4])
		n := int(le.Uint32(b[i+4 : i+8]))
		i += 8
		if n < 0 || n > len(b)-i {
			break
		}
		v := b[i : i+n]
		if typ == "fmt " && n >= 16 {
			valid = le.Uint16(v) == 1 && le.Uint16(v[2:]) == 2 && le.Uint32(v[4:]) == 48000 && le.Uint16(v[14:]) == 16
		}
		if typ == "data" && valid && n >= 708936 && n <= 760000 && n%4 == 0 {
			out := make([]byte, 708936)
			peak := 0
			for j := 0; j < len(out); j += 2 {
				x := int(float64(int16(le.Uint16(v[j:]))) * 1.412537545)
				if x > 32767 {
					x = 32767
				}
				if x < -32768 {
					x = -32768
				}
				if x > peak {
					peak = x
				}
				le.PutUint16(out[j:], uint16(int16(x)))
			}
			if peak > 1000 {
				return out, nil
			}
		}
		i += n + n%2
	}
	return nil, fmt.Errorf("hasil audio tidak sesuai 48 kHz stereo PCM 16-bit")
}
func decode121(mp3 []byte) ([]byte, error) {
	d, e := os.MkdirTemp("", "cg121-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(d)
	for n, b := range map[string][]byte{"tone.mp3": mp3, "tone.wav": nil} {
		if e = os.WriteFile(filepath.Join(d, n), b, 0600); e != nil {
			return nil, e
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", decodeScript)
	cmd.Dir = d
	if e = cmd.Run(); e != nil {
		return nil, fmt.Errorf("codec MP3 Windows gagal. Periksa Media Feature Pack sebelum mencoba lagi")
	}
	b, e := os.ReadFile(filepath.Join(d, "tone.wav"))
	if e != nil {
		return nil, e
	}
	return wav121(b)
}

func (m *image121) add(n string, v []byte, mode int64) { m.files[n] = v; m.modes[n] = mode }
func ValidateFresh(cfg UserConfig) error {
	s := strings.TrimSpace(cfg.WiFiSSID)
	if len(s) == 0 || len(s) > 32 || strings.ContainsAny(s+cfg.WiFiPassword, "\n\r\x00") || len(cfg.WiFiPassword) > 63 || (len(cfg.WiFiPassword) > 0 && len(cfg.WiFiPassword) < 8) {
		return fmt.Errorf("periksa SSID dan kata sandi Wi-Fi")
	}
	if e := ValidateKey121(cfg); e != nil {
		return e
	}
	_, e := BuildWakeWordJSON(cfg.WakeWord)
	return e
}
func ValidateKey121(cfg UserConfig) error {
	if cfg.EnableSSH {
		k, _, opts, rest, e := ssh.ParseAuthorizedKey([]byte(strings.TrimSpace(cfg.SSHPublicKey)))
		if e != nil || len(opts) != 0 || len(rest) != 0 || k.Type() != ssh.KeyAlgoED25519 || strings.ContainsAny(strings.TrimSpace(cfg.SSHPublicKey), "\r\n") {
			return fmt.Errorf("pilih satu public key Ed25519 (.pub)")
		}
	}
	return nil
}
func make121(fw, dir string, cfg UserConfig, decode func([]byte) ([]byte, error)) (*image121, error) {
	if e := ValidateFresh(cfg); e != nil {
		return nil, e
	}
	p, e := profile()
	if e != nil {
		return nil, e
	}
	wanted := map[string]string{bootSound: p.Tone}
	assets := map[string]string{".welcome": p.Welcome}
	for n, t := range p.F {
		if t.S != "" {
			wanted[t.S] = t.H
		} else {
			assets[n] = t.H
		}
	}
	f, e := os.Open(filepath.Join(dir, system121))
	if e != nil {
		return nil, e
	}
	defer f.Close()
	origin, e := select121(bufio.NewReaderSize(f, 1<<20), wanted, true)
	if e != nil {
		return nil, e
	}
	g, e := os.ReadFile(filepath.Join(fw, "fresh121.gz"))
	if e != nil || digest121(g) != p.Pack {
		return nil, fmt.Errorf("SHA256 fresh121.gz salah")
	}
	local, e := select121(bytes.NewReader(g), assets, false)
	if e != nil {
		return nil, e
	}
	m := &image121{map[string][]byte{}, map[string]int64{}, p.L}
	for n, t := range p.F {
		v := local[n]
		if t.S != "" {
			v = origin[t.S]
		}
		m.add(n, v, t.M)
	}
	d, e := os.ReadFile(filepath.Join(fw, "client-v1.2.1.delta"))
	if e != nil || digest121(d) != "a18c08073bba4d2c8cb2ed7691ecf58ea3daa96c676cf3219e182e15d3538bca" {
		return nil, fmt.Errorf("SHA256 delta salah")
	}
	pcm, e := decode(origin[bootSound])
	if e != nil {
		return nil, e
	}
	if len(pcm) != 708936 || len(local[".welcome"]) != 608372 {
		return nil, fmt.Errorf("panjang audio salah")
	}
	client := append(d[:9537216:9537216], pcm...)
	client = append(client, local[".welcome"]...)
	client = append(client, d[9537216:]...)
	m.add("usr/local/bin/clova-xiaozhi-v2", client, 0755)
	m.add("etc/xiaozhi/client-id", []byte(GenerateUUIDv4()+"\n"), 0600)
	m.add("etc/xiaozhi/wpa_clova.conf", []byte(BuildWPAConf(strings.TrimSpace(cfg.WiFiSSID), cfg.WiFiPassword)), 0600)
	j, e := BuildConfigJSON(cfg)
	if e != nil {
		return nil, e
	}
	m.add("etc/xiaozhi/config.json", j, 0600)
	w, e := BuildWakeWordJSON(cfg.WakeWord)
	if e != nil {
		return nil, e
	}
	if w != nil {
		m.add(strings.TrimPrefix(WakeWordConfigPath, "/"), w, 0600)
	}
	if cfg.EnableSSH {
		key, _, _, _, _ := ssh.ParseAuthorizedKey([]byte(strings.TrimSpace(cfg.SSHPublicKey)))
		m.add("root/.ssh/authorized_keys", ssh.MarshalAuthorizedKey(key), 0600)
		m.add("etc/xiaozhi/enable_ssh", []byte("1\n"), 0600)
		if cfg.SSHAllowedIPs != "" {
			m.add("etc/xiaozhi/ssh_allowed_ips", []byte(strings.ReplaceAll(cfg.SSHAllowedIPs, ",", "\n")+"\n"), 0600)
		}
	}
	return m, nil
}

// Only locally generated directories and regular files travel in this stream.
// Links come from the build-time profile, never from a backup or user input.
func (m *image121) stream(w io.Writer) error {
	tw := tar.NewWriter(w)
	var names []string
	dirs := map[string]bool{"root": true, "var/lib/bluetooth": true, "etc/dropbear": true, "root/.ssh": true}
	for n := range m.files {
		names = append(names, n)
		dirs[path.Dir(n)] = true
	}
	for n := range m.links {
		dirs[path.Dir(n)] = true
	}
	var dn []string
	all := map[string]bool{}
	for d := range dirs {
		for ; d != "."; d = path.Dir(d) {
			if !all[d] {
				all[d] = true
				dn = append(dn, d)
			}
		}
	}
	sort.Strings(dn)
	sort.Strings(names)
	for _, n := range dn {
		mode := int64(0755)
		if strings.HasPrefix(n, "root") || n == "etc/xiaozhi" || n == "etc/dropbear" {
			mode = 0700
		}
		if e := tw.WriteHeader(&tar.Header{Name: n + "/", Typeflag: tar.TypeDir, Mode: mode}); e != nil {
			return e
		}
	}
	var checks bytes.Buffer
	for _, n := range names {
		fmt.Fprintf(&checks, "%s  %s\n", digest121(m.files[n]), n)
	}
	for _, n := range append(names, ".hashes") {
		b, mode := m.files[n], m.modes[n]
		if n == ".hashes" {
			b = checks.Bytes()
			mode = 0600
		}
		if e := tw.WriteHeader(&tar.Header{Name: n, Size: int64(len(b)), Mode: mode}); e != nil {
			return e
		}
		if _, e := tw.Write(b); e != nil {
			return e
		}
	}
	return tw.Close()
}
func (m *image121) linkScript() string {
	var s strings.Builder
	var a []string
	for n := range m.links {
		a = append(a, n)
	}
	sort.Strings(a)
	for _, n := range a {
		fmt.Fprintf(&s, "ln -s '%s' '%s'\n", m.links[n], n)
	}
	return s.String()
}

const prepareFresh = `
set -e
umount /mnt/sys 2>/dev/null || true
ubidetach -m 1 2>/dev/null || true
ubiattach -m 1
mkdir -p /mnt/sys
mount -t ubifs /dev/ubi0_0 /mnt/sys
cd /mnt/sys
for p in etc usr opt var root; do test -d "$p"; test ! -L "$p"; done
for p in bin lib sbin; do test "$(readlink "$p")" = "usr/$p"; done
test ! -e etc/clova-release
test ! -e usr/local/bin/clova-xiaozhi-v2
test ! -e .cg-old
test ! -L .cg-old
test "$(df -k . | tail -1 | awk '{print $4}')" -gt 40960
mkdir -m 700 .cg-new
`
const swapFresh = `
set -e
cd /mnt/sys/.cg-new
sha256sum -c .hashes >/dev/null
test -x usr/bin/busybox
test -x etc/init.d/S99xiaozhi
test -x usr/local/bin/clova-xiaozhi-v2
test -L usr/sbin/init
test -L usr/bin/sh
test "$(df -k . | tail -1 | awk '{print $4}')" -gt 6144
sync
cd ..
mkdir -m 700 .cg-old
recover() {
 trap - EXIT
 set +e
 for p in usr etc opt var root; do
  if test -d ".cg-old/$p"; then
   if test -d "$p"; then mv "$p" ".cg-new/$p" || continue; fi
   mv ".cg-old/$p" "$p"
  fi
 done
 sync
 exit 1
}
trap recover EXIT
for p in root var opt etc usr; do
 mv "$p" ".cg-old/$p"
 mv ".cg-new/$p" "$p"
done
sync
sha256sum -c .cg-new/.hashes >/dev/null
trap - EXIT
rm -f .cg-new/.hashes
rmdir .cg-new
rm -rf .cg-old
sync
`

func (c *Client) matchFresh(dir string) error {
	f := filepath.Join(dir, "mtd2-ecc.bin")
	b, e := os.ReadFile(f)
	if e != nil || len(b) != 1048576 || !bytes.Contains(b, []byte("UBI#")) {
		return fmt.Errorf("partisi identitas tidak sah")
	}
	ok, _, e := c.partitionIdentityMatches("/dev/mtd2ro", f)
	if e != nil || !ok {
		return fmt.Errorf("identitas mtd2 tidak cocok. Dilarang memakai backup unit lain")
	}
	return nil
}
func full121(r *BackupReceipt) error {
	if e := VerifyBackupReceipt(r, true); e != nil {
		return e
	}
	if !r.HasRawRO || len(r.FilesSHA256) != 10 {
		return fmt.Errorf("wajib backup penuh")
	}
	for _, p := range clovaFullMTDSpecs {
		for name, size := range map[string]int64{p.ECCFile: p.ECCSize, p.RawOOBFile: p.RawOOBSize} {
			f := filepath.Join(r.Dir, name)
			st, e := os.Lstat(f)
			if e != nil || !st.Mode().IsRegular() || st.Size() != size {
				return fmt.Errorf("ukuran backup salah: %s", name)
			}
		}
	}
	for _, n := range []string{"mtd0-ecc.bin", "mtd1-ecc.bin", "mtd2-ecc.bin", "mtd3-ecc.bin", "mtd0-raw-oob.bin", "mtd1-raw-oob.bin", "mtd2-raw-oob.bin", "mtd3-raw-oob.bin", system121, "user-config-checkpoint.tar.gz"} {
		if len(r.FilesSHA256[n]) != 64 || (n == system121 || n == "mtd2-ecc.bin") && VerifyFileSHA256(filepath.Join(r.Dir, n), r.FilesSHA256[n]) != nil {
			return fmt.Errorf("manifest tidak lengkap")
		}
	}
	return nil
}
func (c *Client) FreshInstall(pkg string, r *BackupReceipt, cfg UserConfig, prog ProgressFunc, logFn LogFunc) error {
	if e := full121(r); e != nil {
		return e
	}
	if r.owner != c || c == nil || c.sshClient == nil || filepath.Base(pkg) != "fresh121.gz" {
		return fmt.Errorf("backup harus baru dari sesi ini")
	}
	if prog != nil {
		prog("Fresh", 10, "Memeriksa komponen firmware pabrik")
	}
	if e := c.matchFresh(r.Dir); e != nil {
		return e
	}
	m, e := make121(filepath.Dir(pkg), r.Dir, cfg, decode121)
	if e != nil {
		return e
	}
	if e = c.CheckNANDWriteHealth(logFn); e != nil {
		return e
	}
	if e = c.matchFresh(r.Dir); e != nil {
		return e
	}
	if prog != nil {
		prog("Fresh", 45, "Menyiapkan sistem baru di mtd1")
	}
	defer func() {
		if e != nil {
			_, _ = c.Run("sync; umount /mnt/sys && ubidetach -m 1")
		}
	}()
	if _, e = c.Run(prepareFresh); e != nil {
		return fmt.Errorf("ruang atau struktur mtd1 tidak sesuai: %w", e)
	}
	staged := true
	defer func() {
		if staged {
			_, _ = c.Run("cd /mnt/sys && test ! -e .cg-old && rm -rf .cg-new")
		}
	}()
	sess, err := c.sshClient.NewSession()
	if err != nil {
		e = err
		return e
	}
	defer sess.Close()
	reader, writer := io.Pipe()
	defer reader.Close()
	sess.Stdin = reader
	done := make(chan error, 1)
	go func() { err := m.stream(writer); writer.CloseWithError(err); done <- err }()
	e = sess.Run("set -e; cd /mnt/sys/.cg-new; tar -xf -")
	reader.Close()
	streamErr := <-done
	if e != nil || streamErr != nil {
		e = fmt.Errorf("transfer staging gagal, sistem lama dipertahankan")
		return e
	}
	if _, e = c.Run("set -e; cd /mnt/sys/.cg-new\n" + m.linkScript()); e != nil {
		return e
	}
	if prog != nil {
		prog("Fresh", 85, "Memverifikasi berkas dan mengganti sistem")
	}
	if _, e = c.Run(swapFresh); e != nil {
		return fmt.Errorf("gagal saat penggantian, periksa backup dan pemulihan: %w", e)
	}
	staged = false
	_, e = c.Run("sync && umount /mnt/sys && ubidetach -m 1 || exit 1; (sleep 1; reboot -f) >/dev/null 2>&1 &")
	return e
}
