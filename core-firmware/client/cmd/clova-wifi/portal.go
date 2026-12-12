package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
)

const portalHost = "192.168.4.1"

type credentials struct {
	SSID     string
	Password string
	Open     bool
	Cancel   bool
}

func (c credentials) valid() bool {
	if len(c.SSID) < 1 || len(c.SSID) > 32 || strings.ContainsRune(c.SSID, 0) {
		return false
	}
	if c.Open {
		return c.Password == ""
	}
	if len(c.Password) < 8 || len(c.Password) > 63 {
		return false
	}
	return strings.IndexFunc(c.Password, func(r rune) bool { return r < 32 || r > 126 }) < 0
}

type accessPoint struct {
	Name string
	DBM  string
	Mode string
}

var page = template.Must(template.New("setup").Parse(`<!doctype html>
<html lang="id"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Wi-Fi Clova</title><style>body{font:1rem system-ui;margin:2rem auto;padding:0 1rem;max-width:32rem}
input,button{font:inherit;padding:.65rem;margin:.35rem 0;max-width:100%;box-sizing:border-box}
input:not([type=checkbox]){width:100%}button{display:block}li{margin:.35rem 0}</style>
<h1>Wi-Fi Clova</h1>
<form action="/save" method="post" autocomplete="off">
<input type="hidden" name="nonce" value="{{.Nonce}}">
<label for="ssid">Nama jaringan (SSID)</label>
<input id="ssid" name="ssid" list="nearby" maxlength="32" required>
<datalist id="nearby">{{range .APs}}<option value="{{.Name}}">{{.Mode}} · {{.DBM}} dBm</option>{{end}}</datalist>
{{if .APs}}<details><summary>Jaringan terdeteksi</summary><ul>{{range .APs}}<li>{{.Name}} · {{.Mode}} · {{.DBM}} dBm</li>{{end}}</ul></details>{{end}}
<label for="password">Sandi Wi-Fi</label>
<input id="password" name="password" type="password" maxlength="63" autocomplete="new-password">
<label><input type="checkbox" name="open" value="yes"> Jaringan terbuka</label>
<p>Clova akan menutup hotspot sementara untuk menguji jaringan. Jika gagal, sambungkan kembali ke hotspot yang sama.</p>
<button>Simpan dan sambungkan</button></form>
<form action="/cancel" method="post"><input type="hidden" name="nonce" value="{{.Nonce}}"><button>Batal</button></form></html>`))

type portal struct {
	mu     sync.Mutex
	owner  string
	nonce  string
	sent   bool
	aps    []accessPoint
	submit func(credentials) error
}

func (p *portal) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Host != portalHost && r.Host != portalHost+":80" {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			http.Redirect(w, r, "http://"+portalHost+"/", http.StatusFound)
		} else {
			http.Error(w, "Alamat portal salah.", http.StatusForbidden)
		}
		return
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		http.Error(w, "Klien tidak dikenal.", http.StatusForbidden)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.owner != "" && p.owner != ip {
		http.Error(w, "Portal sedang digunakan oleh HP lain.", http.StatusLocked)
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/" {
		p.owner = ip
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = page.Execute(w, struct {
			Nonce string
			APs   []accessPoint
		}{p.nonce, p.aps})
		return
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	if r.Method != http.MethodPost || (r.URL.Path != "/save" && r.URL.Path != "/cancel") {
		http.Error(w, "Permintaan tidak didukung.", http.StatusMethodNotAllowed)
		return
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		if ref, err := url.Parse(r.Referer()); err == nil && ref.Host != "" {
			origin = ref.Scheme + "://" + ref.Host
		}
	}
	if p.owner == "" || (origin != "" && origin != "http://"+r.Host) ||
		r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "Sesi portal tidak valid.", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil || subtle.ConstantTimeCompare([]byte(r.PostForm.Get("nonce")), []byte(p.nonce)) != 1 {
		http.Error(w, "Sesi portal tidak valid.", http.StatusForbidden)
		return
	}
	if p.sent {
		http.Error(w, "Permintaan sedang diproses.", http.StatusConflict)
		return
	}
	request := credentials{
		SSID: r.PostForm.Get("ssid"), Password: r.PostForm.Get("password"),
		Open: r.PostForm.Get("open") == "yes", Cancel: r.URL.Path == "/cancel",
	}
	if !request.Cancel && !request.valid() {
		http.Error(w, "Periksa nama jaringan dan sandi, lalu coba lagi.", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if request.Cancel {
		_, _ = io.WriteString(w, "Provisioning dibatalkan. Clova akan mencoba jaringan tersimpan.")
	} else {
		_, _ = io.WriteString(w, "Clova sedang menguji jaringan. Sambungkan kembali ke hotspot ini jika gagal.")
	}
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	p.sent = true
	_ = p.submit(request)
}

// The supervisor passes a prebound socket. This process runs as nobody.
func servePortal() error {
	if os.Geteuid() == 0 {
		// Vendor NAND has a root-only / directory. Drop privileges after exec
		// but before reading the configuration pipe or using the listener.
		if err := syscall.Setgroups(nil); err != nil {
			return err
		}
		if err := syscall.Setgid(65534); err != nil {
			return err
		}
		if err := syscall.Setuid(65534); err != nil {
			return err
		}
	}
	var aps []accessPoint
	if err := json.NewDecoder(io.LimitReader(os.Stdin, 32768)).Decode(&aps); err != nil {
		return errors.New("portal initialization failed")
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return err
	}
	socket := os.NewFile(3, "portal listener")
	ln, err := net.FileListener(socket)
	_ = socket.Close()
	if err != nil {
		return err
	}
	defer ln.Close()
	server := http.Server{
		Handler:           &portal{nonce: hex.EncodeToString(secret[:]), aps: aps, submit: func(c credentials) error { return json.NewEncoder(os.Stdout).Encode(c) }},
		ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 7 * time.Second, WriteTimeout: 7 * time.Second,
		IdleTimeout: 15 * time.Second, MaxHeaderBytes: 4096,
		ErrorLog: log.New(io.Discard, "", 0),
	}
	if _, err := io.WriteString(os.Stdout, "R"); err != nil {
		return err
	}
	return server.Serve(ln)
}
