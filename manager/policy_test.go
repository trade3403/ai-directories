package main
import "testing"
func TestPolicy(t *testing.T){
 cases:=[]struct{text,want string}{
 {"Free image generator","unknown"},
 {"Free listing. Badge is optional.","free_candidate_review"},
 {"Free submission. You must display our badge.","conflict_review"},
 {"Payment is required for all listings","blocked_signal"},
 {"No reciprocal link required","waiver_only_review"},
 {"Free plan","free_signal_review"},
 {"","unknown"},
 }
 for _,c:=range cases{if got:=classifyPolicy(c.text);got.State!=c.want{t.Errorf("%q: got %s want %s",c.text,got.State,c.want)}}
}
