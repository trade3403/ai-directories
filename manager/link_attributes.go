package main
import "strings"
type LinkAttributes struct{Nofollow,UGC,Sponsored,Ordinary bool}
func classifyLinkAttributes(rel []string)LinkAttributes{
 var a LinkAttributes
 for _,raw:=range rel{for _,token:=range strings.Fields(strings.ToLower(raw)){switch token{case "nofollow":a.Nofollow=true;case "ugc":a.UGC=true;case "sponsored":a.Sponsored=true}}}
 a.Ordinary=!a.Nofollow&&!a.UGC&&!a.Sponsored
 return a
}
