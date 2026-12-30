package app

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	accountingmodule "github.com/incurl/nodra-desk/internal/modules/accounting"
	platformauth "github.com/incurl/nodra-desk/platform/auth"
	platformdocuments "github.com/incurl/nodra-desk/platform/documents"
	platformfiles "github.com/incurl/nodra-desk/platform/files"
	"github.com/incurl/nodra-desk/platform/hooks"
	platformaudit "github.com/incurl/nodra-desk/platform/audit"
	platformjob "github.com/incurl/nodra-desk/platform/job"
	platformmetadata "github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

func NewRuntime(ctx context.Context, db *database.Database) (*platformruntime.Runtime, error) {
	return NewRuntimeWithModules(ctx, db)
}

func NewRuntimeWithModules(ctx context.Context, db *database.Database, modules ...Module) (*platformruntime.Runtime, error) {
	if db == nil {
		return nil, fmt.Errorf("database is required")
	}
	authService := platformauth.NewService(platformauth.NewRepository(db.SQLDB(), db.Dialect()))
	docTypeService, err := platformmetadata.NewService(ctx, platformmetadata.NewRepository(db.SQLDB(), db.Dialect()))
	if err != nil {
		return nil, fmt.Errorf("initialize metadata service: %w", err)
	}
	resourceRegistry := registry.NewRegistry()
	methodRegistry := methods.NewRegistry()
	if err := registerAuthMethods(resourceRegistry, methodRegistry, authService); err != nil {
		return nil, fmt.Errorf("register authentication methods: %w", err)
	}
	if err := registerMetadataMethods(resourceRegistry, methodRegistry, docTypeService); err != nil {
		return nil, fmt.Errorf("register metadata methods: %w", err)
	}
	documentService := platformdocuments.NewService(platformdocuments.NewRepository(db.SQLDB(), db.Dialect()), docTypeService)
	if err := documentService.MigrateNameSeries(ctx); err != nil {
		return nil, fmt.Errorf("initialize name series: %w", err)
	}
	hookRegistry := hooks.NewRegistry()
	accountingService, err := accountingmodule.NewService(db.SQLDB(), db.Dialect())
	if err != nil {
		return nil, fmt.Errorf("initialize accounting service: %w", err)
	}
	if err := accountingService.RegisterHooks(hookRegistry); err != nil {
		return nil, fmt.Errorf("register accounting lifecycle hooks: %w", err)
	}
	fileRepository, err := platformfiles.NewRepository(db.SQLDB(), db.Dialect())
	if err != nil {
		return nil, fmt.Errorf("initialize file repository: %w", err)
	}
	if err := fileRepository.Migrate(ctx); err != nil {
		return nil, fmt.Errorf("initialize file metadata: %w", err)
	}
	var fileStorage platformfiles.Storage
	fileBackend := "local"
	if db.StorageDriver() == "s3" && db.S3Endpoint() != "" && db.S3Bucket() != "" && db.S3Region() != "" && db.S3AccessKey() != "" && db.S3SecretKey() != "" {
		s3Storage, storageErr := platformfiles.NewS3Storage(platformfiles.S3Config{
			Endpoint: db.S3Endpoint(), Bucket: db.S3Bucket(), Region: db.S3Region(),
			AccessKey: db.S3AccessKey(), SecretKey: db.S3SecretKey(),
		}, nil)
		if storageErr != nil {
			return nil, fmt.Errorf("initialize S3 file storage: %w", storageErr)
		}
		fileStorage = s3Storage
		fileBackend = "s3"
	} else {
		localStorage, storageErr := platformfiles.NewLocalStorage(db.FilesPath())
		if storageErr != nil {
			return nil, fmt.Errorf("initialize local file storage: %w", storageErr)
		}
		fileStorage = localStorage
	}
	fileService, err := platformfiles.NewService(fileRepository, fileStorage, fileBackend, platformfiles.DefaultMaxSize)
	if err != nil {
		return nil, fmt.Errorf("initialize file service: %w", err)
	}
	jobStore, err := platformjob.NewStore(db.SQLDB(), db.Dialect())
	if err != nil {
		return nil, fmt.Errorf("initialize job store: %w", err)
	}
	if err := jobStore.Migrate(ctx); err != nil {
		return nil, fmt.Errorf("migrate job store: %w", err)
	}
	jobEngine, err := platformjob.NewEngine(jobStore, nil, platformjob.Config{})
	if err != nil {
		return nil, fmt.Errorf("initialize job engine: %w", err)
	}
	auditRepository, err := platformaudit.NewSQLRepository(db.SQLDB(), db.Dialect())
	if err != nil { return nil, fmt.Errorf("initialize audit repository: %w", err) }
	if err := auditRepository.Migrate(ctx); err != nil { return nil, fmt.Errorf("migrate audit log: %w", err) }
	auditService := platformaudit.NewService(auditRepository)
	if err := registerAuditMethods(resourceRegistry, methodRegistry, auditService); err != nil {
		_ = jobEngine.Shutdown(ctx)
		return nil, fmt.Errorf("register audit methods: %w", err)
	}
	platformRuntime := platformruntime.New(resourceRegistry, methodRegistry, docTypeService, nil, documentService, hookRegistry)
	platformRuntime.SetAuthService(authService)
	platformRuntime.SetAuditService(auditService)
	platformRuntime.SetFileService(fileService)
	platformRuntime.SetJobEngine(jobEngine)
	if err := registerLinkMethods(resourceRegistry, methodRegistry, platformRuntime); err != nil {
		_ = jobEngine.Shutdown(ctx)
		return nil, fmt.Errorf("register link methods: %w", err)
	}
	if err := registerFileMethods(resourceRegistry, methodRegistry, fileService, platformRuntime); err != nil {
		_ = jobEngine.Shutdown(ctx)
		return nil, fmt.Errorf("register file methods: %w", err)
	}
	if err := registerBackgroundJobMethods(resourceRegistry, methodRegistry, jobEngine); err != nil {
		_ = jobEngine.Shutdown(ctx)
		return nil, fmt.Errorf("register background job methods: %w", err)
	}
	moduleContext := &ModuleContext{Database: db, Metadata: docTypeService, Documents: documentService,
		Resources: resourceRegistry, Methods: methodRegistry, Hooks: hookRegistry}
	if err := registerModules(ctx, moduleContext, modules...); err != nil {
		_ = jobEngine.Shutdown(ctx)
		return nil, err
	}
	platformRuntime.SetShutdownHook(moduleContext.lifecycle.Shutdown)
	return platformRuntime, nil
}
