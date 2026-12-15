package documents

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	_ "modernc.org/sqlite"
)

func newRepositoryTest(t *testing.T) *Repository {
	t.Helper()
	ctx:=context.Background()
	db,err:=sql.Open("sqlite","file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err!=nil { t.Fatal(err) }
	client:=ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite,db)))
	if err:=client.Schema.Create(ctx); err!=nil { t.Fatal(err) }
	t.Cleanup(func(){ _=client.Close(); _=db.Close() })
	return NewRepository(client)
}

func TestRepositoryUpdateUsesOptimisticRevision(t *testing.T) {
	ctx:=context.Background()
	repo:=newRepositoryTest(t)
	doc:=NewDocument("Invoice",map[string]any{"total":100})
	doc.Name="INV-001"
	if err:=repo.Create(ctx,doc); err!=nil { t.Fatal(err) }
	first,err:=repo.Get(ctx,"Invoice","INV-001")
	if err!=nil { t.Fatal(err) }
	stale:=first
	stale.Values=map[string]any{"total": first.Values["total"]}
	first.Values["total"]=125
	if err:=repo.Update(ctx,first); err!=nil { t.Fatal(err) }
	stale.Values["total"]=150
	if err:=repo.Update(ctx,stale); !errors.Is(err,ErrConflict) { t.Fatalf("expected revision conflict, got %v",err) }
	current,err:=repo.Get(ctx,"Invoice","INV-001")
	if err!=nil { t.Fatal(err) }
	if current.Revision!=2 { t.Fatalf("expected revision 2, got %d",current.Revision) }
	if current.Values["total"]!=float64(125) && current.Values["total"]!=125 { t.Fatalf("stale update overwrote value: %#v",current.Values["total"]) }
}

func TestRepositoryListPaginatesAndCounts(t *testing.T) {
	ctx:=context.Background()
	repo:=newRepositoryTest(t)
	for _,name:=range []string{"INV-001","INV-002","CRN-001"} {
		doc:=NewDocument("Invoice",map[string]any{"reference":name})
		doc.Name=name
		if err:=repo.Create(ctx,doc); err!=nil { t.Fatal(err) }
	}
	status:=DocStatusDraft
	items,total,err:=repo.List(ctx,"Invoice",ListOptions{Limit:1,Offset:1,Search:"INV",DocStatus:&status,SortBy:"name"})
	if err!=nil { t.Fatal(err) }
	if total!=2 { t.Fatalf("expected total 2, got %d",total) }
	if len(items)!=1 || items[0].Name!="INV-002" { t.Fatalf("unexpected page: %#v",items) }
}
