package engine

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/claudianus/folio/internal/platform"
	"github.com/claudianus/folio/internal/remote"
)

func ServeCompanion(addr string, dry bool) error {
	host := platform.New()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(remote.Page)
	})
	mux.HandleFunc("/c", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		hosthdr := r.Host
		if hosthdr != "" && !strings.HasPrefix(hosthdr, "127.0.0.1") && !strings.HasPrefix(hosthdr, "localhost") && !strings.HasPrefix(addr, "0.0.0.0") {
			http.Error(w, "host", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
		secret, err := LoadPairSecret()
		if err != nil {
			http.Error(w, "no key", 503)
			return
		}
		var c remote.Command
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, "json", 400)
			return
		}
		if err := remote.Verify(secret, c, time.Now(), remote.MaxAge); err != nil {
			http.Error(w, "denied", 403)
			return
		}
		if seenNonce(c.Nonce) {
			http.Error(w, "replay", 409)
			return
		}
		if _, err := ApplyRemote(host, c, dry); err != nil {
			http.Error(w, "fail", 500)
			return
		}
		rememberNonce(c.Nonce)
		Journal("http", c.Op)
		w.WriteHeader(204)
	})
	return http.ListenAndServe(addr, mux)
}
