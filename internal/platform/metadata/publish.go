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

// Publish stores a new immutable published revision. An unchanged definition
// is idempotent and does not create another revision.
func (r *Repository) Publish(ctx context.Context, def Definition) (VersionedDefinition, error) {
	if r == nil || r.client == nil {
		return VersionedDefinition{}, errors.New("metadata database is not configured")
	}
	def = Normalize(def)
	if err := def.Validate(); err != nil { return VersionedDefinition{}, err }
	checksum, err := Checksum(def)
	if err != nil { return VersionedDefinition{}, fmt.Errorf("calculate DocType checksum: %w", err) }

	var result VersionedDefinition
	err = withTx(ctx, r.client, func(tx *ent.Tx) error {
		record, err := tx.DocType.Query().Where(doctype.NameEQ(def.Name)).Only(ctx)
		if err != nil && !ent.IsNotFound(err) { return fmt.Errorf("find DocType: %w", err) }
		if ent.IsNotFound(err) {
			record, err = tx.DocType.Create().
				SetName(def.Name).SetModule(def.Module).SetDescription(def.Description).
				SetPublishedVersion(1).Save(ctx)
			if err != nil { return fmt.Errorf("create DocType: %w", err) }
			revision, err := tx.DocTypeRevision.Create().
				SetVersion(1).SetState(revisionStatePublished).SetChecksum(checksum).
				SetDefinition(mustDefinitionMap(def)).SetDoctype(record).
				SetPublishedAt(time.Now()).Save(ctx)
			if err != nil { return fmt.Errorf("create initial published revision: %w", err) }
			result, err = mapVersionedDefinition(revision)
			return err
		}

		current, err := tx.DocTypeRevision.Query().Where(
			doctyperevision.HasDoctypeWith(doctype.IDEQ(record.ID)),
			doctyperevision.VersionEQ(record.PublishedVersion),
			doctyperevision.StateEQ(revisionStatePublished),
		).Only(ctx)
		if err != nil { return fmt.Errorf("load current published revision: %w", err) }
		if current.Checksum == checksum {
			result, err = mapVersionedDefinition(current)
			return err
		}

		nextVersion := record.PublishedVersion + 1
		if _, err := tx.DocType.UpdateOne(record).
			SetModule(def.Module).SetDescription(def.Description).
			SetPublishedVersion(nextVersion).Save(ctx); err != nil {
			return fmt.Errorf("update DocType publication: %w", err)
		}
		revision, err := tx.DocTypeRevision.Create().
			SetVersion(nextVersion).SetState(revisionStatePublished).SetChecksum(checksum).
			SetDefinition(mustDefinitionMap(def)).SetDoctype(record).
			SetPublishedAt(time.Now()).Save(ctx)
		if err != nil { return fmt.Errorf("create published revision %d: %w", nextVersion, err) }
		result, err = mapVersionedDefinition(revision)
		return err
	})
	if err != nil { return VersionedDefinition{}, err }
	return result, nil
}
