package main
import "testing"
func TestSubmissionFieldMapping(t *testing.T){
 p:=PromotionFields{Title:"Photo editor",Website:"https://example.com/",ShortDescription:"Edit photos",LongDescription:"Edit photos online."}
 fields:=[]BrowserField{{Tag:"input",Type:"text",Name:"product_name"},{Tag:"input",Type:"url",Name:"website_url"},{Tag:"textarea",Name:"short_description"},{Tag:"textarea",Label:"产品介绍"},{Tag:"input",Type:"password",Name:"product_name"},{Tag:"input",Type:"email",Name:"email"},{Tag:"input",Type:"text",Name:"name"},{Tag:"select",Name:"category"},{Tag:"input",Type:"text",Name:"website",Label:"产品名称"}}
 m:=mapPromotionFields(fields,p);want:=[]string{p.Title,p.Website,p.ShortDescription,p.LongDescription,"","","","",""}
 for i,v:=range want{if m[i].Value!=v{t.Fatalf("field %d: %+v",i,m[i])}}
 m=mapPromotionFields([]BrowserField{{Tag:"input",Name:"product_name"},{Tag:"input",Name:"tool_name"}},p);if m[0].Value!=""||m[1].Value!=""{t.Fatal("ambiguous duplicate mapped")}
}
