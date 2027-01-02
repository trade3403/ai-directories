package main
import("context";"database/sql")
func updatePublicationAlert(ctx context.Context,db *sql.DB,id int64)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS publication_alerts(backlink_id INTEGER PRIMARY KEY REFERENCES backlinks(id),state TEXT NOT NULL,changed_at TEXT NOT NULL,last_history_id INTEGER NOT NULL)");e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS publication_alert_events(id INTEGER PRIMARY KEY,backlink_id INTEGER NOT NULL REFERENCES backlinks(id),state TEXT NOT NULL,checked_at TEXT NOT NULL,history_id INTEGER NOT NULL UNIQUE)");e!=nil{return e}
 rows,e:=tx.QueryContext(ctx,"SELECT id,state,checked_at FROM backlink_check_history WHERE backlink_id=? ORDER BY id DESC LIMIT 3",id);if e!=nil{return e}
 type observation struct{id int64;state,at string};var obs []observation
 for rows.Next(){var v observation;if e=rows.Scan(&v.id,&v.state,&v.at);e!=nil{rows.Close();return e};obs=append(obs,v)};e=rows.Err();rows.Close();if e!=nil{return e};if len(obs)==0{return tx.Commit()}
 var old string;var last int64
 e=tx.QueryRowContext(ctx,"SELECT state,last_history_id FROM publication_alerts WHERE backlink_id=?",id).Scan(&old,&last);if e!=nil&&e!=sql.ErrNoRows{return e};if last>=obs[0].id{return tx.Commit()}
 next:=old
 if obs[0].state=="observed_static"{next="observed"}else if len(obs)>=2&&obs[0].state=="not_observed_static"&&obs[1].state=="not_observed_static"&&old=="observed"{next="suspected_missing"}
 if next==""{return tx.Commit()}
 if next!=old{
 if _,e=tx.ExecContext(ctx,"INSERT INTO publication_alert_events(backlink_id,state,checked_at,history_id) VALUES(?,?,?,?)",id,next,obs[0].at,obs[0].id);e!=nil{return e}
 }
 _,e=tx.ExecContext(ctx,"INSERT INTO publication_alerts VALUES(?,?,?,?) ON CONFLICT(backlink_id) DO UPDATE SET state=excluded.state,changed_at=CASE WHEN state!=excluded.state THEN excluded.changed_at ELSE changed_at END,last_history_id=excluded.last_history_id",id,next,obs[0].at,obs[0].id);if e!=nil{return e};return tx.Commit()
}
