package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// CatalogEntry describes a DocType definition discovered in the project tree.
type CatalogEntry struct {
	Path             string      `json:"path"`
	Definition       *Definition `json:"definition,omitempty"`
	Status           string      `json:"status"`
	PublishedVersion int         `json:"published_version,omitempty"`
	Error            string      `json:"error,omitempty"`
}

// Catalog discovers project DocType definitions independently from publication state.
type Catalog struct {
	root string
}

// NewCatalog uses the supplied directory, NODRA_DESK_DOCTYPE_DIR, or ./doctypes.
func NewCatalog(root string) *Catalog {
	if strings.TrimSpace(root) == "" {
		root = os.Getenv("NODRA_DESK_DOCTYPE_DIR")
	}
	if strings.TrimSpace(root) == "" {
		root = "./doctypes"
	}
	return &Catalog{root: root}
}

// List scans the configured directory and overlays publication state from metadata storage.
func (c *Catalog) List(ctx context.Context, published []VersionedDefinition) ([]CatalogEntry, error) {
	if c == nil {
		return nil, errors.New("DocType catalog is not configured")
	}
	root, err := filepath.Abs(c.root)
	if err != nil {
		return nil, fmt.Errorf("resolve DocType directory: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []CatalogEntry{}, nil
		}
		return nil, fmt.Errorf("access DocType directory %q: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("DocType path %q is not a directory", root)
	}

	publishedByName := make(map[string]VersionedDefinition, len(published))
	for _, item := range published {
		publishedByName[item.Definition.Name] = item
	}

	entries := make([]CatalogEntry, 0)
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if entry.IsDir() || entry.Name() != "doctype.json" {
			return nil
		}

		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		item := CatalogEntry{Path: filepath.ToSlash(relative), Status: "draft"}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			item.Status, item.Error = "invalid", readErr.Error()
			entries = append(entries, item)
			return nil
		}
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		decoder.DisallowUnknownFields()
		var definition Definition
		decodeErr := decoder.Decode(&definition)
		if decodeErr == nil {
			var trailing any
			if err := decoder.Decode(&trailing); err != io.EOF {
				if err == nil {
					decodeErr = errors.New("contains multiple JSON values")
				} else {
					decodeErr = err
				}
			}
		}
		if decodeErr == nil {
			definition = Normalize(definition)
			decodeErr = definition.Validate()
		}
		if decodeErr != nil {
			item.Status, item.Error = "invalid", decodeErr.Error()
			entries = append(entries, item)
			return nil
		}
		item.Definition = &definition
		if current, ok := publishedByName[definition.Name]; ok {
			item.PublishedVersion = current.Version
			checksum, checksumErr := Checksum(definition)
			if checksumErr != nil {
				item.Status, item.Error = "invalid", checksumErr.Error()
			} else if checksum == current.Checksum {
				item.Status = "published"
			} else {
				item.Status = "update_available"
			}
		}
		entries = append(entries, item)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan DocType directory %q: %w", root, err)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Definition == nil {
			return entries[j].Definition != nil
		}
		if entries[j].Definition == nil {
			return false
		}
		return entries[i].Definition.Name < entries[j].Definition.Name
	})
	return entries, nil
}
