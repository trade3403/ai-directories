package main
import("context";"path/filepath";"sync";"testing";"time")
func TestAgentBudget(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"budget.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 a,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 b,e:=registerSite(ctx,db,"example.org");if e!=nil{t.Fatal(e)}
 now:=time.Now();var wg sync.WaitGroup;ok:=make(chan string,2)
 for _,id:=range []string{"a","b"}{wg.Add(1);go func(id string){defer wg.Done();if reserveAgentTokens(ctx,db,id,a.ID,60,100,80,now)==nil{ok<-id}}(id)}
 wg.Wait();close(ok);var winner string;count:=0;for id:=range ok{winner=id;count++};if count!=1{t.Fatalf("reservations=%d",count)}
 if e=settleAgentTokens(ctx,db,winner,90);e!=nil{t.Fatal(e)}
 if e=reserveAgentTokens(ctx,db,"c",b.ID,20,100,80,now);e==nil{t.Fatal("global overage not blocked")}
 if e=reserveAgentTokens(ctx,db,"d",a.ID,1,100,80,now);e==nil{t.Fatal("site overage not blocked")}
 if e=reserveAgentTokens(ctx,db,"next",a.ID,20,100,80,now.Add(24*time.Hour));e!=nil{t.Fatal(e)}
 if e=settleAgentTokens(ctx,db,winner,0);e==nil{t.Fatal("duplicate settlement")}
}
