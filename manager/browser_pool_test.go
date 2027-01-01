package main
import("context";"testing";"os";"sync";"fmt";"time")
func TestBrowserPool(t *testing.T){
 if os.Getenv("RUN_BROWSER_TEST")!="1"{t.Skip("explicit browser test required")}
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 p,e:=newBrowserPool(ctx,2);if e!=nil{t.Fatal(e)};defer p.Close()
 var wg sync.WaitGroup
 for i:=0;i<4;i++{wg.Add(1);go func(i int){defer wg.Done();title:=fmt.Sprintf("fixture-%d",i);r,e:=p.InspectFixture(ctx,"<title>"+title+"</title><form><input name='email'></form>");if e!=nil||r.Title!=title||r.Forms!=1{t.Errorf("%+v %v",r,e)}}(i)}
 wg.Wait()
}
