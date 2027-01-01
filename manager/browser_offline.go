package main
import("context";"strings";"golang.org/x/net/html";"io")
func inertHTML(raw string)string{
 z:=html.NewTokenizer(strings.NewReader(raw))
 var b strings.Builder
 b.WriteString("<!doctype html><meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'none'; form-action 'none'; base-uri 'none'\"><body>")
 allowed:=map[string]bool{"p":true,"div":true,"span":true,"h1":true,"h2":true,"h3":true,"form":true,"label":true,"input":true,"textarea":true,"select":true,"option":true,"button":true,"ul":true,"li":true,"br":true}
 attrs:=map[string]bool{"name":true,"type":true,"id":true,"for":true,"placeholder":true,"aria-label":true}
 skip:=0
 for {tt:=z.Next();if tt==html.ErrorToken{break};t:=z.Token()
 if tt==html.StartTagToken&&(t.Data=="script"||t.Data=="style"||t.Data=="template"){skip++;continue}
 if tt==html.EndTagToken&&(t.Data=="script"||t.Data=="style"||t.Data=="template"){if skip>0{skip--};continue}
 if skip>0{continue}
 switch tt{case html.TextToken:b.WriteString(html.EscapeString(t.Data))
 case html.StartTagToken,html.SelfClosingTagToken:if allowed[t.Data]{b.WriteString("<"+t.Data);for _,a:=range t.Attr{if a.Namespace==""&&attrs[a.Key]{b.WriteString(" "+a.Key+"=\""+html.EscapeString(a.Val)+"\"")}};b.WriteString(">")}
 case html.EndTagToken:if allowed[t.Data]{b.WriteString("</"+t.Data+">")}}
 }
 return b.String()+"</body>"
}
func(p *BrowserPool) InspectInertHTML(ctx context.Context,r io.Reader)(BrowserInspection,error){
 b,e:=io.ReadAll(io.LimitReader(r,2<<20));if e!=nil{return BrowserInspection{},e}
 return p.InspectFixture(ctx,inertHTML(string(b)))
}
