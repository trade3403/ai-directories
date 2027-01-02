package main
import("context";"database/sql";"crypto/sha256";"encoding/hex";"bytes";"image/png";"fmt")
func saveSubmissionScreenshot(ctx context.Context,db *sql.DB,id int64,data []byte)error{
 if len(data)==0||len(data)>4<<20{return fmt.Errorf("invalid screenshot size")}
 c,e:=png.DecodeConfig(bytes.NewReader(data));if e!=nil||c.Width<1||c.Height<1||c.Width>4096||c.Height>4096{return fmt.Errorf("invalid screenshot PNG")}
 sum:=sha256.Sum256(data)
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS submission_screenshots(plan_id INTEGER PRIMARY KEY REFERENCES submission_claims(plan_id),sha256 TEXT NOT NULL,png BLOB NOT NULL)");if e!=nil{return e}
 r,e:=db.ExecContext(ctx,"INSERT INTO submission_screenshots SELECT plan_id,?,? FROM submission_claims WHERE plan_id=? ON CONFLICT(plan_id) DO NOTHING",hex.EncodeToString(sum[:]),data,id);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("missing claim or existing screenshot")};return nil
}
