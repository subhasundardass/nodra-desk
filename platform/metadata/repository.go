package metadata

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const revisionStatePublished = "published"

var ErrNotFound = errors.New("DocType not found")

type Repository struct {
	db      *sql.DB
	dialect string
}

func NewRepository(db *sql.DB, dialect string) *Repository {
	return &Repository{db: db, dialect: strings.ToLower(strings.TrimSpace(dialect))}
}

func (r *Repository) check() error {
	if r == nil || r.db == nil { return errors.New("metadata database is not configured") }
	return nil
}

func (r *Repository) bind(query string) string {
	if r.dialect != "postgres" && r.dialect != "pgx" { return query }
	var b strings.Builder
	n:=1
	for _,ch:=range query { if ch=='?' { fmt.Fprintf(&b,"$%d",n);n++ } else { b.WriteRune(ch) } }
	return b.String()
}

type metadataTx interface {
	ExecContext(context.Context,string,...any)(sql.Result,error)
	QueryRowContext(context.Context,string,...any)*sql.Row
}

func (r *Repository) insertID(ctx context.Context, tx metadataTx, query string, args ...any) (int64,error) {
	query=r.bind(query)
	if r.dialect=="postgres" || r.dialect=="pgx" {
		var id int64
		err:=tx.QueryRowContext(ctx,query+" RETURNING id",args...).Scan(&id)
		return id,err
	}
	result,err:=tx.ExecContext(ctx,query,args...)
	if err!=nil{return 0,err}
	return result.LastInsertId()
}

// EnsurePublished creates the initial published revision if the DocType does
// not already exist. Existing published definitions are never overwritten.
func (r *Repository) EnsurePublished(ctx context.Context, def Definition) (VersionedDefinition,error) {
	if err:=r.check();err!=nil{return VersionedDefinition{},err}
	def=Normalize(def)
	if err:=def.Validate();err!=nil{return VersionedDefinition{},err}
	checksum,err:=Checksum(def);if err!=nil{return VersionedDefinition{},fmt.Errorf("calculate DocType checksum: %w",err)}
	tx,err:=r.db.BeginTx(ctx,nil);if err!=nil{return VersionedDefinition{},fmt.Errorf("begin metadata transaction: %w",err)}
	defer tx.Rollback()
	var id,version int
	err=tx.QueryRowContext(ctx,r.bind("SELECT id,published_version FROM doc_types WHERE name=?"),def.Name).Scan(&id,&version)
	if err==nil {
		result,loadErr:=r.getPublishedByID(ctx,tx,id,version)
		if loadErr!=nil{return VersionedDefinition{},loadErr}
		if err:=tx.Commit();err!=nil{return VersionedDefinition{},fmt.Errorf("commit metadata transaction: %w",err)}
		return result,nil
	}
	if !errors.Is(err,sql.ErrNoRows){return VersionedDefinition{},fmt.Errorf("find DocType: %w",err)}
	now:=time.Now().UTC()
	id64,err:=r.insertID(ctx,tx,"INSERT INTO doc_types (name,module,description,published_version,created_at,updated_at) VALUES (?,?,?,?,?,?)",
		def.Name,def.Module,def.Description,1,now,now)
	if err!=nil{return VersionedDefinition{},fmt.Errorf("create DocType: %w",err)}
	raw,err:=ToJSONMap(def);if err!=nil{return VersionedDefinition{},fmt.Errorf("encode DocType definition: %w",err)}
	definition,err:=json.Marshal(raw);if err!=nil{return VersionedDefinition{},err}
	_,err=tx.ExecContext(ctx,r.bind("INSERT INTO doc_type_revisions (version,state,checksum,definition,created_at,published_at,doc_type_revisions) VALUES (?,?,?,?,?,?,?)"),
		1,revisionStatePublished,checksum,string(definition),now,now,id64)
	if err!=nil{return VersionedDefinition{},fmt.Errorf("create initial DocType revision: %w",err)}
	if err:=tx.Commit();err!=nil{return VersionedDefinition{},fmt.Errorf("commit metadata transaction: %w",err)}
	return VersionedDefinition{Definition:def,Version:1,Checksum:checksum},nil
}

// Publish stores a new immutable published revision. Publishing an unchanged
// definition is idempotent.
func (r *Repository) Publish(ctx context.Context, def Definition) (VersionedDefinition,error) {
	if err:=r.check();err!=nil{return VersionedDefinition{},err}
	def=Normalize(def)
	if err:=def.Validate();err!=nil{return VersionedDefinition{},err}
	checksum,err:=Checksum(def);if err!=nil{return VersionedDefinition{},fmt.Errorf("calculate DocType checksum: %w",err)}
	tx,err:=r.db.BeginTx(ctx,nil);if err!=nil{return VersionedDefinition{},fmt.Errorf("begin metadata transaction: %w",err)}
	defer tx.Rollback()
	var id,currentVersion int
	err=tx.QueryRowContext(ctx,r.bind("SELECT id,published_version FROM doc_types WHERE name=?"),def.Name).Scan(&id,&currentVersion)
	if errors.Is(err,sql.ErrNoRows) {
		now:=time.Now().UTC()
		id64,insertErr:=r.insertID(ctx,tx,"INSERT INTO doc_types (name,module,description,published_version,created_at,updated_at) VALUES (?,?,?,?,?,?)",
			def.Name,def.Module,def.Description,1,now,now)
		if insertErr!=nil{return VersionedDefinition{},fmt.Errorf("create DocType: %w",insertErr)}
		if err:=r.insertRevision(ctx,tx,int(id64),1,def,checksum,now);err!=nil{return VersionedDefinition{},err}
		if err:=tx.Commit();err!=nil{return VersionedDefinition{},fmt.Errorf("commit metadata transaction: %w",err)}
		return VersionedDefinition{Definition:def,Version:1,Checksum:checksum},nil
	}
	if err!=nil{return VersionedDefinition{},fmt.Errorf("find DocType: %w",err)}
	current,err:=r.getPublishedByID(ctx,tx,id,currentVersion)
	if err!=nil{return VersionedDefinition{},fmt.Errorf("load current published revision: %w",err)}
	if current.Checksum==checksum {
		if err:=tx.Commit();err!=nil{return VersionedDefinition{},fmt.Errorf("commit metadata transaction: %w",err)}
		return current,nil
	}
	next:=currentVersion+1
	now:=time.Now().UTC()
	if _,err:=tx.ExecContext(ctx,r.bind("UPDATE doc_types SET module=?,description=?,published_version=?,updated_at=? WHERE id=?"),
		def.Module,def.Description,next,now,id);err!=nil{return VersionedDefinition{},fmt.Errorf("update DocType publication: %w",err)}
	if err:=r.insertRevision(ctx,tx,id,next,def,checksum,now);err!=nil{return VersionedDefinition{},err}
	if err:=tx.Commit();err!=nil{return VersionedDefinition{},fmt.Errorf("commit metadata transaction: %w",err)}
	return VersionedDefinition{Definition:def,Version:next,Checksum:checksum},nil
}

func (r *Repository) insertRevision(ctx context.Context, tx *sql.Tx, doctypeID, version int, def Definition, checksum string, now time.Time) error {
	raw,err:=ToJSONMap(def);if err!=nil{return fmt.Errorf("encode DocType definition: %w",err)}
	data,err:=json.Marshal(raw);if err!=nil{return fmt.Errorf("encode DocType revision: %w",err)}
	_,err=tx.ExecContext(ctx,r.bind("INSERT INTO doc_type_revisions (version,state,checksum,definition,created_at,published_at,doc_type_revisions) VALUES (?,?,?,?,?,?,?)"),
		version,revisionStatePublished,checksum,string(data),now,now,doctypeID)
	if err!=nil{return fmt.Errorf("create published revision %d: %w",version,err)}
	return nil
}

func (r *Repository) getPublishedByID(ctx context.Context, q interface{ QueryRowContext(context.Context,string,...any)*sql.Row }, doctypeID, version int) (VersionedDefinition,error) {
	var result VersionedDefinition
	var raw []byte
	err:=q.QueryRowContext(ctx,r.bind(`SELECT version,checksum,definition FROM doc_type_revisions
		WHERE doc_type_revisions=? AND version=? AND state=?`),doctypeID,version,revisionStatePublished).
		Scan(&result.Version,&result.Checksum,&raw)
	if errors.Is(err,sql.ErrNoRows){return VersionedDefinition{},ErrNotFound}
	if err!=nil{return VersionedDefinition{},fmt.Errorf("load published revision: %w",err)}
	var definition map[string]any
	if err:=json.Unmarshal(raw,&definition);err!=nil{return VersionedDefinition{},fmt.Errorf("decode DocType revision JSON: %w",err)}
	result.Definition,err=FromJSONMap(definition)
	if err!=nil{return VersionedDefinition{},fmt.Errorf("decode DocType revision: %w",err)}
	return result,nil
}

// ListPublished returns the current published revision of every DocType.
func (r *Repository) ListPublished(ctx context.Context) ([]VersionedDefinition,error) {
	if err:=r.check();err!=nil{return nil,err}
	rows,err:=r.db.QueryContext(ctx,r.bind(`SELECT d.id,d.published_version,r.version,r.checksum,r.definition
		FROM doc_types d INNER JOIN doc_type_revisions r
		ON r.doc_type_revisions=d.id AND r.version=d.published_version AND r.state=?
		ORDER BY d.name`),revisionStatePublished)
	if err!=nil{return nil,fmt.Errorf("list published DocTypes: %w",err)}
	defer rows.Close()
	result:=make([]VersionedDefinition,0)
	for rows.Next(){
		var id,version int
		var item VersionedDefinition
		var raw []byte
		if err:=rows.Scan(&id,&version,&item.Version,&item.Checksum,&raw);err!=nil{return nil,fmt.Errorf("scan published DocType: %w",err)}
		var definition map[string]any
		if err:=json.Unmarshal(raw,&definition);err!=nil{return nil,fmt.Errorf("decode published DocType JSON: %w",err)}
		item.Definition,err=FromJSONMap(definition);if err!=nil{return nil,fmt.Errorf("decode published DocType: %w",err)}
		result=append(result,item)
	}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate published DocTypes: %w",err)}
	return result,nil
}

// GetPublished returns the current published revision of a DocType.
func (r *Repository) GetPublished(ctx context.Context,name string)(VersionedDefinition,error){
	if err:=r.check();err!=nil{return VersionedDefinition{},err}
	var id,version int
	err:=r.db.QueryRowContext(ctx,r.bind("SELECT id,published_version FROM doc_types WHERE name=?"),name).Scan(&id,&version)
	if errors.Is(err,sql.ErrNoRows){return VersionedDefinition{},ErrNotFound}
	if err!=nil{return VersionedDefinition{},fmt.Errorf("find DocType: %w",err)}
	return r.getPublishedByID(ctx,r.db,id,version)
}
