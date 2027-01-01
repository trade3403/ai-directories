package main
import("strings";"testing")
func TestSiteContent(t *testing.T){
 p,e:=extractSiteProfile(strings.NewReader(`<title>Photo editor</title><script>fake</script><h1>Edit <b>your photos</b></h1><p>Short</p><p>Remove unwanted backgrounds and edit product photographs online with our tools.</p>`),"https://example.com/")
 if e!=nil||p.H1!="Edit your photos"||p.Category!="image_tools"||!strings.HasPrefix(p.Summary,"Remove unwanted"){t.Fatalf("%+v %v",p,e)}
 if siteCategory(SiteProfile{Title:"AI tool and web hosting"})!="ambiguous"{t.Fatal("conflicting categories must remain ambiguous")}
}
