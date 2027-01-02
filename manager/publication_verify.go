package main
import("context";"database/sql";"net/http";"fmt")
func verifyPublicationCandidate(ctx context.Context,db *sql.DB,id int64)(BacklinkCheck,error){
 c:=scanClient();defer c.CloseIdleConnections();return verifyPublicationWithClient(ctx,db,id,c)
}
func verifyPublicationWithClient(ctx context.Context,db *sql.DB,id int64,c *http.Client)(BacklinkCheck,error){
 var exists int
 if e:=db.QueryRowContext(ctx,"SELECT COUNT(*) FROM publication_candidates WHERE backlink_id=?",id).Scan(&exists);e!=nil{return BacklinkCheck{},e}
 if exists!=1{return BacklinkCheck{},fmt.Errorf("publication candidate not registered")}
 v,e:=checkBacklinkWithClient(ctx,db,id,c);if e!=nil{return v,e};return v,updatePublicationAlert(ctx,db,id)
}
