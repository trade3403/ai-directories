package main
import("context";"database/sql";"fmt";"net";"net/url";"strings";"golang.org/x/net/idna")
type Site struct{ID int64 `json:"id"`;Domain string `json:"domain"`}
func normalizeDomain(raw string)(string,error){
 raw=strings.TrimSpace(raw);if !strings.Contains(raw,"://"){raw="https://"+raw}
 u,e:=url.Parse(raw);if e!=nil||u.User!=nil||(u.Scheme!="https"&&u.Scheme!="http")||u.Port()!=""||u.RawQuery!=""||u.Fragment!=""||(u.Path!=""&&u.Path!="/"){return "",fmt.Errorf("expected domain or root URL")}
 h,e:=idna.Lookup.ToASCII(strings.TrimSuffix(strings.ToLower(u.Hostname()),"."));if e!=nil||len(h)>253||net.ParseIP(h)!=nil||!strings.Contains(h,"."){return "",fmt.Errorf("invalid domain")}
 for _,label:=range strings.Split(h,"."){if len(label)==0||len(label)>63||strings.HasPrefix(label,"-")||strings.HasSuffix(label,"-"){return "",fmt.Errorf("invalid label")};for _,c:=range label{if !(c>='a'&&c<='z'||c>='0'&&c<='9'||c=='-'){return "",fmt.Errorf("invalid label")}}}
 for _,suffix:=range []string{".localhost",".local",".internal",".test",".invalid"}{if strings.HasSuffix(h,suffix){return "",fmt.Errorf("non-public domain suffix")}}
 return h,nil
}
func registerSite(ctx context.Context,db *sql.DB,raw string)(Site,error){
 h,e:=normalizeDomain(raw);if e!=nil{return Site{},e}
 _,e=db.ExecContext(ctx,"INSERT INTO sites(domain) VALUES(?) ON CONFLICT(domain) DO NOTHING",h);if e!=nil{return Site{},e}
 s:=Site{Domain:h};e=db.QueryRowContext(ctx,"SELECT id FROM sites WHERE domain=?",h).Scan(&s.ID);return s,e
}
func listSites(ctx context.Context,db *sql.DB)([]Site,error){
 rows,e:=db.QueryContext(ctx,"SELECT id,domain FROM sites ORDER BY id");if e!=nil{return nil,e};defer rows.Close()
 out:=[]Site{};for rows.Next(){var s Site;if e=rows.Scan(&s.ID,&s.Domain);e!=nil{return nil,e};out=append(out,s)};return out,rows.Err()
}
