package spanner

import (
	"context"

	"github.com/wuyiadepoju/commitplan"
	"cloud.google.com/go/spanner"
)

// Committer implements commitplan.Committer using Spanner client
type Committer struct {
	client *spanner.Client
}

// NewCommitter creates a new Spanner committer
func NewCommitter(client *spanner.Client) *Committer {
	return &Committer{
		client: client,
	}
}

// Apply executes all mutations in the plan atomically
func (c *Committer) Apply(ctx context.Context, plan *commitplan.Plan) error {
	if plan == nil || len(plan.Mutations()) == 0 {
		return nil
	}

	_, err := c.client.Apply(ctx, plan.Mutations())
	return err
}
