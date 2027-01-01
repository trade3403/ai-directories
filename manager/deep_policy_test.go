package main
import "testing"
func TestMergePolicy(t *testing.T){
 a:=PolicyEvidence{State:"free_signal_review",Evidence:[]string{"pricing | free listing"}}
 b:=PolicyEvidence{State:"blocked_signal",Evidence:[]string{"submit | badge mandatory"}}
 if p:=mergePolicy(a,b);p.State!="conflict_review"||len(p.Evidence)!=2{t.Fatalf("%+v",p)}
 if p:=mergePolicy(a,PolicyEvidence{State:"waiver_only_review"});p.State!="free_candidate_review"{t.Fatal(p)}
}
