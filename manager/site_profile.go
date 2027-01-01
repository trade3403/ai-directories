package main
import("io";"strings";"net/url";"golang.org/x/net/html";"fmt")
type SiteProfile struct{Title,Description,Keywords,Name,Logo,Language,SourceURL string}
func extractSiteProfile(r io.Reader,source string)(SiteProfile,error){
 p:=SiteProfile{SourceURL:source}
 base,e:=url.Parse(source);if e!=nil||base.Host==""{return p,fmt.Errorf("invalid source")}
 z:=html.NewTokenizer(io.LimitReader(r,2<<20))
 inTitle:=false
 set:=func(dst *string,v string){v=strings.TrimSpace(v);if *dst==""&&v!=""{rs:=[]rune(v);if len(rs)>4096{v=string(rs[:4096])};*dst=v}}
 image:=func(v string){u,e:=url.Parse(strings.TrimSpace(v));if e!=nil{return};u=base.ResolveReference(u);if (u.Scheme=="https"||u.Scheme=="http")&&u.Host!=""&&u.User==nil{set(&p.Logo,u.String())}}
 for{tt:=z.Next();if tt==html.ErrorToken{if z.Err()!=io.EOF{return p,z.Err()};break};t:=z.Token()
 if tt==html.TextToken&&inTitle{set(&p.Title,t.Data)}
 if tt==html.EndTagToken&&t.Data=="title"{inTitle=false}
 if tt!=html.StartTagToken&&tt!=html.SelfClosingTagToken{continue}
 attrs:=map[string]string{};for _,a:=range t.Attr{attrs[a.Key]=a.Val}
 switch t.Data{case "title":inTitle=true
 case "html":set(&p.Language,attrs["lang"])
 case "meta":k:=strings.ToLower(attrs["name"]);if k==""{k=strings.ToLower(attrs["property"])};v:=attrs["content"];switch k{case "description","og:description":set(&p.Description,v);case "keywords":set(&p.Keywords,v);case "og:site_name","application-name":set(&p.Name,v);case "og:title":set(&p.Title,v)}
 case "link":for _,rel:=range strings.Fields(strings.ToLower(attrs["rel"])){if rel=="icon"||rel=="apple-touch-icon"{image(attrs["href"])}}
 }
 }
 if p.Name==""{p.Name=p.Title};return p,nil
}
