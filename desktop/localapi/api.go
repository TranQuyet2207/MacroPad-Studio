package localapi

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"time"
)

const Addr = "127.0.0.1:48326"
const Origin = "http://" + Addr

func Token() string { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

type API struct {
	UI, Bridge string
	Files      fs.FS
	Call       func(string, []byte) (any, error)
}

func (a API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	deny := func() { http.Error(w, "Forbidden", 403) }
	if r.Host != Addr {
		deny()
		return
	}
	if r.Method == "GET" {
		http.FileServer(http.FS(a.Files)).ServeHTTP(w, r)
		return
	}
	token := a.UI
	origin := Origin
	if r.URL.Path == "/bridge" {
		token = a.Bridge
		origin = ""
	}
	if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("Content-Type") != "application/json" || token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
		deny()
		return
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 525312))
	if e != nil || !json.Valid(b) {
		http.Error(w, "Invalid JSON", 400)
		return
	}
	v, e := a.Call(r.URL.Path, b)
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// Chrome/Edge invoke this executable as a separate stdio-only native host.
func Native(path string) {
	client := http.Client{Timeout: 800 * time.Millisecond, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		var n uint32
		if binary.Read(os.Stdin, binary.LittleEndian, &n) != nil || n == 0 || n > 8192 {
			return
		}
		b := make([]byte, n)
		if _, e := io.ReadFull(os.Stdin, b); e != nil {
			return
		}
		token, e := os.ReadFile(path)
		if e != nil {
			continue
		}
		req, _ := http.NewRequest("POST", Origin+"/bridge", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+string(token))
		res, e := client.Do(req)
		if e != nil {
			continue
		}
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
		if res.StatusCode == 200 {
			if binary.Write(os.Stdout, binary.LittleEndian, uint32(2)) != nil {
				return
			}
			if _, e := os.Stdout.Write([]byte("{}")); e != nil {
				return
			}
		}
	}
}
