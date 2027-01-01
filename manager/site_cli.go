package main
import("context";"flag";"fmt";"strings";"time";"encoding/json";"os")
func runSites(args []string)error{
 f:=flag.NewFlagSet("sites",flag.ContinueOnError)
 path:=f.String("db","backlink.db","database");domains:=f.String("domains","","comma-separated domains");limit:=f.Int("limit",20,"maximum sites");attempts:=f.Int("attempts",1,"attempts per site")
 if e:=f.Parse(args);e!=nil{return e}
 if *limit<1||*limit>100||*attempts<1||*attempts>3{return fmt.Errorf("invalid bounds")}
 var names []string
 if *domains!=""{for _,v:=range strings.Split(*domains,","){h,e:=normalizeDomain(v);if e!=nil{return e};names=append(names,h)}}
 if len(names)>*limit{return fmt.Errorf("too many domains")}
 db,e:=openDB(*path);if e!=nil{return e};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Minute);defer cancel()
 for _,h:=range names{if _,e=registerSite(ctx,db,h);e!=nil{return e}}
 r,e:=collectSites(ctx,db,*limit,*attempts,collectSite);if e!=nil{return e}
 if e=json.NewEncoder(os.Stdout).Encode(r);e!=nil{return e}
 if r.Failed>0{return fmt.Errorf("%d site collections failed",r.Failed)}
 return nil
}
