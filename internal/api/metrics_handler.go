package api

import (
	"net/http"
	"time"

	"routeviewnet/internal/storage"
)

func (s *Server) handleInterfaces(w http.ResponseWriter, r *http.Request) {
	ifaces, err := s.DB.ListInterfaces(r.Context())
	if err != nil {
		s.Log.Error("list interfaces failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal",
			"The request could not be served; details are in the daemon log")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": ifaces})
}

// handleAppTraffic serves per-app data usage aggregated over the range.
// TCP connections only; the note travels with the payload so every client
// shows the same caveat.
func (s *Server) handleAppTraffic(w http.ResponseWriter, r *http.Request) {
	dur, ok := rangeDuration(r.URL.Query().Get("range"), time.Hour)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid range parameter (use 15m,1h,6h,24h,7d)")
		return
	}
	items, err := s.DB.AppTrafficTotals(r.Context(), time.Now().Add(-dur))
	if err != nil {
		s.Log.Error("aggregate app traffic failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal",
			"The request could not be served; details are in the daemon log")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"note":  "Direct (TCP) connections only. Traffic using other protocols, like some video calls, is not counted.",
	})
}

// handleBandwidth serves downsampled rate history (§10.1.4). The interface
// defaults to the current primary.
func (s *Server) handleBandwidth(w http.ResponseWriter, r *http.Request) {
	dur, ok := rangeDuration(r.URL.Query().Get("range"), time.Hour)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid range parameter (use 15m,1h,6h,24h,7d)")
		return
	}
	iface := r.URL.Query().Get("interface")
	if iface == "" {
		iface = s.Mgr.Primary()
	}
	cfg := s.Cfg.Get()
	bucket := storage.BucketSeconds(int(dur.Seconds()), cfg.Server.MaxHistoryPoints, cfg.Collection.IntervalSeconds)
	points, err := s.DB.BandwidthHistory(r.Context(), iface, time.Now().Add(-dur), bucket)
	if err != nil {
		s.Log.Error("read bandwidth history failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal",
			"The request could not be served; details are in the daemon log")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"interface":      iface,
		"bucket_seconds": bucket,
		"points":         points,
	})
}

func (s *Server) handleLatencyHistory(w http.ResponseWriter, r *http.Request) {
	dur, ok := rangeDuration(r.URL.Query().Get("range"), time.Hour)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid range parameter")
		return
	}
	checks, err := s.DB.RecentLatencyChecks(r.Context(), time.Now().Add(-dur), 500)
	if err != nil {
		s.Log.Error("read latency history failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal",
			"The request could not be served; details are in the daemon log")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": checks})
}

func (s *Server) handleDNSHistory(w http.ResponseWriter, r *http.Request) {
	dur, ok := rangeDuration(r.URL.Query().Get("range"), time.Hour)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid range parameter")
		return
	}
	checks, err := s.DB.RecentDNSChecks(r.Context(), time.Now().Add(-dur), 500)
	if err != nil {
		s.Log.Error("read dns history failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal",
			"The request could not be served; details are in the daemon log")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": checks})
}
