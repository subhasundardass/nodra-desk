package metadata

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/doctype"
	"github.com/incurl/nodra-desk/ent/doctyperevision"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
)

// Repository persists published DocType metadata using Ent.
type Repository struct {
	client *ent.Client
}

// New creates a metadata repository.
func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// EnsurePublished creates a new immutable revision when the definition changes.
// If the current published revision has the same checksum, it is returned unchanged.
func (r *Repository) EnsurePublished(
	ctx context.Context,
	def platformmetadata.Definition,
) (platformmetadata.VersionedDefinition, error) {
	if r.client == nil {
		return platformmetadata.VersionedDefinition{}, errors.New("metadata database client is required")
	}

	def = platformmetadata.Normalize(def)
	if err := def.Validate(); err != nil {
		return platformmetadata.VersionedDefinition{}, err
	}

	checksum, err := platformmetadata.Checksum(def)
	if err != nil {
		return platformmetadata.VersionedDefinition{}, err
	}

	definition, err := platformmetadata.ToJSONMap(def)
	if err != nil {
		return platformmetadata.VersionedDefinition{}, err
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return platformmetadata.VersionedDefinition{}, fmt.Errorf("begin metadata transaction: %w", err)
	}
	defer tx.Rollback()

	docType, err := tx.DocType.Query().
		Where(doctype.NameEQ(def.Name)).
		Only(ctx)

	if err != nil {
		if !ent.IsNotFound(err) {
			return platformmetadata.VersionedDefinition{}, fmt.Errorf("find DocType %q: %w", def.Name, err)
		}

		docType, err = tx.DocType.Create().
			SetName(def.Name).
			SetModule(def.Module).
			SetDescription(def.Description).
			Save(ctx)
		if err != nil {
			return platformmetadata.VersionedDefinition{}, fmt.Errorf("create DocType %q: %w", def.Name, err)
		}
	}

	// Return the current revision if its definition has not changed.
	if docType.PublishedVersion > 0 {
		current, queryErr := tx.DocTypeRevision.Query().
			Where(
				doctyperevision.VersionEQ(docType.PublishedVersion),
				doctyperevision.HasDoctypeWith(doctype.IDEQ(docType.ID)),
				doctyperevision.StateEQ("published"),
			).
			Only(ctx)

		if queryErr != nil {
			return platformmetadata.VersionedDefinition{}, fmt.Errorf(
				"load current revision of DocType %q: %w",
				def.Name,
				queryErr,
			)
		}

		if current.Checksum == checksum {
			if err := tx.Commit(); err != nil {
				return platformmetadata.VersionedDefinition{}, fmt.Errorf("commit metadata transaction: %w", err)
			}

			return platformmetadata.VersionedDefinition{
				Definition: def,
				Version:    current.Version,
				Checksum:   current.Checksum,
			}, nil
		}
	}

	version := docType.PublishedVersion + 1
	now := time.Now().UTC()

	_, err = tx.DocTypeRevision.Create().
		SetDoctypeID(docType.ID).
		SetVersion(version).
		SetState("published").
		SetChecksum(checksum).
		SetDefinition(definition).
		SetPublishedAt(now).
		Save(ctx)
	if err != nil {
		return platformmetadata.VersionedDefinition{}, fmt.Errorf(
			"create revision %d for DocType %q: %w",
			version,
			def.Name,
			err,
		)
	}

	_, err = tx.DocType.UpdateOneID(docType.ID).
		SetModule(def.Module).
		SetDescription(def.Description).
		SetPublishedVersion(version).
		Save(ctx)
	if err != nil {
		return platformmetadata.VersionedDefinition{}, fmt.Errorf(
			"publish revision %d for DocType %q: %w",
			version,
			def.Name,
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return platformmetadata.VersionedDefinition{}, fmt.Errorf("commit metadata transaction: %w", err)
	}

	return platformmetadata.VersionedDefinition{
		Definition: def,
		Version:    version,
		Checksum:   checksum,
	}, nil
}

// ListPublished returns the currently published revision of every DocType.
func (r *Repository) ListPublished(
	ctx context.Context,
) ([]platformmetadata.VersionedDefinition, error) {
	if r.client == nil {
		return nil, errors.New("metadata database client is required")
	}

	docTypes, err := r.client.DocType.Query().
		Order(ent.Asc(doctype.FieldName)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list DocTypes: %w", err)
	}

	items := make([]platformmetadata.VersionedDefinition, 0, len(docTypes))

	for _, docType := range docTypes {
		if docType.PublishedVersion == 0 {
			continue
		}

		revision, err := r.publishedRevision(ctx, docType)
		if err != nil {
			return nil, err
		}

		def, err := platformmetadata.FromJSONMap(revision.Definition)
		if err != nil {
			return nil, fmt.Errorf(
				"decode DocType %q revision %d: %w",
				docType.Name,
				revision.Version,
				err,
			)
		}

		items = append(items, platformmetadata.VersionedDefinition{
			Definition: def,
			Version:    revision.Version,
			Checksum:   revision.Checksum,
		})
	}

	return items, nil
}

// GetPublished returns the current published revision of a DocType.
func (r *Repository) GetPublished(
	ctx context.Context,
	name string,
) (platformmetadata.VersionedDefinition, error) {
	if r.client == nil {
		return platformmetadata.VersionedDefinition{}, errors.New("metadata database client is required")
	}

	docType, err := r.client.DocType.Query().
		Where(doctype.NameEQ(name)).
		Only(ctx)

	if ent.IsNotFound(err) {
		return platformmetadata.VersionedDefinition{}, platformmetadata.ErrNotFound
	}
	if err != nil {
		return platformmetadata.VersionedDefinition{}, fmt.Errorf("find DocType %q: %w", name, err)
	}

	if docType.PublishedVersion == 0 {
		return platformmetadata.VersionedDefinition{}, platformmetadata.ErrNotFound
	}

	revision, err := r.publishedRevision(ctx, docType)
	if err != nil {
		return platformmetadata.VersionedDefinition{}, err
	}

	def, err := platformmetadata.FromJSONMap(revision.Definition)
	if err != nil {
		return platformmetadata.VersionedDefinition{}, fmt.Errorf(
			"decode DocType %q revision %d: %w",
			name,
			revision.Version,
			err,
		)
	}

	return platformmetadata.VersionedDefinition{
		Definition: def,
		Version:    revision.Version,
		Checksum:   revision.Checksum,
	}, nil
}

// publishedRevision loads the exact revision referenced by the DocType.
func (r *Repository) publishedRevision(
	ctx context.Context,
	docType *ent.DocType,
) (*ent.DocTypeRevision, error) {
	revision, err := r.client.DocTypeRevision.Query().
		Where(
			doctyperevision.VersionEQ(docType.PublishedVersion),
			doctyperevision.HasDoctypeWith(doctype.IDEQ(docType.ID)),
			doctyperevision.StateEQ("published"),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, fmt.Errorf(
			"published revision %d for DocType %q: %w",
			docType.PublishedVersion,
			docType.Name,
			platformmetadata.ErrNotFound,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("load published revision for DocType %q: %w", docType.Name, err)
	}

	return revision, nil
}

var _ platformmetadata.Catalog = (*Repository)(nil)
