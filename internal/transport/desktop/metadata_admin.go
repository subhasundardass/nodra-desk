package desktop

import (
	"context"
	"errors"

	"github.com/incurl/nodra-desk/platform/metadata"
)

type DocTypeValidationResult struct {
	Valid      bool               `json:"valid"`
	Definition metadata.Definition `json:"definition"`
}
