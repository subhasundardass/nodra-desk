package migrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/incurl/nodra-desk/platform/schema"
)

var ErrNotFound = errors.New("migration not found")

type Repository struct {
	db      *sql.DB
	dialect string
}

func NewRepository(db *sql.DB, dialect string) *Repository {
	return &Repository{db: db, dialect: strings.ToLower(strings.TrimSpace(dialect))}
}

func (r *Repository) check() error {
	if r == nil || r.db == nil { return errors.New("migration repository: database is required") }
	return nil
}

func (r *Repository) bind(query string) string {
	if r.dialect != "postgres" && r.dialect != "pgx" { return query }
	var b strings.Builder
	n:=1
	for _,ch:=range query { if ch=='?' { fmt.Fprintf(&b,"$%d",n);n++ } else { b.WriteRune(ch) } }
	return b.String()
}

func (r *Repository) Save(ctx context.Context, record MigrationRecord) error {
	if err:=r.validate(record);err!=nil{return err}
	plan,err:=json.Marshal(record.Plan);if err!=nil{return fmt.Errorf("encode migration plan: %w",err)}
	created:=record.CreatedAt;if created.IsZero(){created=time.Now().UTC()}
	_,err=r.db.ExecContext(ctx,r.bind(`INSERT INTO migrations
		(migration_id,scope,doctype,table_name,checksum,status,plan,created_at,started_at,approved_at,executed_at,error)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`),
		record.ID,string(record.Scope),optionalString(record.DocType),optionalString(record.Table),
		optionalString(record.Checksum),string(record.Status),string(plan),created,record.StartedAt,
		record.ApprovedAt,record.ExecutedAt,optionalString(record.Error))
	if err!=nil{return fmt.Errorf("save migration %q: %w",record.ID,err)}
	return nil
}

func (r *Repository) Get(ctx context.Context,id string)(MigrationRecord,error){
	if err:=r.check();err!=nil{return MigrationRecord{},err}
	if id==""{return MigrationRecord{},errors.New("migration ID is required")}
	record,err:=r.scanRecord(r.db.QueryRowContext(ctx,r.bind(`SELECT migration_id,scope,doctype,table_name,checksum,status,plan,
		created_at,started_at,approved_at,executed_at,error FROM migrations WHERE migration_id=?`),id))
	if errors.Is(err,sql.ErrNoRows){return MigrationRecord{},ErrNotFound}
	if err!=nil{return MigrationRecord{},fmt.Errorf("get migration %q: %w",id,err)}
	return record,nil
}

func (r *Repository) Update(ctx context.Context,record MigrationRecord)error{
	if err:=r.validate(record);err!=nil{return err}
	plan,err:=json.Marshal(record.Plan);if err!=nil{return fmt.Errorf("encode migration plan: %w",err)}
	result,err:=r.db.ExecContext(ctx,r.bind(`UPDATE migrations SET scope=?,doctype=?,table_name=?,checksum=?,status=?,plan=?,
		started_at=?,approved_at=?,executed_at=?,error=? WHERE migration_id=?`),
		string(record.Scope),optionalString(record.DocType),optionalString(record.Table),optionalString(record.Checksum),
		string(record.Status),string(plan),record.StartedAt,record.ApprovedAt,record.ExecutedAt,optionalString(record.Error),record.ID)
	if err!=nil{return fmt.Errorf("update migration %q: %w",record.ID,err)}
	n,err:=result.RowsAffected();if err!=nil{return err};if n==0{return ErrNotFound}
	return nil
}

func (r *Repository) ListByDocType(ctx context.Context,docType string)([]MigrationRecord,error){
	if err:=r.check();err!=nil{return nil,err}
	if docType==""{return nil,errors.New("migration DocType is required")}
	return r.list(ctx,"scope=? AND doctype=?",string(MigrationScopeDocType),docType)
}

func (r *Repository) ListByScope(ctx context.Context,scope MigrationScope)([]MigrationRecord,error){
	if err:=r.check();err!=nil{return nil,err}
	if scope!=MigrationScopeFramework&&scope!=MigrationScopeDocType{return nil,fmt.Errorf("invalid migration scope %q",scope)}
	return r.list(ctx,"scope=?",string(scope))
}

func (r *Repository) list(ctx context.Context,where string,args ...any)([]MigrationRecord,error){
	rows,err:=r.db.QueryContext(ctx,r.bind(`SELECT migration_id,scope,doctype,table_name,checksum,status,plan,
		created_at,started_at,approved_at,executed_at,error FROM migrations WHERE `+where+" ORDER BY created_at DESC"),args...)
	if err!=nil{return nil,fmt.Errorf("list migrations: %w",err)}
	defer rows.Close()
	result:=make([]MigrationRecord,0)
	for rows.Next(){record,err:=r.scanRecord(rows);if err!=nil{return nil,fmt.Errorf("scan migration record: %w",err)};result=append(result,record)}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate migrations: %w",err)}
	return result,nil
}

type migrationScanner interface{ Scan(...any)error }

func (r *Repository) scanRecord(scanner migrationScanner)(MigrationRecord,error){
	var record MigrationRecord
	var docType,tableName,checksum,detail sql.NullString
	var started,approved,executed sql.NullTime
	var raw []byte
	err:=scanner.Scan(&record.ID,&record.Scope,&docType,&tableName,&checksum,&record.Status,&raw,
		&record.CreatedAt,&started,&approved,&executed,&detail)
	if err!=nil{return MigrationRecord{},err}
	if docType.Valid{record.DocType=docType.String}
	if tableName.Valid{record.Table=tableName.String}
	if checksum.Valid{record.Checksum=checksum.String}
	if detail.Valid{record.Error=detail.String}
	if started.Valid{value:=started.Time;record.StartedAt=&value}
	if approved.Valid{value:=approved.Time;record.ApprovedAt=&value}
	if executed.Valid{value:=executed.Time;record.ExecutedAt=&value}
	if err:=json.Unmarshal(raw,&record.Plan);err!=nil{return MigrationRecord{},fmt.Errorf("decode migration plan: %w",err)}
	return record,nil
}

func (r *Repository) validate(record MigrationRecord)error{
	if err:=r.check();err!=nil{return err}
	if record.ID==""{return errors.New("migration ID is required")}
	if record.Scope!=MigrationScopeFramework&&record.Scope!=MigrationScopeDocType{return fmt.Errorf("invalid migration scope %q",record.Scope)}
	if record.Scope==MigrationScopeDocType {
		if record.DocType==""{return errors.New("migration DocType is required")}
		if record.Table==""{return errors.New("migration table is required")}
	}
	if record.Scope==MigrationScopeFramework&&record.Checksum==""{return errors.New("framework migration checksum is required")}
	return nil
}

func optionalString(value string)any{if value==""{return nil};return value}
func encodePlan(plan schema.MigrationPlan)(map[string]any,error){
	data,err:=json.Marshal(plan);if err!=nil{return nil,err}
	var result map[string]any
	if err:=json.Unmarshal(data,&result);err!=nil{return nil,err}
	return result,nil
}
func decodePlan(value map[string]any)(schema.MigrationPlan,error){
	data,err:=json.Marshal(value);if err!=nil{return schema.MigrationPlan{},err}
	var plan schema.MigrationPlan
	if err:=json.Unmarshal(data,&plan);err!=nil{return schema.MigrationPlan{},err}
	return plan,nil
}
