package main
import("strings";"testing")
func TestSiteProfile(t *testing.T){
 p,e:=extractSiteProfile(strings.NewReader(`<html lang="zh-CN"><head><title>产品 &amp; 工具</title><meta name="description" content="图片工具"><meta name="keywords" content="photo,AI"><meta property="og:site_name" content="Example"><link rel="icon" href="/logo.png"></head></html>`),"https://example.com/")
 if e!=nil||p.Title!="产品 & 工具"||p.Description!="图片工具"||p.Keywords!="photo,AI"||p.Name!="Example"||p.Logo!="https://example.com/logo.png"||p.Language!="zh-CN"{t.Fatalf("%+v %v",p,e)}
 p,e=extractSiteProfile(strings.NewReader(`<title>Fallback</title><link rel="icon" href="javascript:alert(1)">`),"https://example.com/")
 if e!=nil||p.Name!="Fallback"||p.Logo!=""{t.Fatalf("%+v %v",p,e)}
}
