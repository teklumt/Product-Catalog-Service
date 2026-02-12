package committer

import (
	"cloud.google.com/go/spanner"
	"context"
)

type Committer interface {
	Apply(ctx context.Context, mutations []*spanner.Mutation) error
}

type SpannerCommitter struct {
	client *spanner.Client
}

func NewSpannerCommitter(client *spanner.Client) *SpannerCommitter {
	return &SpannerCommitter{client: client}
}

func (c *SpannerCommitter) Apply(ctx context.Context, mutations []*spanner.Mutation) error {
	_, err := c.client.Apply(ctx, mutations)
	return err
}
