package main

// Local HTTP server: 127.0.0.1 only, net/http, zero dependencies.

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
)

const porta = 19480

func handler() http.Handler {
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, code int, obj any) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(obj)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		actual := porta
		if addr, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
			if tcp, ok := addr.(*net.TCPAddr); ok {
				actual = tcp.Port
			}
		}
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1948", "porta": actual})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		result, _ := bundle(demoInput())
		writeJSON(w, 200, result)
	})
	mux.HandleFunc("/api/bundle", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		var in BundleInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		result, err := bundle(in)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, result)
	})
	return mux
}

func serve() error {
	port := porta
	if v := os.Getenv("ARA_PORT"); v != "" {
		fmt.Sscan(v, &port)
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	fmt.Printf("ara1948 http://127.0.0.1:%d\n", ln.Addr().(*net.TCPAddr).Port)
	return http.Serve(ln, handler())
}
