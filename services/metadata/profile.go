package metadata

import (
	"context"

	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
)

// WithDefaultRegionFromMetadata is a profile option that fetches the region from the metadata server if not already set.
func WithDefaultRegionFromMetadata(ctx context.Context, client *Client) func(*profile.Options) error {
	return profile.WithDefaultRegion(func() (string, error) {
		return client.GetRegion(ctx)
	})
}
