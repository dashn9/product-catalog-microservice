package committer

import (
	"context"

	"cloud.google.com/go/spanner"
)

// Committer atomically commits a set of Spanner mutations in a single transaction.
//
// NOTE: github.com/Vektor-AI/commitplan was intended here but is not publicly
// available. This is a local replacement using spanner.Client.Apply directly.
type Committer func(ctx context.Context, mutations ...*spanner.Mutation) error

// New returns a Committer backed by the given Spanner client.
func New(client *spanner.Client) Committer {
	return func(ctx context.Context, mutations ...*spanner.Mutation) error {
		if len(mutations) == 0 {
			return nil
		}
		_, err := client.Apply(ctx, mutations)
		return err
	}
}
