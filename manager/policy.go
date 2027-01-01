package main

import (
 "regexp"
 "strings"
)

type PolicyEvidence struct { State string; Evidence []string }
var policyRules = []struct{ state string; pattern *regexp.Regexp }{
 {"blocked",regexp.MustCompile(`(?i)(reciprocal link (is )?required|must (add|display|embed) (our |a )?(badge|backlink|reciprocal link)|badge (is )?mandatory|payment (is )?required for (all |any )?(submissions|listings)|no free (submissions|listings))`)},
 {"free_signal",regexp.MustCompile(`(?i)(free (submission|listing|plan)|submit (your (tool|product) )?for free|no submission fee)`)},
 {"waiver_signal",regexp.MustCompile(`(?i)(no (reciprocal link|backlink|badge) required|badge (is )?optional|without (a |our )?badge)`)},
}
func classifyPolicy(visibleText string) PolicyEvidence {
 text:=strings.Join(strings.Fields(visibleText)," ")
 result:=PolicyEvidence{State:"unknown"}
 blocked,free,waiver:=false,false,false
 for _,r:=range policyRules{
 scanText:=text
 if r.state=="blocked" { scanText=policyRules[2].pattern.ReplaceAllString(scanText," | ") }
 for _,m:=range r.pattern.FindAllString(scanText,20){
 result.Evidence=append(result.Evidence,m)
 switch r.state{case "blocked":blocked=true;case "free_signal":free=true;case "waiver_signal":waiver=true}
 }}
 switch {case blocked && (free||waiver):result.State="conflict_review";case blocked:result.State="blocked_signal";case free && waiver:result.State="free_candidate_review";case free:result.State="free_signal_review";case waiver:result.State="waiver_only_review"}
 return result
}
