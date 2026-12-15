package app

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformdocuments "github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
	"github.com/incurl/nodra-desk/internal/platform/registry"
	platformquery "github.com/incurl/nodra-desk/internal/platform/query"
	platformreports "github.com/incurl/nodra-desk/internal/platform/reports"
	platformschema "github.com/incurl/nodra-desk/internal/platform/schema"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

func NewRuntime(
	ctx context.Context,
	db *database.Database,
) (*platformruntime.Runtime, error) {
	if db == nil {
		return nil, fmt.Errorf("database is required")
	}

	client := db.Client()

	docTypeService, err := platformmetadata.NewService(
		ctx,
		platformmetadata.NewRepository(client),
	)
	if err != nil {
		return nil, fmt.Errorf("initialize metadata service: %w", err)
	}

	dialectName := platformschema.DialectSQLite
	if db.IsPostgres() {
		dialectName = platformschema.DialectPostgres
	}
	sqlDialect, err := platformschema.NewDialect(dialectName)
	if err != nil {
		return nil, fmt.Errorf("initialize SQL dialect: %w", err)
	}
	if err := platformschema.MigrateLegacyTableNames(ctx, db.SQLDB(), sqlDialect, docTypeService.ListPublished()); err != nil {
		return nil, fmt.Errorf("migrate legacy DocType table names: %w", err)
	}
	if err := platformschema.EnsurePublishedTables(ctx, db.SQLDB(), sqlDialect, docTypeService.ListPublished()); err != nil {
		return nil, fmt.Errorf("initialize DocType tables: %w", err)
	}

	resourceRegistry := registry.NewRegistry()
	methodRegistry := methods.NewRegistry()
	permissionRepository := permissions.NewSQLRepository(db.SQLDB(), db.IsPostgres())

	operations := []string{
		"get",
		"list",
		"create",
		"update",
		"delete",
		"submit",
		"cancel",
		"transition",
		"query",
	}

	for _, published := range docTypeService.ListPublished() {
		definition := published.Definition

		if !definition.IsChild && !definition.IsVirtual {
			legacy := make([]permissions.RolePermission, 0, len(definition.Permissions))
			for _, p := range definition.Permissions {
				legacy = append(legacy, permissions.RolePermission{
					Role: p.Role, DocType: definition.Name, Read: p.Read, Create: p.Create,
					Write: p.Write, Delete: p.Delete, Submit: p.Submit, Cancel: p.Cancel,
				})
			}
			if err := permissionRepository.SeedLegacyRolePermissions(ctx, definition.Name, legacy); err != nil {
				return nil, fmt.Errorf("migrate legacy permissions for %s: %w", definition.Name, err)
			}
		}

		if !definition.IsChild && !definition.IsVirtual && definition.Workflow != nil {
			legacyWorkflow := make([]permissions.WorkflowPermission, 0)
			for _, transition := range definition.Workflow.Transitions {
				for _, role := range transition.Roles {
					legacyWorkflow = append(legacyWorkflow, permissions.WorkflowPermission{
						Role: role, DocType: definition.Name, Transition: transition.ID,
					})
				}
			}
			if err := permissionRepository.SeedLegacyWorkflowPermissions(ctx, definition.Name, legacyWorkflow); err != nil {
				return nil, fmt.Errorf("migrate legacy workflow permissions for %s: %w", definition.Name, err)
			}
		}

		if definition.IsChild || definition.IsVirtual {
			continue
		}

		resourceMethods := make([]string, 0, len(operations))

		for _, operation := range operations {
			methodName := definition.Name + "." + operation

			if err := methodRegistry.Register(methods.Method{
				Name:     methodName,
				Resource: definition.Name,
			}); err != nil {
				return nil, fmt.Errorf("register method %q: %w", methodName, err)
			}

			resourceMethods = append(resourceMethods, methodName)
		}

		if err := resourceRegistry.Register(registry.Resource{
			Name:        definition.Name,
			Description: definition.Description,
			Methods:     resourceMethods,
		}); err != nil {
			return nil, fmt.Errorf("register resource %q: %w", definition.Name, err)
		}

	}

	if err := permissions.SeedDefaultRoles(ctx, client, db.SQLDB(), db.IsPostgres(), docTypeService.ListPublished()); err != nil {
		return nil, fmt.Errorf("seed default roles: %w", err)
	}

	permissionService := permissions.NewSQLService(permissionRepository)

	documentRepository := platformdocuments.NewRepository(db.SQLDB(), docTypeService, sqlDialect)
	if err := documentRepository.EnsureNamingSeriesTable(ctx); err != nil {
		return nil, fmt.Errorf("initialize naming series counters: %w", err)
	}
	if err := documentRepository.MigrateLegacyDocuments(ctx); err != nil {
		return nil, fmt.Errorf("migrate legacy business documents: %w", err)
	}
	documentService := platformdocuments.NewService(documentRepository)

	hookRegistry := hooks.NewRegistry()

	queryDialect := platformquery.SQLite
	if db.IsPostgres() { queryDialect = platformquery.Postgres }
	queryCompiler, err := platformquery.NewCompiler(queryDialect)
	if err != nil { return nil, fmt.Errorf("initialize query compiler: %w", err) }
	queryExecutor, err := platformquery.NewExecutor(db.SQLDB(), queryCompiler)
	if err != nil { return nil, fmt.Errorf("initialize query executor: %w", err) }
	reportRepository, err := platformreports.NewRepository(db.SQLDB(), db.IsPostgres())
	if err != nil { return nil, fmt.Errorf("initialize report definitions: %w", err) }

	runtime := platformruntime.New(
		resourceRegistry,
		methodRegistry,
		docTypeService,
		permissionService,
		documentService,
		hookRegistry,
	)
	runtime.SetQueryExecutor(queryExecutor)
	runtime.SetReportRepository(reportRepository)
	return runtime, nil
}
