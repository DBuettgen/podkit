package jsonstream

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
)

type testEvent struct {
	Status   string `json:"status"`
	Progress int    `json:"progress"`
}

func TestDecoder(t *testing.T) {
	src := strings.NewReader(`
		{"status":"pulling","progress":0}
		{"status":"downloading","progress":50}
		{"status":"complete","progress":100}
	`)

	decoder := NewDecoder[testEvent](src)

	want := []testEvent{
		{
			Status:   "pulling",
			Progress: 0,
		},
		{
			Status:   "downloading",
			Progress: 50,
		},
		{
			Status:   "complete",
			Progress: 100,
		},
	}

	for i, expected := range want {
		got, err := decoder.Decode()
		if err != nil {
			t.Fatal(err)
		}

		if got != expected {
			t.Errorf(
				"event %d = %+v, want %+v",
				i,
				got,
				expected,
			)
		}
	}

	_, err := decoder.Decode()

	if !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want io.EOF", err)
	}
}

func TestDecoderEmptyStream(t *testing.T) {
	decoder := NewDecoder[testEvent](
		strings.NewReader(""),
	)

	got, err := decoder.Decode()

	if !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want io.EOF", err)
	}

	if got != (testEvent{}) {
		t.Errorf("expected zero value, got %+v", got)
	}
}

func TestDecoderWhitespace(t *testing.T) {
	decoder := NewDecoder[testEvent](
		strings.NewReader(" \n\t\r "),
	)

	_, err := decoder.Decode()

	if !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want io.EOF", err)
	}
}

func TestDecoderAdjacentValues(t *testing.T) {
	decoder := NewDecoder[testEvent](
		strings.NewReader(
			`{"status":"first"}{"status":"second"}`,
		),
	)

	first, err := decoder.Decode()
	if err != nil {
		t.Fatal(err)
	}

	second, err := decoder.Decode()
	if err != nil {
		t.Fatal(err)
	}

	if first.Status != "first" {
		t.Errorf("status = %q, want first", first.Status)
	}

	if second.Status != "second" {
		t.Errorf("status = %q, want second", second.Status)
	}
}

func TestDecoderMultilineJSON(t *testing.T) {
	decoder := NewDecoder[testEvent](
		strings.NewReader(`{
			"status": "downloading",
			"progress": 50
		}`),
	)

	got, err := decoder.Decode()
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != "downloading" || got.Progress != 50 {
		t.Errorf("unexpected event: %+v", got)
	}
}

func TestDecoderInvalidJSON(t *testing.T) {
	decoder := NewDecoder[testEvent](
		strings.NewReader(`invalid json`),
	)

	got, err := decoder.Decode()

	var syntaxErr *json.SyntaxError

	if !errors.As(err, &syntaxErr) {
		t.Errorf("error = %v, want json.SyntaxError", err)
	}

	if got != (testEvent{}) {
		t.Errorf("expected zero value, got %+v", got)
	}
}

func TestDecoderTruncatedJSON(t *testing.T) {
	decoder := NewDecoder[testEvent](
		strings.NewReader(`{"status":`),
	)

	_, err := decoder.Decode()

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error = %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestDecoderTypeMismatch(t *testing.T) {
	decoder := NewDecoder[testEvent](
		strings.NewReader(`{
			"status":"downloading",
			"progress":"invalid"
		}`),
	)

	got, err := decoder.Decode()

	var typeErr *json.UnmarshalTypeError

	if !errors.As(err, &typeErr) {
		t.Errorf(
			"error = %v, want json.UnmarshalTypeError",
			err,
		)
	}

	if got != (testEvent{}) {
		t.Errorf("expected zero value, got %+v", got)
	}
}

func TestDecoderUnknownFields(t *testing.T) {
	decoder := NewDecoder[testEvent](
		strings.NewReader(`{
			"status":"complete",
			"progress":100,
			"future_field":true
		}`),
	)

	got, err := decoder.Decode()
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != "complete" || got.Progress != 100 {
		t.Errorf("unexpected event: %+v", got)
	}
}

func TestDecoderLargeValue(t *testing.T) {
	payload := strings.Repeat("x", 1024*1024)

	data, err := json.Marshal(testEvent{
		Status: payload,
	})
	if err != nil {
		t.Fatal(err)
	}

	decoder := NewDecoder[testEvent](
		strings.NewReader(string(data)),
	)

	got, err := decoder.Decode()
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != payload {
		t.Error("unexpected payload")
	}
}

func TestDecoderPrimitive(t *testing.T) {
	decoder := NewDecoder[int](
		strings.NewReader("1 2 3"),
	)

	for _, want := range []int{1, 2, 3} {
		got, err := decoder.Decode()
		if err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Errorf("value = %d, want %d", got, want)
		}
	}
}

type failingReader struct {
	err error
}

func (r failingReader) Read([]byte) (int, error) {
	return 0, r.err
}

func TestDecoderReaderError(t *testing.T) {
	want := errors.New("read failed")

	decoder := NewDecoder[testEvent](
		failingReader{err: want},
	)

	_, err := decoder.Decode()

	if !errors.Is(err, want) {
		t.Errorf("error = %v, want %v", err, want)
	}
}

func TestDecoderIncremental(t *testing.T) {
	reader, writer := io.Pipe()

	defer reader.Close()
	defer writer.Close()

	done := make(chan error, 1)

	go func() {
		_, err := io.WriteString(
			writer,
			"{\"status\":\"running\"}\n",
		)

		done <- err
	}()

	decoder := NewDecoder[testEvent](reader)

	got, err := decoder.Decode()
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != "running" {
		t.Errorf("status = %q, want running", got.Status)
	}

	if err := <-done; err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = decoder.Decode()

	if !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want io.EOF", err)
	}
}
