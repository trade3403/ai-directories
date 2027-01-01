package main
import "testing"
func TestAuthSignal(t *testing.T){
 for _,c:=range []struct{p BrowserInspection;want string}{
 {BrowserInspection{Text:"Continue with Google"},"google_signal"},
 {BrowserInspection{Fields:[]BrowserField{{Type:"email"}}},"email_field_only"},
 {BrowserInspection{Fields:[]BrowserField{{Type:"password"}}},"password_signal"},
 {BrowserInspection{Text:"Sign in with Google",Fields:[]BrowserField{{Type:"password"}}},"google_and_password_signal"},
 {BrowserInspection{Forms:1},"unknown"},
 }{if got:=authSignal(c.p);got!=c.want{t.Errorf("got %s want %s",got,c.want)}}
}
