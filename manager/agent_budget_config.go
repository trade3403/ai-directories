package main
import("context";"database/sql";"fmt";"time")
func initBudgetConfig(ctx context.Context,db *sql.DB)error{
 if e:=initAgentBudget(ctx,db);e!=nil{return e}
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS agent_budget_limits(scope INTEGER PRIMARY KEY,token_limit INTEGER NOT NULL CHECK(token_limit BETWEEN 0 AND 1000000000))");return e
}
func setBudgetLimit(ctx context.Context,db *sql.DB,site,limit int64)error{
 if site<0||limit<0||limit>1000000000{return fmt.Errorf("invalid limit")}
 if e:=initBudgetConfig(ctx,db);e!=nil{return e}
 r,e:=db.ExecContext(ctx,"INSERT INTO agent_budget_limits(scope,token_limit) SELECT ?,? WHERE ?=0 OR EXISTS(SELECT 1 FROM sites WHERE id=?) ON CONFLICT(scope) DO UPDATE SET token_limit=excluded.token_limit",site,limit,site,site);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("unknown site")};return nil
}
func reserveConfiguredTokens(ctx context.Context,db *sql.DB,id string,site,amount int64,now time.Time)error{
 if id==""||len(id)>128||site<=0||amount<=0||amount>1000000000{return fmt.Errorf("invalid reservation")}
 if e:=initBudgetConfig(ctx,db);e!=nil{return e}
 day:=now.UTC().Format("2006-01-02")
 r,e:=db.ExecContext(ctx,"INSERT INTO agent_budget(id,site_id,day,reserved) SELECT ?,?,?,? WHERE COALESCE((SELECT token_limit FROM agent_budget_limits WHERE scope=0),0)-COALESCE((SELECT SUM(COALESCE(actual,reserved)) FROM agent_budget WHERE day=?),0)>=? AND COALESCE((SELECT token_limit FROM agent_budget_limits WHERE scope=?),0)-COALESCE((SELECT SUM(COALESCE(actual,reserved)) FROM agent_budget WHERE day=? AND site_id=?),0)>=?",id,site,day,amount,day,amount,site,day,site,amount);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("configured budget exhausted or disabled")};return nil
}
