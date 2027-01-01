package main
import("context";"flag";"fmt";"os";"encoding/json";"time")
func runBacklinks(args []string)error{
 f:=flag.NewFlagSet("backlinks",flag.ContinueOnError)
 path:=f.String("db","backlink.db","database");domain:=f.String("domain","","target domain");input:=f.String("input","","optional JSON candidate file");limit:=f.Int("limit",20,"maximum checks")
 if e:=f.Parse(args);e!=nil{return e};if *limit<1||*limit>1000{return fmt.Errorf("invalid limit")}
 h,e:=normalizeDomain(*domain);if e!=nil{return e}
 db,e:=openDB(*path);if e!=nil{return e};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Minute);defer cancel()
 s,e:=registerSite(ctx,db,h);if e!=nil{return e}
 if *input!=""{r,e:=os.Open(*input);if e!=nil{return e};v,e:=importBacklinks(ctx,db,s.ID,r);r.Close();if e!=nil{return e};if e=json.NewEncoder(os.Stdout).Encode(v);e!=nil{return e}}
 v,e:=recheckBacklinks(ctx,db,s.ID,*limit,checkBacklink);if e!=nil{return e};return json.NewEncoder(os.Stdout).Encode(v)
}
