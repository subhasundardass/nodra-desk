package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
)

// validateTreeRules applies the standard tree DocType conventions used by
// hierarchical masters: parent_account, company, and is_group.
func (r *Runtime) validateTreeRules(
	ctx context.Context,
	definition metadata.Definition,
	document documents.Document,
) error {
	if definition.IsTree {
		if err := r.validateTreeParent(ctx, definition, document); err != nil {
			return err
		}
	}

	// Any Link to a tree DocType is treated as a posting/reference field,
	// except Account.parent_account itself. Group nodes can organize the tree
	// but cannot be selected on transactional documents.
	for _, field := range definition.Fields {
		if field.Fieldtype != "Link" {
			continue
		}
		if definition.IsTree && field.Fieldname == "parent_account" {
			continue
		}

		targetName, ok := field.Options.(string)
		if !ok || strings.TrimSpace(targetName) == "" {
			continue
		}
		target, err := r.metadata.GetPublished(targetName)
		if err != nil {
			if errors.Is(err, metadata.ErrNotFound) {
				continue
			}
			return fmt.Errorf("%w: resolve linked DocType %q: %v", ErrInfrastructure, targetName, err)
		}
		if !target.Definition.IsTree {
			continue
		}

		accountName := treeString(document.Values[field.Fieldname])
		if accountName == "" {
			continue
		}
		account, err := r.getDocument(ctx, targetName, accountName)
		if err != nil {
			if errors.Is(err, documents.ErrNotFound) {
				return fmt.Errorf("%s: linked %s %q does not exist", field.Fieldname, targetName, accountName)
			}
			return fmt.Errorf("%w: load linked %s %q: %v", ErrInfrastructure, targetName, accountName, err)
		}
		if treeBool(account.Values["is_group"]) {
			return fmt.Errorf("%s: group account %q cannot be used for transactions; select a ledger account", field.Fieldname, accountName)
		}

		accountCompany := treeString(account.Values["company"])
		if hasCompanyField(definition) && treeString(document.Values["company"]) != accountCompany {
			return fmt.Errorf("%s: account %q belongs to a different company", field.Fieldname, accountName)
		}
	}

	return nil
}

func (r *Runtime) validateTreeParent(
	ctx context.Context,
	definition metadata.Definition,
	document documents.Document,
) error {
	parentName := treeString(document.Values["parent_account"])
	if parentName == "" {
		return nil
	}
	if parentName == document.Name {
		return errors.New("parent_account: an account cannot be its own parent")
	}

	parent, err := r.getDocument(ctx, definition.Name, parentName)
	if err != nil {
		if errors.Is(err, documents.ErrNotFound) {
			return fmt.Errorf("parent_account: parent account %q does not exist", parentName)
		}
		return fmt.Errorf("%w: load parent account %q: %v", ErrInfrastructure, parentName, err)
	}
	if !treeBool(parent.Values["is_group"]) {
		return fmt.Errorf("parent_account: parent account %q must be a group account", parentName)
	}

	company := treeString(document.Values["company"])
	parentCompany := treeString(parent.Values["company"])
	if company == "" || parentCompany != company {
		return fmt.Errorf("parent_account: parent and child accounts must belong to the same company")
	}

	// Walk the ancestor chain. A visited set catches both a cycle introduced
	// by this update and a pre-existing corrupt cycle in stored data.
	visited := map[string]struct{}{document.Name: {}}
	current := parent
	for {
		if _, exists := visited[current.Name]; exists {
			return errors.New("parent_account: circular account hierarchy is not allowed")
		}
		visited[current.Name] = struct{}{}

		nextName := treeString(current.Values["parent_account"])
		if nextName == "" {
			return nil
		}
		current, err = r.getDocument(ctx, definition.Name, nextName)
		if err != nil {
			if errors.Is(err, documents.ErrNotFound) {
				return fmt.Errorf("parent_account: ancestor account %q does not exist", nextName)
			}
			return fmt.Errorf("%w: load ancestor account %q: %v", ErrInfrastructure, nextName, err)
		}
	}
}

func treeString(value any) string {
	valueString, _ := value.(string)
	return strings.TrimSpace(valueString)
}

func treeBool(value any) bool {
	switch current := value.(type) {
	case bool:
		return current
	case int:
		return current != 0
	case int64:
		return current != 0
	case float64:
		return current != 0
	case string:
		return strings.EqualFold(strings.TrimSpace(current), "true") || strings.TrimSpace(current) == "1"
	default:
		return false
	}
}

func hasCompanyField(definition metadata.Definition) bool {
	for _, field := range definition.Fields {
		if field.Fieldname == "company" {
			return true
		}
	}
	return false
}
