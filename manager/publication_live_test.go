package main

import (
 "context"
 "crypto/sha256"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"

 "golang.org/x/net/html"
)

// The expected positive URL is fixed independently of the scanner result.
// IANA's public homepage links to ICANN; this is not a user publication.
func TestPublicationLive(t *testing.T) {
 if os.Getenv("RUN_PUBLICATION_LIVE") != "1" {
  t.Skip("explicit public verification")
 }
 const source = "https://www.iana.org/"
 const positive = "https://www.icann.org/"
 const negative = "https://www.icann.org/nonexistent-a09-fixture"
 ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
 defer cancel()
 db, err := openDB(filepath.Join(t.TempDir(), "live.db"))
 if err != nil { t.Fatal(err) }
 defer db.Close()

 // Diagnostic GET is independent of the actual candidate verification below.
 c := scanClient()
 defer c.CloseIdleConnections()
 req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
 if err != nil { t.Fatal(err) }
 resp, err := c.Do(req)
 if err != nil { t.Fatal(err) }
 raw, err := io.ReadAll(io.LimitReader(resp.Body, (2<<20)+1))
 resp.Body.Close()
 if err != nil { t.Fatal(err) }
 t.Logf("PUBLIC_FIXTURE_RESPONSE status=%d final=%s type=%q bytes=%d sha256=%x", resp.StatusCode, resp.Request.URL, resp.Header.Get("Content-Type"), len(raw), sha256.Sum256(raw))
 if resp.StatusCode != http.StatusOK || len(raw) > 2<<20 { t.Fatal("public fixture unavailable or truncated") }
 z := html.NewTokenizer(strings.NewReader(string(raw)))
 for {
  tt := z.Next()
  if tt == html.ErrorToken { break }
  if tt == html.StartTagToken || tt == html.SelfClosingTagToken {
   n := z.Token()
   if n.Data == "a" {
    for _, a := range n.Attr {
     if a.Key == "href" { t.Logf("PUBLIC_FIXTURE_HREF %q", a.Val) }
    }
   }
  }
 }

 s, err := registerSite(ctx, db, "www.icann.org")
 if err != nil { t.Fatal(err) }
 for _, tc := range []struct{ target, state string }{
  {positive, "observed_static"}, {negative, "not_observed_static"},
 } {
  id, err := registerPublicationCandidate(ctx, db, s.ID, source, tc.target, "public IANA/ICANN fixture")
  if err != nil { t.Fatal(err) }
  v, err := verifyPublicationCandidate(ctx, db, id)
  if err != nil { t.Fatal(err) }
  t.Logf("PUBLIC_LINK target=%s state=%s status=%d final=%s links=%+v error=%q", tc.target, v.State, v.Status, v.FinalURL, v.Links, v.Error)
  if v.Status != http.StatusOK || v.State != tc.state { t.Errorf("target %s: expected %s with HTTP 200, got %+v", tc.target, tc.state, v) }
  if tc.target == positive {
   if len(v.Links) == 0 { t.Errorf("positive candidate has no evidence") }
   for _, link := range v.Links {
    if link.URL != positive { t.Errorf("unexpected positive evidence URL %q", link.URL) }
   }
  } else if len(v.Links) != 0 { t.Errorf("negative candidate has link evidence") }
 }
 r, err := publicationReport(ctx, db, s.ID)
 t.Logf("PUBLIC_REPORT %+v", r)
 if err != nil || r.Total != 2 || r.Observed != 1 || r.Missing != 1 || r.Unchecked != 0 || r.Unavailable != 0 || r.Other != 0 {
  t.Fatalf("public fixture acceptance failed: %+v %v", r, err)
 }
}
