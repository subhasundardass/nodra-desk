# Application modules

Nodra Desk is a modular monolith: one application, one shared platform runtime, and one database. Modules own application-specific behavior; they are not separate services and do not own private database infrastructure.

A module registers its resources, methods, and hooks through the startup context.

```go
type SalesModule struct{}
func (SalesModule) Name() string { return "sales" }
func (SalesModule) Register(ctx *app.ModuleContext) error {
	return ctx.Methods.Register(methods.Method{
		Name: "Sales Invoice.recalculate", Resource: "Sales Invoice",
		Action: "update", Handler: recalculateInvoice,
	})
}
```

Modules are registered once during application startup. Duplicate or empty module names and registration errors fail startup. The module context exposes shared metadata, document operations, and registries. It does not expose the platform background job engine: that engine is shared infrastructure, not an application module service.

HTTP and desktop transports depend on transport-facing job interfaces. Concrete application-module implementations are wired in internal/app, keeping transports independent of module packages.
