package runtime

import (
	"context"
	"testing"

	platformaudit "github.com/incurl/nodra-desk/platform/audit"
)

type auditRecorder struct { entry platformaudit.Entry; calls int }
func (r *auditRecorder) Create(ctx context.Context, entry platformaudit.Entry) error { r.entry = entry; r.calls++; return nil }

func TestRecordAuditUsesActorAndSkipsReads(t *testing.T) {
	repository := &auditRecorder{}
	runtime := &Runtime{}
	runtime.SetAuditService(platformaudit.NewService(repository))
	request := Request{Resource: "SalesInvoice", ActorID: 42, Document: "INV-1", Values: map[string]any{"password": "secret", "status": "Confirmed"}}
	runtime.recordAudit(context.Background(), request, "update", request.Document)
	if repository.calls != 1 { t.Fatalf("audit calls = %d, want 1", repository.calls) }
	if repository.entry.Actor != "user:42" || repository.entry.Document != "INV-1" { t.Fatalf("audit entry = %+v", repository.entry) }
	if repository.entry.Changes["password"] != "[REDACTED]" { t.Fatalf("sensitive value not redacted: %#v", repository.entry.Changes) }
	runtime.recordAudit(context.Background(), request, "read", request.Document)
	if repository.calls != 1 { t.Fatalf("read operation was recorded, calls = %d", repository.calls) }
}
