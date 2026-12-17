package images

import (
	"context"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/internal/apiclient"
)

// History returns the build history of a locally stored image.
//
// The image can be identified by name or ID.
// Entries are returned in server-provided order.
func (c *Client) History(
	ctx context.Context,
	name string,
) ([]image.HistoryEntry, error) {
	path := "/libpod/images/" +
		apiclient.EscapePath(name) +
		"/history"

	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var history []image.HistoryEntry

	if err := c.backend.DecodeResponse(resp, &history); err != nil {
		return nil, err
	}

	return history, nil
}
