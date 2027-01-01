package main
import("context";"testing";"net/netip";"fmt")
func TestHTTPSDestination(t *testing.T){
 lookup:=func(_ context.Context,_,host string)([]netip.Addr,error){
 switch host{case "public.example":return []netip.Addr{netip.MustParseAddr("8.8.8.8")},nil
 case "mixed.example":return []netip.Addr{netip.MustParseAddr("8.8.8.8"),netip.MustParseAddr("10.0.0.1")},nil
 case "empty.example":return nil,nil
 default:return nil,fmt.Errorf("DNS failure")}
 }
 for _,s:=range []string{"public.example:443","8.8.8.8:443"}{if ips,e:=validateHTTPSDestination(context.Background(),s,lookup);e!=nil||len(ips)!=1{t.Fatalf("%s: %v %v",s,ips,e)}}
 for _,s:=range []string{"mixed.example:443","empty.example:443","missing.example:443","127.0.0.1:443","[::1]:443","[::ffff:10.0.0.1]:443","public.example:80","public.example","user@public.example:443","169.254.169.254:443"}{if _,e:=validateHTTPSDestination(context.Background(),s,lookup);e==nil{t.Errorf("accepted %s",s)}}
}
