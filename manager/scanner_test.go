package main
import("testing";"strings";"net/netip";"context")
func TestVisibleText(t *testing.T){s:=visibleText(strings.NewReader("<script>Free listing</script><p>Badge is optional</p>"));if strings.Contains(s,"Free listing")||!strings.Contains(s,"Badge is optional"){t.Fatal(s)}}
func TestPublicIP(t *testing.T){for _,s:=range []string{"127.0.0.1","10.0.0.1","169.254.169.254","::1","::ffff:192.168.1.1","100.64.0.1"}{if publicIP(netip.MustParseAddr(s)){t.Fatal(s)}};if !publicIP(netip.MustParseAddr("8.8.8.8")){t.Fatal("public IP rejected")}}
func TestScanRejectLocal(t *testing.T){if _,e:=scanURL(context.Background(),scanClient(),"http://127.0.0.1/");e==nil{t.Fatal("local address accepted")}}
