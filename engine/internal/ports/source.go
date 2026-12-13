package ports

import (
	"context"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

type Reference struct {
	ID      string
	Locator string
}

type Page struct {
	References     []Reference
	NextCheckpoint string
	Done           bool
}

// SourceAdapter receives an opaque checkpoint; the collector persists it only after committing the page.
type SourceAdapter interface {
	Discover(ctx context.Context, checkpoint string) (Page, error)
	Retrieve(ctx context.Context, reference Reference) ([]byte, error)
	Parse(reference Reference, payload []byte) domain.RawJobPosting
}
