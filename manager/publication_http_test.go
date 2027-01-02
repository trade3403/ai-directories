package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPublicationHTTP(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "report.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	ctx := context.Background()
	a, err := registerSite(ctx, db, "example.com")
	if err != nil { t.Fatal(err) }
	b, err := registerSite(ctx, db, "example.net")
	if err != nil { t.Fatal(err) }
	for _, s := range []Site{a,b} {
		if _, err := registerPublicationCandidate(ctx,db,s.ID,"https://example.org/listing","https://"+s.Domain+"/","fixture"); err != nil { t.Fatal(err) }
	}
	token := strings.Repeat("t",32)
	now := func() time.Time { return time.Date(2027,1,3,2,0,0,0,time.UTC) }
	if _, err := publicationHTTPHandler(db,true,"short",now); err == nil { t.Fatal("weak token accepted") }
	off, err := publicationHTTPHandler(db,false,"",now)
	if err != nil { t.Fatal(err) }
	h, err := publicationHTTPHandler(db,true,token,now)
	if err != nil { t.Fatal(err) }
	query := publicationReportPath+"?site_id="+strconv.FormatInt(a.ID,10)
	request := func(handler http.Handler, method,path,auth,origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method,path,nil)
		if auth != "" { req.Header.Set("Authorization",auth) }
		if origin != "" { req.Header.Set("Origin",origin) }
		w := httptest.NewRecorder()
		handler.ServeHTTP(w,req)
		return w
	}
	auth := "Bearer "+token
	checks := []struct {
		handler http.Handler
		method,path,auth,origin string
		want int
	}{
		{off,"GET",query,auth,"",404},
		{h,"GET","/healthz","","",200},
		{h,"GET",query,"","",401},
		{h,"GET",query,"Bearer wrong","",401},
		{h,"POST",query,auth,"",405},
		{h,"GET",query,auth,"https://example.org",403},
		{h,"GET",query+"&days=91",auth,"",400},
		{h,"GET",query+"&days=0",auth,"",400},
		{h,"GET",query+"&days=1&days=2",auth,"",400},
		{h,"GET",query+"&site_id=2",auth,"",400},
		{h,"GET",query+"&extra=1",auth,"",400},
		{h,"GET",publicationReportPath+"?site_id=9999",auth,"",404},
	}
	for _, c := range checks {
		w := request(c.handler,c.method,c.path,c.auth,c.origin)
		if w.Code != c.want { t.Errorf("%s %s: got %d want %d",c.method,c.path,w.Code,c.want) }
	}
	w := request(h,"GET",query+"&days=2",auth,"")
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("report response: %d %v %s",w.Code,w.Header(),w.Body.String())
	}
	var got publicationDashboard
	if err := json.Unmarshal(w.Body.Bytes(),&got); err != nil { t.Fatal(err) }
	if got.SiteID != a.ID || got.Domain != a.Domain || got.Latest.Total != 1 || got.Latest.Unchecked != 1 || len(got.Trend) != 2 || got.Trend[0].Day != "2027-01-02" || got.Trend[1].Day != "2027-01-03" {
		t.Fatalf("unexpected report: %+v",got)
	}
	w = request(h,"GET",query,auth,"")
	if err := json.Unmarshal(w.Body.Bytes(),&got); err != nil || len(got.Trend) != 30 { t.Fatalf("default range: %d %v",len(got.Trend),err) }
}
