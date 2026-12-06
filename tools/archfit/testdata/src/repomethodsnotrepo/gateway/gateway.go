package gateway

import "context"

type QuestionAPIClient struct{}

func (c *QuestionAPIClient) Claim(ctx context.Context, id string) error { return nil }

func (c *QuestionAPIClient) Complete(ctx context.Context, id string) error { return nil }

type ListRepository interface {
	AddEntry(ctx context.Context, id string) error
}
