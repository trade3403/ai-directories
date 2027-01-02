package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const publicationReportPath = "/api/v1/publication/report"

type publicationDashboard struct {
	SiteID int64                 `json:"site_id"`
	Domain string                `json:"domain"`
	AsOf   string                `json:"as_of"`
	Latest PublicationReport     `json:"latest"`
	Trend  []PublicationTrendDay `json:"trend"`
}

// The optional local-admin API is disabled by default. The configured token
// grants access to all sites, not a per-site or multi-tenant authorization.
func publicationHTTPHandler(db *sql.DB, enabled bool, token string, now func() time.Time) (http.Handler, error) {
	base := handler(db)
	if !enabled {
		return base, nil
	}
	if len(token) < 32 || strings.IndexFunc(token, unicode.IsSpace) >= 0 {
		return nil, fmt.Errorf("publication reports require a non-whitespace admin token of at least 32 bytes")
	}
	if now == nil {
		now = time.Now
	}
	expected := sha256.Sum256([]byte("Bearer " + token))
	mux := http.NewServeMux()
	mux.Handle("/", base)
	mux.HandleFunc(publicationReportPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Reject cross-origin browser requests; no CORS access is enabled.
		if r.Header.Get("Origin") != "" {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		auth := r.Header.Values("Authorization")
		if len(auth) != 1 || !strings.HasPrefix(auth[0], "Bearer ") {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		actual := sha256.Sum256([]byte(auth[0]))
		if subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(q["site_id"]) != 1 || len(q["days"]) > 1 {
			http.Error(w, "invalid report query", http.StatusBadRequest)
			return
		}
		for key := range q {
			if key != "site_id" && key != "days" {
				http.Error(w, "invalid report query", http.StatusBadRequest)
				return
			}
		}
		site, err := strconv.ParseInt(q.Get("site_id"), 10, 64)
		if err != nil || site <= 0 {
			http.Error(w, "invalid site_id", http.StatusBadRequest)
			return
		}
		days := 30
		if q.Has("days") {
			days, err = strconv.Atoi(q.Get("days"))
			if err != nil || days < 1 || days > 90 {
				http.Error(w, "days must be 1-90", http.StatusBadRequest)
				return
			}
		}
		ctx := r.Context()
		var domain string
		err = db.QueryRowContext(ctx, "SELECT domain FROM sites WHERE id=?", site).Scan(&domain)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "site not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "report unavailable", http.StatusServiceUnavailable)
			return
		}
		end := now().UTC()
		latest, err := publicationReport(ctx, db, site)
		if err != nil {
			http.Error(w, "report unavailable", http.StatusServiceUnavailable)
			return
		}
		trend, err := publicationTrend(ctx, db, site, end, days)
		if err != nil {
			http.Error(w, "report unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(publicationDashboard{SiteID: site, Domain: domain, AsOf: end.Format(time.RFC3339), Latest: latest, Trend: trend})
	})
	return mux, nil
}
