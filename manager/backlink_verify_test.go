package main
import("strings";"testing")
func TestBacklinkEvidence(t *testing.T){
 r,e:=inspectBacklink(strings.NewReader(`<a href="https://example.com/#x" rel="NoFollow sponsored UGC">Example <b>tool</b></a><a href="https://example.com.evil.org/">fake</a><a href="https://example.com/other">other</a><a href="https://example.com/">Plain</a>`),"https://directory.org/","https://example.com/")
 if e!=nil||len(r)!=2||r[0].Anchor!="Example tool"||strings.Join(r[0].Rel," ")!="nofollow sponsored ugc"||len(r[1].Rel)!=0{t.Fatalf("%+v %v",r,e)}
}
