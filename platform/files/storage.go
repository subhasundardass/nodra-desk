package files

import (
	"context"
	"io"
)

type Storage interface {
	Save(context.Context, string, io.Reader, int64) (int64, string, error)
	Open(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}
