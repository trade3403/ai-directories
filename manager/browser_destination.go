package main

import (
 "context"
 "fmt"
 "net"
 "net/netip"
 "strings"
)

type lookupIPs func(context.Context,string,string)([]netip.Addr,error)

// validateHTTPSDestination returns validated addresses for future pinned dialing.
// It does not open a tunnel or authorize browser navigation.
func validateHTTPSDestination(ctx context.Context,authority string,lookup lookupIPs)([]netip.Addr,error){
 host,port,err:=net.SplitHostPort(authority)
 if err!=nil||port!="443"||host==""||strings.ContainsAny(host," /@?#%"){return nil,fmt.Errorf("invalid HTTPS authority")}
 var ips []netip.Addr
 if ip,e:=netip.ParseAddr(host);e==nil{ips=[]netip.Addr{ip}}else{
 ips,err=lookup(ctx,"ip",host);if err!=nil{return nil,err}
 }
 if len(ips)==0{return nil,fmt.Errorf("empty DNS response")}
 for _,ip:=range ips{if !publicIP(ip){return nil,fmt.Errorf("non-public destination")}}
 return append([]netip.Addr(nil),ips...),nil
}
