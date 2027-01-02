package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// PublicationTrendDay contains observation counts, not distinct backlinks or
// confirmed deletions. Empty days explicitly contain zero observations.
type PublicationTrendDay struct {
	Day         string `json:"day"`
	Total       int    `json:"total"`
	Observed    int    `json:"observed"`
	Missing     int    `json:"missing"`
	Unavailable int    `json:"unavailable"`
	Other       int    `json:"other"`
}

// publicationTrend returns up to 90 UTC calendar days ending on the UTC date
// of end (inclusive). History timestamps are stored in UTC by checkBacklink.
func publicationTrend(ctx context.Context, db *sql.DB, site int64, end time.Time, days int) ([]PublicationTrendDay, error) {
	if site <= 0 || end.IsZero() || days < 1 || days > 90 {
		return nil, fmt.Errorf("invalid publication trend range")
	}
	end = end.UTC()
	last := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	first := last.AddDate(0, 0, 1-days)
	const layout = "2006-01-02"
	out := make([]PublicationTrendDay, days)
	index := make(map[string]int, days)
	for i := range out {
		out[i].Day = first.AddDate(0, 0, i).Format(layout)
		index[out[i].Day] = i
	}

	for _, q := range []string{
		"CREATE TABLE IF NOT EXISTS publication_candidates(backlink_id INTEGER PRIMARY KEY REFERENCES backlinks(id),reported_evidence TEXT NOT NULL,reported_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS backlink_check_history(id INTEGER PRIMARY KEY,backlink_id INTEGER NOT NULL REFERENCES backlinks(id),state TEXT NOT NULL,http_status INTEGER NOT NULL,final_url TEXT NOT NULL,evidence TEXT NOT NULL,error TEXT NOT NULL,checked_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS publication_history_backlink_time ON backlink_check_history(backlink_id,checked_at)",
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			return nil, err
		}
	}
	rows, err := db.QueryContext(ctx, `
		SELECT substr(h.checked_at,1,10), COUNT(*),
		       SUM(h.state='observed_static'),
		       SUM(h.state='not_observed_static'),
		       SUM(h.state='unavailable')
		FROM publication_candidates p
		JOIN backlinks b ON b.id=p.backlink_id
		JOIN backlink_check_history h ON h.backlink_id=b.id
		WHERE b.site_id=? AND h.checked_at>=? AND h.checked_at<?
		GROUP BY substr(h.checked_at,1,10)
		ORDER BY 1`, site, first.Format(layout), last.AddDate(0, 0, 1).Format(layout))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var day PublicationTrendDay
		if err := rows.Scan(&day.Day, &day.Total, &day.Observed, &day.Missing, &day.Unavailable); err != nil {
			return nil, err
		}
		day.Other = day.Total-day.Observed-day.Missing-day.Unavailable
		i, ok := index[day.Day]
		if !ok {
			return nil, fmt.Errorf("invalid publication history day")
		}
		out[i] = day
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
