package main
import "strings"
func authSignal(p BrowserInspection) string {
 text:=strings.ToLower(p.Text)
 password,email:=false,false
 for _,f:=range p.Fields{switch strings.ToLower(f.Type){case "password":password=true;case "email":email=true}}
 google:=strings.Contains(text,"sign in with google")||strings.Contains(text,"continue with google")
 switch{case google&&password:return "google_and_password_signal";case google:return "google_signal";case password:return "password_signal";case email:return "email_field_only";default:return "unknown"}
}
