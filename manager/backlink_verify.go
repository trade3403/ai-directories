package main
import("io";"net/url";"strings";"golang.org/x/net/html";"fmt")
type LinkEvidence struct{URL,Anchor string;Rel []string; Attributes LinkAttributes}
func inspectBacklink(r io.Reader,source,target string)([]LinkEvidence,error){
 base,e:=url.Parse(source);if e!=nil||base.Host==""{return nil,fmt.Errorf("invalid source")}
 want,e:=backlinkURL(target);if e!=nil{return nil,e}
 z:=html.NewTokenizer(io.LimitReader(r,(2<<20)+1))
 out:=[]LinkEvidence{};var active *LinkEvidence;var anchor strings.Builder
 for{tt:=z.Next();if tt==html.ErrorToken{if z.Err()!=io.EOF{return nil,z.Err()};break};t:=z.Token()
 if tt==html.StartTagToken&&t.Data=="a"{active=nil;anchor.Reset();var href,rel string;for _,a:=range t.Attr{switch a.Key{case "href":href=a.Val;case "rel":rel=a.Val}}
 if href==""{continue};u,err:=url.Parse(href);if err!=nil{continue};resolved,err:=backlinkURL(base.ResolveReference(u).String());if err==nil&&resolved==want{active=&LinkEvidence{URL:resolved,Rel:strings.Fields(strings.ToLower(rel))}}}
 if tt==html.TextToken&&active!=nil&&anchor.Len()<4096{anchor.WriteString(t.Data)}
 if tt==html.EndTagToken&&t.Data=="a"&&active!=nil{active.Attributes=classifyLinkAttributes(active.Rel);active.Anchor=strings.Join(strings.Fields(anchor.String())," ");out=append(out,*active);active=nil;if len(out)>=100{break}}
 }
 return out,nil
}
