package main
import("strings";"testing")
func TestBacklinkAnchorResolution(t *testing.T){
 page:=`<base href="https://example.com/catalog/"><a href="../product#top"><span>Photo</span> editor <img alt="tool"></a><template><a href="../product">fake</a></template><a href="../other">wrong</a>`
 links,e:=inspectBacklink(strings.NewReader(page),"https://example.org/listing","https://example.com/product")
 if e!=nil||len(links)!=1||links[0].Anchor!="Photo editor tool"||links[0].URL!="https://example.com/product"{t.Fatalf("%+v %v",links,e)}
}
