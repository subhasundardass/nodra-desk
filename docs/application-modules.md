# Application modules

Nodra Desk keeps its Go + Wails runtime. Application-specific behavior is
installed into the shared platform runtime through Go modules.

A module implements `app.Module` and registers resources, executable methods,
and lifecycle hooks against the platform services:

```go
type SalesModule struct{}

func (SalesModule) Name() string { return "sales" }

func (SalesModule) Register(ctx *app.ModuleContext) error {
	if err := ctx.Resources.Register(registry.Resource{
		Name: "Sales Invoice",
		Methods: []string{"Sales Invoice.recalculate"},
	}); err != nil {
		return err
	}

	return ctx.Methods.Register(methods.Method{
		Name: "Sales Invoice.recalculate",
		Resource: "Sales Invoice",
		Action: "update",
		Handler: recalculateInvoice,
	})
}
```

Pass modules during runtime construction:

```go
runtime, err := app.NewRuntimeWithModules(ctx, db, SalesModule{})
```

The existing `app.NewRuntime(ctx, db)` remains supported and creates the
platform runtime without application modules. Register modules once at process
startup and pass the resulting runtime to both the HTTP and Wails adapters.
This keeps authorization, document behavior, and business rules in shared Go
services rather than duplicating them in transport handlers.

Module registration is deterministic and fails startup for empty or duplicate
module names, or when a module reports an initialization error. Metadata may
declare capabilities and schemas; executable behavior remains trusted Go code.
