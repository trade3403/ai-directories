package main
import("context";"database/sql";"fmt";"time")
func initAgentBudget(ctx context.Context,db *sql.DB)error{
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS agent_budget(id TEXT PRIMARY KEY,site_id INTEGER NOT NULL REFERENCES sites(id),day TEXT NOT NULL,reserved INTEGER NOT NULL,actual INTEGER, CHECK(reserved>0),CHECK(actual IS NULL OR actual>=0))");return e
}
// Limits are supplied by trusted configuration. Zero disables new AI reservations.
func reserveAgentTokens(ctx context.Context,db *sql.DB,id string,site,amount,globalLimit,siteLimit int64,now time.Time)error{
 if id==""||len(id)>128||amount<=0||globalLimit<=0||siteLimit<=0||globalLimit>1000000000||siteLimit>1000000000||amount>globalLimit||amount>siteLimit{return fmt.Errorf("invalid or disabled budget")}
 if e:=initAgentBudget(ctx,db);e!=nil{return e}
 day:=now.UTC().Format("2006-01-02")
 // A single SQLite write statement checks both limits and inserts atomically.
 r,e:=db.ExecContext(ctx,"INSERT INTO agent_budget(id,site_id,day,reserved) SELECT ?,?,?,? WHERE COALESCE((SELECT SUM(COALESCE(actual,reserved)) FROM agent_budget WHERE day=?),0)<=? AND COALESCE((SELECT SUM(COALESCE(actual,reserved)) FROM agent_budget WHERE day=? AND site_id=?),0)<=?",id,site,day,amount,day,globalLimit-amount,day,site,siteLimit-amount)
 if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("token budget exhausted")};return nil
}
// Actual usage may exceed the reservation; record it rather than hiding overage.
func settleAgentTokens(ctx context.Context,db *sql.DB,id string,actual int64)error{
 if actual<0||actual>1000000000{return fmt.Errorf("invalid actual usage")}
 r,e:=db.ExecContext(ctx,"UPDATE agent_budget SET actual=? WHERE id=? AND actual IS NULL",actual,id);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("unknown or settled reservation")};return nil
}
