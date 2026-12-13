package metadata

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/doctype"
	"github.com/incurl/nodra-desk/ent/doctyperevision"
)

const revisionStatePublished = "published"

var ErrNotFound = errors.New("DocType not found")

// Repository handles metadata persistence using Ent.
type Repository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) *Repository {
	return &Repository{
		client: client,
	}
}

// EnsurePublished creates the initial published revision if the DocType
// does not already exist. Existing published definitions are not overwritten.
func (r *Repository) EnsurePublished(
	ctx context.Context,
	def Definition,
) (VersionedDefinition, error) {
	if r == nil || r.client == nil {
		return VersionedDefinition{}, errors.New("metadata database is not configured")
	}

	def = Normalize(def)
	if err := def.Validate(); err != nil {
		return VersionedDefinition{}, err
	}

	checksum, err := Checksum(def)
	if err != nil {
		return VersionedDefinition{}, fmt.Errorf("calculate DocType checksum: %w", err)
	}

	var result VersionedDefinition

	err = withTx(ctx, r.client, func(tx *ent.Tx) error {
		record, err := tx.DocType.Query().
			Where(doctype.NameEQ(def.Name)).
			Only(ctx)

		if err == nil {
			revision, err := tx.DocTypeRevision.Query().
				Where(
					doctyperevision.HasDoctypeWith(doctype.IDEQ(record.ID)),
					doctyperevision.VersionEQ(record.PublishedVersion),
					doctyperevision.StateEQ(revisionStatePublished),
				).
				Only(ctx)
			if err != nil {
				return fmt.Errorf("load published revision: %w", err)
			}

			result, err = mapVersionedDefinition(revision)
			return err
		}

		if !ent.IsNotFound(err) {
			return fmt.Errorf("find DocType: %w", err)
		}

		record, err = tx.DocType.Create().
			SetName(def.Name).
			SetModule(def.Module).
			SetDescription(def.Description).
			SetPublishedVersion(1).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("create DocType: %w", err)
		}

		now := time.Now()

		revision, err := tx.DocTypeRevision.Create().
			SetVersion(1).
			SetState(revisionStatePublished).
			SetChecksum(checksum).
			SetDefinition(mustDefinitionMap(def)).
			SetDoctype(record).
			SetPublishedAt(now).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("create initial DocType revision: %w", err)
		}

		result, err = mapVersionedDefinition(revision)
		return err
	})

	if err != nil {
		return VersionedDefinition{}, err
	}

	return result, nil
}


// Publish stores a new immutable published revision for a DocType.
// Publishing an unchanged definition is idempotent and does not create a revision.
func (r *Repository) Publish(ctx context.Context, def Definition) (VersionedDefinition, error) {
	if r == nil || r.client == nil {
		return VersionedDefinition{}, errors.New("metadata database is not configured")
	}

	def = Normalize(def)
	if err := def.Validate(); err != nil {
		return VersionedDefinition{}, err
	}
	checksum, err := Checksum(def)
	if err != nil {
		return VersionedDefinition{}, fmt.Errorf("calculate DocType checksum: %w", err)
	}

	var result VersionedDefinition
	err = withTx(ctx, r.client, func(tx *ent.Tx) error {
		record, err := tx.DocType.Query().Where(doctype.NameEQ(def.Name)).Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("find DocType: %w", err)
		}

		if ent.IsNotFound(err) {
			record, err = tx.DocType.Create().
				SetName(def.Name).
				SetModule(def.Module).
				SetDescription(def.Description).
				SetPublishedVersion(1).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create DocType: %w", err)
			}
			revision, err := tx.DocTypeRevision.Create().
				SetVersion(1).
				SetState(revisionStatePublished).
				SetChecksum(checksum).
				SetDefinition(mustDefinitionMap(def)).
				SetDoctype(record).
				SetPublishedAt(time.Now()).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create initial published revision: %w", err)
			}
			result, err = mapVersionedDefinition(revision)
			return err
		}

		current, err := tx.DocTypeRevision.Query().
			Where(
				doctyperevision.HasDoctypeWith(doctype.IDEQ(record.ID)),
				doctyperevision.VersionEQ(record.PublishedVersion),
				doctyperevision.StateEQ(revisionStatePublished),
			).Only(ctx)
		if err != nil {
			return fmt.Errorf("load current published revision: %w", err)
		}
		if current.Checksum == checksum {
			result, err = mapVersionedDefinition(current)
			return err
		}

		nextVersion := record.PublishedVersion + 1
		if _, err := tx.DocType.UpdateOne(record).
			SetModule(def.Module).
			SetDescription(def.Description).
			SetPublishedVersion(nextVersion).
			Save(ctx); err != nil {
			return fmt.Errorf("update DocType publication: %w", err)
		}

		revision, err := tx.DocTypeRevision.Create().
			SetVersion(nextVersion).
			SetState(revisionStatePublished).
			SetChecksum(checksum).
			SetDefinition(mustDefinitionMap(def)).
			SetDoctype(record).
			SetPublishedAt(time.Now()).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("create published revision %d: %w", nextVersion, err)
		}
		result, err = mapVersionedDefinition(revision)
		return err
	})
	if err != nil {
		return VersionedDefinition{}, err
	}
	return result, nil
}

// ListPublished returns the current published revision of every DocType.
func (r *Repository) ListPublished(
	ctx context.Context,
) ([]VersionedDefinition, error) {
	if r == nil || r.client == nil {
		return nil, errors.New("metadata database is not configured")
	}

	records, err := r.client.DocType.Query().
		Order(ent.Asc(doctype.FieldName)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list DocTypes: %w", err)
	}

	result := make([]VersionedDefinition, 0, len(records))

	for _, record := range records {
		revision, err := r.client.DocTypeRevision.Query().
			Where(
				doctyperevision.HasDoctypeWith(doctype.IDEQ(record.ID)),
				doctyperevision.VersionEQ(record.PublishedVersion),
				doctyperevision.StateEQ(revisionStatePublished),
			).
			Only(ctx)
		if err != nil {
			return nil, fmt.Errorf(
				"load published revision for DocType %q: %w",
				record.Name,
				err,
			)
		}

		item, err := mapVersionedDefinition(revision)
		if err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	return result, nil
}

// GetPublished returns the current published revision of a DocType.
func (r *Repository) GetPublished(
	ctx context.Context,
	name string,
) (VersionedDefinition, error) {
	if r == nil || r.client == nil {
		return VersionedDefinition{}, errors.New("metadata database is not configured")
	}

	record, err := r.client.DocType.Query().
		Where(doctype.NameEQ(name)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return VersionedDefinition{}, ErrNotFound
		}
		return VersionedDefinition{}, fmt.Errorf("find DocType: %w", err)
	}

	revision, err := r.client.DocTypeRevision.Query().
		Where(
			doctyperevision.HasDoctypeWith(doctype.IDEQ(record.ID)),
			doctyperevision.VersionEQ(record.PublishedVersion),
			doctyperevision.StateEQ(revisionStatePublished),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return VersionedDefinition{}, ErrNotFound
		}
		return VersionedDefinition{}, fmt.Errorf("load published revision: %w", err)
	}

	return mapVersionedDefinition(revision)
}

func mapVersionedDefinition(
	record *ent.DocTypeRevision,
) (VersionedDefinition, error) {
	def, err := FromJSONMap(record.Definition)
	if err != nil {
		return VersionedDefinition{}, fmt.Errorf("decode DocType revision: %w", err)
	}

	return VersionedDefinition{
		Definition: def,
		Version:    record.Version,
		Checksum:   record.Checksum,
	}, nil
}

func mustDefinitionMap(def Definition) map[string]any {
	result, _ := ToJSONMap(def)
	return result
}

func withTx(
	ctx context.Context,
	client *ent.Client,
	fn func(*ent.Tx) error,
) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin metadata transaction: %w", err)
	}

	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit metadata transaction: %w", err)
	}

	return nil
}
