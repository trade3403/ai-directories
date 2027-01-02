package main
import("io";"net/url";"strings";"golang.org/x/net/html";"fmt")
type LinkEvidence struct{URL,Anchor string;Rel []string;Attributes LinkAttributes}
func inspectBacklink(r io.Reader,source,target string)([]LinkEvidence,error){
 base,e:=url.Parse(source);if e!=nil||base.Host==""{return nil,fmt.Errorf("invalid source")}
 want,e:=backlinkURL(target);if e!=nil{return nil,e}
 raw,e:=io.ReadAll(io.LimitReader(r,(2<<20)+1));if e!=nil{return nil,e};if len(raw)>2<<20{return nil,fmt.Errorf("HTML too large")}
 doc,e:=html.Parse(strings.NewReader(string(raw)));if e!=nil{return nil,e}
 attr:=func(n *html.Node,key string)string{for _,a:=range n.Attr{if a.Namespace==""&&a.Key==key{return a.Val}};return ""}
 ignored:=func(n *html.Node)bool{return n.Type==html.ElementNode&&(n.Data=="script"||n.Data=="style"||n.Data=="template"||n.Data=="noscript")}
 var walk func(*html.Node,func(*html.Node)bool)bool
 walk=func(n *html.Node,visit func(*html.Node)bool)bool{if ignored(n){return true};if !visit(n){return false};for c:=n.FirstChild;c!=nil;c=c.NextSibling{if !walk(c,visit){return false}};return true}
 walk(doc,func(n *html.Node)bool{if n.Type==html.ElementNode&&n.Data=="base"&&attr(n,"href")!=""{if u,err:=url.Parse(attr(n,"href"));err==nil{v:=base.ResolveReference(u);if v.Scheme=="http"||v.Scheme=="https"{base=v}};return false};return true})
 out:=[]LinkEvidence{}
 walk(doc,func(n *html.Node)bool{
 if n.Type!=html.ElementNode||n.Data!="a"{return true}
 href:=strings.TrimSpace(attr(n,"href"));if href==""{return true};u,err:=url.Parse(href);if err!=nil{return true}
 resolved,err:=backlinkURL(base.ResolveReference(u).String());if err!=nil||resolved!=want{return true}
 var b strings.Builder
 walk(n,func(c *html.Node)bool{v:="";if c.Type==html.TextNode{v=c.Data};if c.Type==html.ElementNode&&c.Data=="img"{v=attr(c,"alt")};if v!=""{b.WriteString(v);b.WriteByte(' ')};return b.Len()<4096})
 anchor:=[]rune(strings.Join(strings.Fields(b.String())," "));if len(anchor)>1024{anchor=anchor[:1024]}
 rel:=strings.Fields(strings.ToLower(attr(n,"rel")))
 out=append(out,LinkEvidence{URL:resolved,Anchor:string(anchor),Rel:rel,Attributes:classifyLinkAttributes(rel)})
 return len(out)<100
 })
 return out,nil
}
