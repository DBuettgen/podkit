package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const maxErrorBodySize = 64 * 1024

func checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(
		io.LimitReader(resp.Body, maxErrorBodySize),
	)
	if err != nil {
		return fmt.Errorf(
			"read error response (status %d): %w",
			resp.StatusCode,
			err,
		)
	}

	return newAPIError(
		resp.StatusCode,
		resp.Request.Method,
		resp.Request.URL.Path,
		body,
	)
}

func decodeResponse(resp *http.Response, dst any) error {
	if err := checkResponse(resp); err != nil {
		return err
	}

	defer resp.Body.Close()

	if dst == nil {
		_, err := io.Copy(io.Discard, resp.Body)
		return err
	}

	if resp.StatusCode == http.StatusNoContent {
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}

func closeResponse(resp *http.Response) error {
	if err := checkResponse(resp); err != nil {
		return err
	}

	_, readErr := io.Copy(io.Discard, resp.Body)
	closeErr := resp.Body.Close()

	return errors.Join(readErr, closeErr)
}
