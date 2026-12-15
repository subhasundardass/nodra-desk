package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

func TestRuntimeUpdateRejectsStaleClientRevision(t *testing.T) {
	rt, repo := newTestRuntime(t)
	doc := documents.NewDocument("TestDocument", map[string]any{"title":"Original"})
	doc.Name = "REVISION-001"
	saveTestDocument(t, repo, doc)

	request := Request{
		Resource:"TestDocument", Method:"update", Role:"Administrator",
		Document:"REVISION-001", ExpectedRevision:1,
		Values:map[string]any{"title":"First update"},
	}
	if err:=rt.Update(context.Background(),request); err!=nil { t.Fatalf("first update: %v",err) }
	request.Values=map[string]any{"title":"Stale update"}
	if err:=rt.Update(context.Background(),request); !errors.Is(err,documents.ErrConflict) {
		t.Fatalf("expected stale revision conflict, got %v",err)
	}
	current:=getTestDocument(t,repo,"REVISION-001")
	if current.Revision!=2 || current.Values["title"]!="First update" {
		t.Fatalf("stale request changed current document: %#v",current)
	}
}

func TestRuntimeDoesNotEditSubmittedDocument(t *testing.T) {
	rt, repo := newTestRuntime(t)
	doc:=documents.NewDocument("TestDocument",map[string]any{"title":"Submitted"})
	doc.Name="SUBMITTED-001"
	doc.DocStatus=documents.DocStatusSubmitted
	saveTestDocument(t,repo,doc)
	err:=rt.Update(context.Background(),Request{
		Resource:"TestDocument",Method:"update",Role:"Administrator",
		Document:"SUBMITTED-001",ExpectedRevision:1,Values:map[string]any{"title":"Changed"},
	})
	if !errors.Is(err,ErrDocumentNotEditable) { t.Fatalf("expected immutable document error, got %v",err) }
}
