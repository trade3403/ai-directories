package main
import("context";"net/http";"io";"strings")
func scanPolicyPage(ctx context.Context,c *http.Client,u string)(PolicyEvidence,error){
 req,e:=http.NewRequestWithContext(ctx,"GET",u,nil);if e!=nil{return PolicyEvidence{},e};req.Header.Set("User-Agent","BacklinkManager/0.1")
 r,e:=c.Do(req);if e!=nil{return PolicyEvidence{},e};defer r.Body.Close()
 if r.StatusCode<200||r.StatusCode>=300||!strings.Contains(r.Header.Get("Content-Type"),"text/html"){return PolicyEvidence{State:"unknown"},nil}
 p:=classifyPolicy(visibleText(io.LimitReader(r.Body,2<<20)));for i:=range p.Evidence{p.Evidence[i]=r.Request.URL.String()+" | "+p.Evidence[i]};return p,nil
}
func mergePolicy(a,b PolicyEvidence)PolicyEvidence{
 out:=PolicyEvidence{State:"unknown",Evidence:append(append([]string{},a.Evidence...),b.Evidence...)}
 free,waiver,blocked,conflict:=false,false,false,false
 for _,p:=range []PolicyEvidence{a,b}{switch p.State{case "free_candidate_review":free=true;waiver=true;case "free_signal_review":free=true;case "waiver_only_review":waiver=true;case "blocked_signal":blocked=true;case "conflict_review":conflict=true}}
 switch{case conflict||blocked&&(free||waiver):out.State="conflict_review";case blocked:out.State="blocked_signal";case free&&waiver:out.State="free_candidate_review";case free:out.State="free_signal_review";case waiver:out.State="waiver_only_review"}
 return out
}
