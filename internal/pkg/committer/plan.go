package committer

import (
	"context"

	"cloud.google.com/go/spanner"
)

// Plan accumulates Spanner mutations to be applied atomically.
// This re-implements the interface of github.com/Vektor-AI/commitplan locally.
// When the real package is available, swap this file out for a thin wrapper.
type Plan struct {
	mutations []*spanner.Mutation
}

func NewPlan() *Plan { return &Plan{} }

// Add appends a mutation to the plan. Nil mutations are silently ignored.
func (p *Plan) Add(mut *spanner.Mutation) {
	if mut != nil {
		p.mutations = append(p.mutations, mut)
	}
}

// Committer applies a Plan's mutations atomically against Spanner.
type Committer struct {
	client *spanner.Client
}

func New(client *spanner.Client) *Committer {
	return &Committer{client: client}
}

// Apply sends all mutations in the plan as a single atomic Spanner write.
func (c *Committer) Apply(ctx context.Context, plan *Plan) error {
	if len(plan.mutations) == 0 {
		return nil
	}
	_, err := c.client.Apply(ctx, plan.mutations)
	return err
}
