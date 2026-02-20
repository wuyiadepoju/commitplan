package commitplan

import (
	"context"
)

// Committer defines the interface for committing transaction plans
type Committer interface {
	Apply(ctx context.Context, plan *Plan) error
}
