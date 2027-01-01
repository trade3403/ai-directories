package main
import("io";"strings";"net/url";"golang.org/x/net/html";"fmt")
type SiteProfile struct{Title,Description,Keywords,Name,Logo,Language,SourceURL,H1,Summary,Category string}
func extractSiteProfile(r io.Reader,source string)(SiteProfile,error){
 p:=SiteProfile{SourceURL:source}
 base,e:=url.Parse(source);if e!=nil||base.Host==""{return p,fmt.Errorf("invalid source")}
 z:=html.NewTokenizer(io.LimitReader(r,2<<20))
 inTitle:=false
 inH1,inP:=false,false
 skip:=0
 var heading,paragraph strings.Builder
 set:=func(dst *string,v string){v=strings.TrimSpace(v);if *dst==""&&v!=""{rs:=[]rune(v);if len(rs)>4096{v=string(rs[:4096])};*dst=v}}
 image:=func(v string){u,e:=url.Parse(strings.TrimSpace(v));if e!=nil{return};u=base.ResolveReference(u);if (u.Scheme=="https"||u.Scheme=="http")&&u.Host!=""&&u.User==nil{set(&p.Logo,u.String())}}
 for{tt:=z.Next();if tt==html.ErrorToken{if z.Err()!=io.EOF{return p,z.Err()};break};t:=z.Token()
 if tt==html.StartTagToken&&(t.Data=="script"||t.Data=="style"||t.Data=="template"){skip++;continue}
 if tt==html.EndTagToken&&(t.Data=="script"||t.Data=="style"||t.Data=="template"){if skip>0{skip--};continue}
 if skip>0{continue}
 if tt==html.TextToken&&inTitle{set(&p.Title,t.Data)}
 if tt==html.TextToken&&inH1&&heading.Len()<4096{heading.WriteString(t.Data)}
 if tt==html.TextToken&&inP&&paragraph.Len()<4096{paragraph.WriteString(t.Data)}
 if tt==html.EndTagToken&&t.Data=="h1"{inH1=false;set(&p.H1,strings.Join(strings.Fields(heading.String())," "))}
 if tt==html.EndTagToken&&t.Data=="p"{inP=false;v:=strings.Join(strings.Fields(paragraph.String())," ");if len([]rune(v))>=40{set(&p.Summary,v)}}
 if tt==html.EndTagToken&&t.Data=="title"{inTitle=false}
 if tt!=html.StartTagToken&&tt!=html.SelfClosingTagToken{continue}
 attrs:=map[string]string{};for _,a:=range t.Attr{attrs[a.Key]=a.Val}
 switch t.Data{case "title":inTitle=true
 case "h1":if p.H1==""{heading.Reset();inH1=true}
 case "p":if p.Summary==""{paragraph.Reset();inP=true}
 case "html":set(&p.Language,attrs["lang"])
 case "meta":k:=strings.ToLower(attrs["name"]);if k==""{k=strings.ToLower(attrs["property"])};v:=attrs["content"];switch k{case "description","og:description":set(&p.Description,v);case "keywords":set(&p.Keywords,v);case "og:site_name","application-name":set(&p.Name,v);case "og:title":set(&p.Title,v)}
 case "link":for _,rel:=range strings.Fields(strings.ToLower(attrs["rel"])){if rel=="icon"||rel=="apple-touch-icon"{image(attrs["href"])}}
 }
 }
 if p.Name==""{p.Name=p.Title};if p.Summary==""{p.Summary=p.Description}
 p.Category=siteCategory(p);return p,nil
}
func siteCategory(p SiteProfile)string{
 s:=strings.ToLower(p.Title+" "+p.Description+" "+p.Keywords+" "+p.H1)
 groups:=[]struct{name string;terms []string}{{"image_tools",[]string{"image editor","background remover","photo editor","图片编辑","抠图"}},{"hosting",[]string{"web hosting","wordpress hosting","网站托管"}},{"developer_tools",[]string{"developer tools","api testing","代码工具"}},{"education",[]string{"language learning","online courses","英语学习"}},{"ai_tools",[]string{"ai tool","ai generator","人工智能"}}}
 result:="unknown"
 for _,g:=range groups{for _,term:=range g.terms{if strings.Contains(s,term){if result!="unknown"&&result!=g.name{return "ambiguous"};result=g.name;break}}}
 return result
}
