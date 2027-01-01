package main
import("context";"database/sql";"fmt")
type BacklinkBatchFunc func(context.Context,*sql.DB,int64)(BacklinkCheck,error)
func recheckBacklinks(ctx context.Context,db *sql.DB,siteID int64,limit int,check BacklinkBatchFunc)(map[string]int,error){
 if limit<1||limit>1000{return nil,fmt.Errorf("invalid limit")}
 rows,e:=db.QueryContext(ctx,"SELECT id FROM backlinks WHERE site_id=? ORDER BY id LIMIT ?",siteID,limit);if e!=nil{return nil,e}
 var ids []int64;for rows.Next(){var id int64;if e=rows.Scan(&id);e!=nil{rows.Close();return nil,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return nil,e}
 out:=map[string]int{};for _,id:=range ids{if e=ctx.Err();e!=nil{return out,e};v,e:=check(ctx,db,id);if e!=nil{return out,e};out[v.State]++};return out,nil
}
