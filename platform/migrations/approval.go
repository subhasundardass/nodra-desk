package migrations

import "fmt"

// ValidateApproval checks whether a migration preview has the required
// explicit authorization before execution.
func ValidateApproval(
	preview MigrationPreview,
	approval MigrationApproval,
) error {
	if preview.DocType == "" {
		return fmt.Errorf("migration preview has no DocType")
	}

	if preview.Plan.DocType != preview.DocType {
		return fmt.Errorf("migration preview DocType does not match its plan")
	}

	if preview.DesiredSchema.DocType != preview.DocType {
		return fmt.Errorf("migration preview does not match the desired schema")
	}

	if preview.Plan.Table != preview.DesiredSchema.Table.Name {
		return fmt.Errorf("migration preview table does not match desired schema")
	}

	if !approval.Approved {
		return fmt.Errorf("migration requires explicit approval")
	}

	if preview.Plan.Breaking && !approval.AllowBreaking {
		return fmt.Errorf("breaking migration requires additional approval")
	}

	return nil
}
