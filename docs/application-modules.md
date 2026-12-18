# Application modules

Nodra Desk keeps its Go + Wails runtime. Application-specific behavior is installed into the shared platform runtime through Go modules.

A module implements `app.Module` and registers resources, executable methods, and lifecycle hooks against shared platform services.

```go
type SalesModule struct{}
func (SalesModule) Name() string { return "sales" }
func (SalesModule) Register(ctx *app.ModuleContext) error {
 return ctx.Methods.Register(methods.Method{
  Name: "Sales Invoice.recalculate", Resource: "Sales Invoice",
  Action: "update", Handler: recalculateInvoice,
 })
}
runtime, err := app.NewRuntimeWithModules(ctx, db, SalesModule{})
```

The existing `app.NewRuntime(ctx, db)` remains supported. Register modules once during startup and pass the resulting runtime to both HTTP and Wails adapters. Empty or duplicate names and module initialization errors fail startup.
