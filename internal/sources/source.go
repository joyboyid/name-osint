package sources

import (
	"context"

	"github.com/shiroe/osint/internal/models"
)

type Source interface {
	Name() string
	Search(ctx context.Context, query models.PersonQuery) ([]models.Result, error)
	Available() bool
	Info() models.SourceInfo
}