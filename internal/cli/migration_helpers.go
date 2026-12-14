package cli

import (
	"fmt"
	"sort"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/migrations"
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

func newMetadataRepository(db *database.Database) *metadata.Repository {
	return metadata.NewRepository(db.Client())
}

func newMigrationService(cfg config.Config, db *database.Database) (*migrations.Service, error) {
	dialect, err := schema.NewDialect(schema.Dialect(cfg.Database.Driver))
	if err != nil { return nil, fmt.Errorf("configure schema dialect: %w", err) }
	introspector, err := schema.NewIntrospector(db.SQLDB(), dialect)
	if err != nil { return nil, fmt.Errorf("create schema introspector: %w", err) }
	executor := schema.NewExecutor(db.SQLDB(), dialect)
	repository := migrations.NewRepository(db.Client())
	return migrations.NewService(introspector, executor, repository), nil
}

// orderDocTypesForMigration validates Table-field targets and places child
// tables before their parents. The migration command still plans and applies
// each table independently; this ordering makes the dependency explicit.
func orderDocTypesForMigration(items []metadata.VersionedDefinition) ([]metadata.VersionedDefinition, error) {
	definitions := make(map[string]metadata.Definition, len(items))
	mapper := schema.NewMapper()
	for _, item := range items {
		def := metadata.Normalize(item.Definition)
		if _, err := mapper.Map(def); err != nil {
			return nil, fmt.Errorf("validate DocType %q schema: %w", def.Name, err)
		}
		if _, exists := definitions[def.Name]; exists {
			return nil, fmt.Errorf("duplicate published DocType %q", def.Name)
		}
		definitions[def.Name] = def
	}
	for _, item := range items {
		parent := definitions[item.Definition.Name]
		mapped, err := mapper.Map(parent)
		if err != nil { return nil, err }
		for _, relation := range mapped.ChildRelations {
			child, ok := definitions[relation.ChildDocType]
			if !ok {
				return nil, fmt.Errorf("DocType %q field %q references unpublished child DocType %q", parent.Name, relation.Fieldname, relation.ChildDocType)
			}
			if !child.IsChild {
				return nil, fmt.Errorf("DocType %q field %q references %q, which is not marked is_child", parent.Name, relation.Fieldname, child.Name)
			}
		}
	}
	ordered := append([]metadata.VersionedDefinition(nil), items...)
	sort.SliceStable(ordered, func(i, j int) bool {
		left := definitions[ordered[i].Definition.Name].IsChild
		right := definitions[ordered[j].Definition.Name].IsChild
		if left == right { return ordered[i].Definition.Name < ordered[j].Definition.Name }
		return left
	})
	return ordered, nil
}
