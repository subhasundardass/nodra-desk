# Application modules

Nodra Desk is a modular monolith: one application, one shared platform runtime, and one database. Modules own application-specific behavior; they are not separate services and do not own private database infrastructure.

A module registers its resources, methods, and hooks through the startup context. Modules that need startup or cleanup work may also implement ModuleInitializer and ModuleShutdowner.

Startup has two phases:
1. Every module registers its resources, methods, and hooks.
2. Optional module initializers run in registration order.

If initialization fails, already initialized modules are shut down in reverse order. During normal shutdown, the shared background job engine stops first, followed by initialized modules in reverse order.

The module context exposes shared metadata, document operations, and registries. It does not expose the platform background job engine: that engine is shared infrastructure, not an application module service.

HTTP and desktop transports depend on transport-facing job interfaces. Concrete application-module implementations are wired in internal/app, keeping transports independent of module packages.
