package main

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestPublicationTrend(t *testing.T) {
	ctx := context.Background()
	db, err := openDB(filepath.Join(t.TempDir(), "trend.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a, err := registerSite(ctx, db, "example.com")
	if err != nil { t.Fatal(err) }
	b, err := registerSite(ctx, db, "example.net")
	if err != nil { t.Fatal(err) }
	end := time.Date(2026, 12, 31, 20, 0, 0, 0, time.FixedZone("UTC-5", -5*3600))
	empty, err := publicationTrend(ctx, db, a.ID, end, 3)
	if err != nil || len(empty) != 3 || empty[0].Day != "2026-12-30" || empty[2].Day != "2027-01-01" || empty[0].Total != 0 {
		t.Fatalf("empty trend: %+v %v", empty, err)
	}
	candidate := func(site int64, target string) int64 {
		t.Helper()
		id, err := registerPublicationCandidate(ctx, db, site, "https://example.org/listing", target, "fixture")
		if err != nil { t.Fatal(err) }
		return id
	}
	id := candidate(a.ID, "https://example.com/")
	otherSite := candidate(b.ID, "https://example.net/")
	if _, err := db.ExecContext(ctx, "INSERT INTO backlinks(site_id,source_url,target_url) VALUES(?,?,?)", a.ID, "https://example.org/ordinary", "https://example.com/"); err != nil { t.Fatal(err) }
	var ordinary int64
	if err := db.QueryRowContext(ctx,"SELECT id FROM backlinks WHERE site_id=? AND source_url=?",a.ID,"https://example.org/ordinary").Scan(&ordinary); err != nil { t.Fatal(err) }
	add := func(id int64, state, at string) {
		t.Helper()
		_, err := db.ExecContext(ctx, "INSERT INTO backlink_check_history(backlink_id,state,http_status,final_url,evidence,error,checked_at) VALUES(?,?,200,'https://example.org/','[]','',?)", id, state, at)
		if err != nil { t.Fatal(err) }
	}
	add(id, "observed_static", "2026-12-29T23:59:59Z")
	add(id, "observed_static", "2026-12-30T00:00:00Z")
	add(id, "observed_static", "2026-12-30T05:00:00Z")
	add(id, "not_observed_static", "2026-12-30T06:00:00Z")
	add(id, "unavailable", "2027-01-01T12:00:00Z")
	add(id, "truncated", "2027-01-01T23:59:59.999999999Z")
	add(id, "observed_static", "2027-01-02T00:00:00Z")
	add(otherSite, "observed_static", "2026-12-30T12:00:00Z")
	add(ordinary, "observed_static", "2026-12-31T12:00:00Z")
	got, err := publicationTrend(ctx, db, a.ID, end, 3)
	want := []PublicationTrendDay{
		{Day:"2026-12-30", Total:3, Observed:2, Missing:1},
		{Day:"2026-12-31"},
		{Day:"2027-01-01", Total:2, Unavailable:1, Other:1},
	}
	if err != nil || !reflect.DeepEqual(got,want) { t.Fatalf("trend: %+v, want %+v, err=%v",got,want,err) }
	for _, days := range []int{0, -1, 91} {
		if _, err := publicationTrend(ctx,db,a.ID,end,days); err == nil { t.Fatalf("accepted invalid days %d",days) }
	}
	if _, err := publicationTrend(ctx,db,0,end,1); err == nil { t.Fatal("accepted invalid site") }
}
