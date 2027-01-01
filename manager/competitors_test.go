package main
import("context";"testing";"path/filepath";"strings")
func TestCompetitorGap(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"gap.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 a,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 for _,d:=range []string{"example.org","example.net"}{c,e:=addCompetitor(ctx,db,a.ID,d);if e!=nil{t.Fatal(e)};_,e=importBacklinks(ctx,db,c.ID,strings.NewReader(`[{"source_url":"https://gap.org/a","target_url":"https://`+d+`/"},{"source_url":"https://owned.org/a","target_url":"https://`+d+`/"}]`));if e!=nil{t.Fatal(e)}}
 _,e=importBacklinks(ctx,db,a.ID,strings.NewReader(`[{"source_url":"https://owned.org/b","target_url":"https://example.com/"}]`));if e!=nil{t.Fatal(e)}
 g,e:=backlinkGaps(ctx,db,a.ID);if e!=nil||len(g)!=1||g[0].Host!="gap.org"||g[0].Competitors!=2{t.Fatalf("%+v %v",g,e)}
}
