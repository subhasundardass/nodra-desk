package query

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

type Executor struct {
	db       *sql.DB
	compiler *Compiler
}

func NewExecutor(db *sql.DB, compiler *Compiler) (*Executor, error) {
	if db == nil { return nil, fmt.Errorf("query database is required") }
	if compiler == nil { return nil, fmt.Errorf("query compiler is required") }
	return &Executor{db:db, compiler:compiler}, nil
}

// List executes a metadata-validated query and returns a separate total count.
// The same filters are used for both statements so pagination never changes Total.
func (e *Executor) List(ctx context.Context, def metadata.Definition, related map[string]metadata.Definition, request Request) (Result,error) {
	if e==nil || e.db==nil || e.compiler==nil { return Result{},fmt.Errorf("query executor is not configured") }
	page,err:=e.compiler.Compile(def,related,request); if err!=nil { return Result{},err }
	count,err:=e.compiler.CompileCount(def,related,request); if err!=nil { return Result{},err }
	var total int64
	if err:=e.db.QueryRowContext(ctx,count.SQL,count.Args...).Scan(&total); err!=nil { return Result{},fmt.Errorf("count query: %w",err) }
	rows,err:=e.db.QueryContext(ctx,page.SQL,page.Args...); if err!=nil { return Result{},fmt.Errorf("execute query: %w",err) }
	defer rows.Close()
	columns,err:=rows.Columns(); if err!=nil { return Result{},err }
	result:=Result{Rows:make([]map[string]any,0),Total:total,Limit:request.Limit,Offset:request.Offset}
	if result.Limit==0 { result.Limit=50 }
	for rows.Next() {
		values:=make([]any,len(columns)); destinations:=make([]any,len(columns))
		for i:=range values { destinations[i]=&values[i] }
		if err:=rows.Scan(destinations...); err!=nil { return Result{},fmt.Errorf("scan query row: %w",err) }
		record:=make(map[string]any,len(columns))
		for i,name:=range columns {
			value:=values[i]
			if bytes,ok:=value.([]byte); ok { record[name]=string(bytes) } else { record[name]=value }
		}
		result.Rows=append(result.Rows,record)
	}
	if err:=rows.Err(); err!=nil { return Result{},fmt.Errorf("iterate query rows: %w",err) }
	return result,nil
}

// Validate checks a query against published metadata without executing SQL.
func (e *Executor) Validate(def metadata.Definition, related map[string]metadata.Definition, request Request) error {
	if e == nil || e.compiler == nil { return fmt.Errorf("query executor is not configured") }
	if _, err := e.compiler.Compile(def, related, request); err != nil { return err }
	if _, err := e.compiler.CompileCount(def, related, request); err != nil { return err }
	return nil
}
