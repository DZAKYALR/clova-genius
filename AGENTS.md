# AGENTS.md — panduan agen di repo ini

Panduan ini berlaku untuk siapa pun (manusia atau agen AI) yang bekerja di
`clova1-wifi-ap-20261212/source/`. Ia **melengkapi**, bukan menggantikan, kebijakan
keamanan global di `~/AGENTS.md` dan `~/GLOBAL_AGENT_SECURITY_POLICY.md`.

Baca lebih dulu:

| Dokumen | Untuk apa |
| --- | --- |
| [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) | peta besar sistem |
| [`docs/SAFETY_RULES.md`](docs/SAFETY_RULES.md) | **aturan yang tidak boleh dilanggar** |
| [`docs/INSTALLER_ARCHITECTURE.md`](docs/INSTALLER_ARCHITECTURE.md) | installer, mode, gerbang ECC |
| [`docs/FIRMWARE_ARCHITECTURE.md`](docs/FIRMWARE_ARCHITECTURE.md) | firmware di perangkat |
| [`docs/TEST_MATRIX.md`](docs/TEST_MATRIX.md) | apa yang sudah diuji, dengan build mana |
| [`docs/ECC-NAND-NOTES.md`](docs/ECC-NAND-NOTES.md) | ECC, sidik jari kerusakan, `mtd2` |

---

## 1. Status proyek

- **v1.1.0 — beku.** Firmware tidak berubah lagi.
- Tag firmware beku: **`v1.1-clova1-final-20261212` → `30aa504`**. Jangan dipindah.
- Yang masih boleh berubah pada siklus ini: **installer** dan **dokumen**.
- Perangkat uji: **Clova #1** (pengembangan) dan **Clova #2** (uji installer).
  Keduanya milik pemilik. **Jangan sentuh tanpa izin eksplisit.**

---

## 2. Aturan keras

1. **`mtd0`, `mtd2`, `mtd3` tidak pernah ditulis.** Hanya `mtd1` (`system`).
2. **Jangan flash ulang, reboot, atau menulis NAND** tanpa izin pemilik — dan
   **jangan** melakukannya hanya untuk melengkapi laporan.
3. **Jangan melonggarkan proteksi ECC.** Temuan baru tetap memblokir; hanya temuan
   yang terbukti historis (cocok dengan backup terverifikasi SHA256) yang lewat.
4. **Jangan melemahkan guard backup wajib** sebelum menulis firmware.
5. **Jangan menyentuh tag firmware beku** dan jangan `git push --force` ke
   `main`/`master`.
6. **Jangan commit rahasia atau data pribadi** — lihat `.gitignore` dan §4.
7. **Jangan memperbaiki masalah dengan "membuat backup baru"** atau melonggarkan
   proteksi. Bedakan kerusakan historis dari kerusakan baru **berdasarkan bukti**.
8. **Jangan menulis berkas log di installer.** Installer memang tidak menulis log;
   diagnosa diambil dari rantai bukti, bukan dari log.

Aturan lengkap dan tempat penegakannya: [`docs/SAFETY_RULES.md`](docs/SAFETY_RULES.md).

---

## 3. Di mana mengubah apa

| Ingin mengubah | Berkas | Catatan |
| --- | --- | --- |
| nama/versi produk | `windows-installer/internal/edition/edition.go` | **satu-satunya** tempat |
| versi yang dilaporkan perangkat | `/etc/clova-release` (dibuat builder) | deploy inkremental wajib ikut memasangnya |
| urutan langkah installer | `windows-installer/internal/orchestrator/runner.go` | jaga `writesNAND()` |
| gerbang ECC / audit NAND | `windows-installer/internal/sshflash/nand_audit.go` | jaga perbandingan & pin identitas |
| operasi tulis firmware | `windows-installer/internal/sshflash/flasher.go` | jaga guard backup |
| perilaku klien | `core-firmware/client/` | **firmware beku — jangan ubah untuk v1.1** |
| portal Wi-Fi | `core-firmware/client/cmd/clova-wifi/` | idem |
| alat NAND | `core-firmware/tools/clova_nand_tool.c` | idem |

Bila ragu apakah sesuatu "firmware" atau "installer": kalau ia ikut masuk ke
`clova-xiaozhi-v1.1-rootfs.tar.gz`, ia firmware — dan firmware **beku**.

---

## 4. Rahasia & data pribadi

Jangan pernah membaca, menampilkan, atau meng-commit:

- kunci SSH (`~/.ssh/*`), konfigurasi Cloudflare (`~/.cloudflared/*`),
  kredensial `gh` (`~/.config/gh/hosts.yml`);
- berkas `.env*` dengan rahasia aktif, kunci privat (`*.key`, `*.pem`, `*.der`);
- identitas perangkat (`device_id`, `client-id`), konfigurasi Wi-Fi, pairing
  Bluetooth, atau kunci SSH pengguna;
- dump NAND mentah dan backup (`*.bin`, `*.tar.gz`) — lihat `.gitignore`.

Sebelum commit, periksa berkas yang di-stage. Yang boleh di-commit: source code,
tes, dokumen, template contoh (`.example.*`), dan skrip.

---

## 5. Membangun & menguji

```sh
cd windows-installer

go test ./...
GOOS=windows GOARCH=amd64 go vet ./...
./scripts/build_windows.sh /keluaran/ClovaXiaozhiInstaller.exe

python3 scripts/audit_release_package.py <folder-paket | paket.zip>
```

Yang **wajib** hijau sebelum apa pun disebut selesai:

- `go test ./...`
- `go vet GOOS=windows ./...`
- `gofmt -l` (kecuali `internal/ramboot/amlboot.go` dan `ogg_media.go` yang sudah
  tidak rapi sejak sebelum siklus ini)
- `audit_release_package.py` **39/39** pada folder **dan** zip

Installer harus **byte-reproducible**: build ulang dari clone bersih tag yang sama
harus menghasilkan hash yang sama. Zip punya recipe deterministik — lihat
[`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) §7.

---

## 6. Konvensi commit

Pola yang dipakai sepanjang repo:

```
fix(installer): <apa yang diperbaiki dalam kalimat tunggal>
feat(v1.1): <fitur>
docs(v1.1): <dokumen>
test(v1.1): <tes>
chore(v1.1): <perawatan>
```

Badan commit **menjelaskan bukti**: apa yang diamati, mengapa itu salah, apa yang
diganti, dan apa yang **tidak** dilonggarkan. Setiap perbaikan installer diberi
**tag** sendiri (`v1.1-clova1-installer-<topik>-20261212`) dan **tidak** memindahkan
tag firmware beku.

---

## 7. Sebelum menyatakan sesuatu "selesai"

1. Apakah klaimnya punya **bukti**, bukan asumsi?
2. Apakah `mtd0`/`mtd2`/`mtd3` dan guard backup tetap utuh?
3. Apakah proteksi ECC tidak dilonggarkan?
4. Apakah `go test`, `go vet`, `gofmt`, dan **audit paket 39/39** lulus?
5. Apakah artefaknya byte-reproducible?
6. Apakah dokumen (`CHANGELOG.md`, `docs/*`, release notes, checkpoint) ikut
   diperbarui — termasuk `SHA256SUMS` dan bundle?
7. Apakah yang **belum** diuji dinyatakan **belum diuji** — tanpa mengarang
   pengujian dan tanpa flash ulang hanya demi laporan?
