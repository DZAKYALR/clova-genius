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
<title>Wi-Fi Clova</title><style>body{font:1rem system-ui;margin:1.5rem auto;padding:0 1rem;max-width:32rem}
input,button{font:inherit;padding:.7rem;margin:.35rem 0;max-width:100%;box-sizing:border-box}
input:not([type=checkbox]){width:100%}button{cursor:pointer;display:block}h1{font-size:1.35rem}
#nets{list-style:none;padding:0;margin:.5rem 0}
#nets .net{display:flex;justify-content:space-between;align-items:center;gap:.5rem;width:100%;text-align:left;background:#f4f4f5;border:1px solid #d4d4d8;border-radius:.6rem}
#nets .net.sel{background:#e0e7ff;border-color:#6366f1}
#nets .net .meta{color:#52525b;font-size:.85rem;white-space:nowrap}
.save{background:#4f46e5;color:#fff;border:0;border-radius:.6rem;width:100%}</style>
<h1>Wi-Fi Clova</h1>
<form action="/save" method="post" autocomplete="off">
<input type="hidden" name="nonce" value="{{.Nonce}}">
<label for="ssid">Nama jaringan (SSID)</label>
<input id="ssid" name="ssid" list="nearby" maxlength="32" required>
<datalist id="nearby">{{range .APs}}<option value="{{.Name}}">{{.Mode}} · {{.DBM}} dBm</option>{{end}}</datalist>
{{if .APs}}<p>Ketuk salah satu jaringan untuk mengisi kolom di atas:</p><ul id="nets">{{range .APs}}<li><button type="button" class="net" data-ssid="{{.Name}}" data-open="{{if eq .Mode "Terbuka"}}1{{else}}0{{end}}"><span>{{.Name}}</span><span class="meta">{{.Mode}} · {{.DBM}} dBm</span></button></li>{{end}}</ul>{{end}}
<label for="password">Sandi Wi-Fi</label>
<input id="password" name="password" type="password" maxlength="63" autocomplete="new-password">
<label><input type="checkbox" id="open" name="open" value="yes"> Jaringan terbuka (tanpa sandi)</label>
<p>Clova akan menutup hotspot sementara untuk menguji jaringan. Jika gagal, sambungkan kembali ke hotspot yang sama.</p>
<button class="save">Simpan dan sambungkan</button></form>
<form action="/cancel" method="post"><input type="hidden" name="nonce" value="{{.Nonce}}"><button>Batal</button></form>
<script nonce="{{.ScriptNonce}}">(function(){
var ssid=document.getElementById('ssid'),pw=document.getElementById('password'),open=document.getElementById('open');
var nets=document.querySelectorAll('#nets .net');
Array.prototype.forEach.call(nets,function(b){
b.addEventListener('click',function(){
ssid.value=b.getAttribute('data-ssid');
open.checked=b.getAttribute('data-open')==='1';
Array.prototype.forEach.call(nets,function(x){x.classList.remove('sel');});
b.classList.add('sel');
if(!open.checked){pw.focus();}
});
});
})();</script></html>`))

var notice = template.Must(template.New("notice").Parse(`<!doctype html>
<html lang="id"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Wi-Fi Clova</title><body style="font:1rem system-ui;margin:2rem auto;padding:0 1rem;max-width:32rem"><p>{{.}}</p></body></html>`))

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
	if r.Method == http.MethodGet && r.URL.Path == "/" {
		// The AP admits one station at a time, so the first client keeps the page.
		if p.owner != "" && p.owner != ip {
			http.Error(w, "Portal sedang digunakan oleh HP lain.", http.StatusLocked)
			return
		}
		p.owner = ip
		scriptNonce, err := newNonce()
		if err != nil {
			http.Error(w, "Portal tidak siap.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-"+scriptNonce+"'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = page.Execute(w, struct {
			Nonce       string
			ScriptNonce string
			APs         []accessPoint
		}{p.nonce, scriptNonce, p.aps})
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
	// Android's captive portal WebView posts without a usable Origin and marks
	// the request as cross-site, so only an explicitly foreign origin is
	// rejected here. The single-use nonce below is the real protection.
	if origin := requestOrigin(r); origin != "" && !samePortalHost(origin) {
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
	message := "Clova sedang menguji jaringan. Sambungkan kembali ke hotspot ini jika gagal."
	if request.Cancel {
		message = "Pengaturan dibatalkan. Clova akan mencoba jaringan tersimpan."
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = notice.Execute(w, message)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	p.sent = true
	_ = p.submit(request)
}

func newNonce() (string, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(secret[:]), nil
}

// requestOrigin returns the posting origin, or "" when the browser did not send
// one. Android reports "null" for the captive portal WebView.
func requestOrigin(r *http.Request) string {
	if origin := r.Header.Get("Origin"); origin != "" && origin != "null" {
		return origin
	}
	if ref := r.Header.Get("Referer"); ref != "" {
		if parsed, err := url.Parse(ref); err == nil && parsed.Host != "" {
			return parsed.Scheme + "://" + parsed.Host
		}
	}
	return ""
}

func samePortalHost(origin string) bool {
	parsed, err := url.Parse(origin)
	return err == nil && parsed.Hostname() == portalHost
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
	nonce, err := newNonce()
	if err != nil {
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
		Handler:           &portal{nonce: nonce, aps: aps, submit: func(c credentials) error { return json.NewEncoder(os.Stdout).Encode(c) }},
		ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 7 * time.Second, WriteTimeout: 7 * time.Second,
		IdleTimeout: 15 * time.Second, MaxHeaderBytes: 4096,
		ErrorLog: log.New(io.Discard, "", 0),
	}
	if _, err := io.WriteString(os.Stdout, "R"); err != nil {
		return err
	}
	return server.Serve(ln)
}
