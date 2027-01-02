package main
import("strings";"unicode")
type FieldMapping struct{Index int;Name,Role,Value,Reason string}
func fieldKey(s string)string{return strings.Map(func(r rune)rune{if unicode.IsLetter(r)||unicode.IsDigit(r){return unicode.ToLower(r)};return -1},s)}
func promotionFieldRole(f BrowserField)string{
 tag,typ:=strings.ToLower(f.Tag),strings.ToLower(f.Type)
 if tag!="input"&&tag!="textarea"{return ""}
 if tag=="input"&&typ!=""&&typ!="text"&&typ!="url"{return ""}
 role:=func(s string)string{switch fieldKey(s){
 case "productname","toolname","appname","websitename","sitetitle","producttitle","tooltitle","产品名称","工具名称","网站名称":return "title"
 case "website","websiteurl","producturl","toolurl","appurl","siteurl","网址","网站地址":return "website"
 case "shortdescription","tagline","shortdesc","简短描述","一句话介绍":return "short_description"
 case "longdescription","productdescription","tooldescription","description","详细描述","产品介绍":return "long_description"
 };return ""}
 n,l:=role(f.Name),role(f.Label)
 if n!=""&&l!=""&&n!=l{return ""}
 if n!=""{return n};return l
}
func mapPromotionFields(fields []BrowserField,p PromotionFields)[]FieldMapping{
 out:=make([]FieldMapping,0,len(fields));counts:=map[string]int{}
 for _,f:=range fields{if r:=promotionFieldRole(f);r!=""{counts[r]++}}
 for i,f:=range fields{m:=FieldMapping{Index:i,Name:f.Name,Role:promotionFieldRole(f),Reason:"manual_review"}
 if m.Role!=""&&counts[m.Role]==1{switch m.Role{case "title":m.Value=p.Title;case "website":m.Value=p.Website;case "short_description":m.Value=p.ShortDescription;case "long_description":m.Value=p.LongDescription};if strings.TrimSpace(m.Value)!=""{m.Reason="exact_field_rule"}}
 out=append(out,m)}
 return out
}
