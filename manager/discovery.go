package main
import("io";"net/url";"strings";"sort";"golang.org/x/net/html")
type pageCandidate struct{URL string;Score int}
func discoverPages(base string,r io.Reader,limit int)[]pageCandidate{
 b,e:=url.Parse(base);if e!=nil||b.Host==""||limit<1{return nil}
 z:=html.NewTokenizer(r);found:=map[string]int{}
 for {tt:=z.Next();if tt==html.ErrorToken{break};if tt!=html.StartTagToken{continue};t:=z.Token();if t.Data!="a"{continue}
 for _,a:=range t.Attr{if a.Key!="href"{continue};u,e:=b.Parse(a.Val);if e!=nil||u.User!=nil||!strings.EqualFold(u.Host,b.Host)||u.Scheme!=b.Scheme{continue};u.Fragment="";u.RawQuery="";p:=strings.ToLower(u.Path);score:=0
 for _,s:=range []string{"pricing","submit","add-tool","add-listing","list-your","advertise","guidelines","faq"}{if strings.Contains(p,s){score=1;if s=="pricing"||s=="submit"{score=3};break}}
 if score>0&&u.String()!=b.String(){found[u.String()]=score}
 }}
 out:=make([]pageCandidate,0,len(found));for u,s:=range found{out=append(out,pageCandidate{u,s})};sort.Slice(out,func(i,j int)bool{if out[i].Score==out[j].Score{return out[i].URL<out[j].URL};return out[i].Score>out[j].Score});if len(out)>limit{out=out[:limit]};return out
}
