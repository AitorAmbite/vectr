//go:build devbridge

package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"strings"
	"time"

	"vectr/internal/models"
	"vectr/services"
)

func maybeRunDevBridge(svc *services.APIService) bool {
	devBridgeAddr := flag.String("dev-bridge", "", "Optional loopback-only HTTP bridge for headless UI preview (e.g. 127.0.0.1:9246)")
	flag.Parse()
	if *devBridgeAddr == "" {
		return false
	}
	if !strings.HasPrefix(*devBridgeAddr, "127.0.0.1:") && !strings.HasPrefix(*devBridgeAddr, "localhost:") {
		log.Fatalf("dev-bridge must bind to loopback only (127.0.0.1 or localhost)")
	}
	log.Printf("VECTR dev-bridge listening on http://%s", *devBridgeAddr)
	srv := &http.Server{
		Addr:              *devBridgeAddr,
		Handler:           newDevBridgeHandler(svc),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
	return true
}

func newDevBridgeHandler(svc *services.APIService) http.Handler {
	mux := http.NewServeMux()
	const maxReqBody = 2 << 20 // 2 MB

	writeJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}

	mux.HandleFunc("/api/workspace", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ws, err := svc.LoadWorkspace()
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, ws)
		case http.MethodPost:
			r.Body = http.MaxBytesReader(w, r.Body, maxReqBody)
			var ws models.WorkspaceData
			if err := json.NewDecoder(r.Body).Decode(&ws); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err := svc.SaveWorkspace(ws); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxReqBody)
		var payload struct {
			Request models.RequestSpec `json:"request"`
			EnvID   string             `json:"envId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, svc.SendRequest(payload.Request, payload.EnvID))
	})

	mux.HandleFunc("/api/cancel", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			RequestID string `json:"requestId"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"cancelled": svc.CancelRequest(payload.RequestID)})
	})

	mux.HandleFunc("/api/curl/export", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxReqBody)
		var payload struct {
			Request models.RequestSpec `json:"request"`
			EnvID   string             `json:"envId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"curl": svc.ExportCurl(payload.Request, payload.EnvID)})
	})

	mux.HandleFunc("/api/curl/import", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxReqBody)
		var payload struct {
			Raw string `json:"raw"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		spec, err := svc.ImportCurl(payload.Raw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, spec)
	})

	mux.HandleFunc("/api/collections/export", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		raw, err := svc.ExportCollectionsJSON(r.URL.Query().Get("collectionId"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"json": raw})
	})

	mux.HandleFunc("/api/collections/import", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
		var payload struct {
			Raw string `json:"raw"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		ws, err := svc.ImportCollectionsFromJSON(payload.Raw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, ws)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Vectr-Bridge") != "1" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "missing bridge header"})
			return
		}
		if !strings.HasPrefix(r.Host, "127.0.0.1:") && !strings.HasPrefix(r.Host, "localhost:") {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid host"})
			return
		}
		mux.ServeHTTP(w, r)
	})
}
