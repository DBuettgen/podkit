package containers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"

	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/internal/query"
	"github.com/dbuettgen/podkit/pkg/jsonstream"
)

// StatsStream reads sequential container statistics reports.
// Next must not be called concurrently.
type StatsStream struct {
	body    io.ReadCloser
	decoder *jsonstream.Decoder[container.StatsReport]
}

// Next reads the next statistics report.
// It returns io.EOF when the stream is exhausted.
func (s *StatsStream) Next() (container.StatsReport, error) {
	report, err := s.decoder.Decode()
	if err != nil {
		return container.StatsReport{}, err
	}

	if err := statsReportError(report.Error); err != nil {
		return report, err
	}

	return report, nil
}

// Close closes the underlying statistics stream.
func (s *StatsStream) Close() error {
	return s.body.Close()
}

func statsReportError(raw json.RawMessage) error {
	raw = bytes.TrimSpace(raw)

	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}

	var message string

	if err := json.Unmarshal(raw, &message); err == nil {
		if message == "" {
			return nil
		}

		return fmt.Errorf("container stats: %s", message)
	}

	return fmt.Errorf("container stats: %s", raw)
}

// Stats opens a stream of native container statistics.
// The caller must close the returned stream.
func (c *Client) Stats(
	ctx context.Context,
	opts container.StatsOptions,
) (*StatsStream, error) {
	if opts.Interval < 0 {
		return nil, fmt.Errorf(
			"stats interval must not be negative",
		)
	}

	q := url.Values{}

	query.SetBool(q, "all", opts.All)
	query.SetBool(q, "stream", opts.Stream)
	query.SetStrings(q, "containers", opts.Containers)

	if opts.Interval > 0 {
		query.SetInt(q, "interval", opts.Interval)
	}

	resp, err := c.backend.Get(
		ctx,
		"/libpod/containers/stats",
		q,
	)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return &StatsStream{
		body: resp.Body,
		decoder: jsonstream.NewDecoder[container.StatsReport](
			resp.Body,
		),
	}, nil
}
