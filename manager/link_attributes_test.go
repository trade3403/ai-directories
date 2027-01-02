package main
import("strings";"testing")
func TestLinkAttributes(t *testing.T){
 for _,v:=range []struct{rel []string;want LinkAttributes}{{nil,LinkAttributes{Ordinary:true}},{[]string{"noopener noreferrer"},LinkAttributes{Ordinary:true}},{[]string{"NOFOLLOW","ugc sponsored"},LinkAttributes{Nofollow:true,UGC:true,Sponsored:true}},{[]string{"sponsored"},LinkAttributes{Sponsored:true}},{[]string{"ugc"},LinkAttributes{UGC:true}}}{if got:=classifyLinkAttributes(v.rel);got!=v.want{t.Fatalf("%+v != %+v",got,v.want)}}
 links,e:=inspectBacklink(strings.NewReader("<a href='https://example.com/' rel='nofollow UGC'>One</a><a href='https://example.com/'>Two</a>"),"https://example.org/","https://example.com/");if e!=nil||len(links)!=2{t.Fatalf("%+v %v",links,e)}
 if !links[0].Attributes.Nofollow||!links[0].Attributes.UGC||!links[1].Attributes.Ordinary{t.Fatalf("%+v",links)}
}
