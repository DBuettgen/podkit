package image

// PullStatus represents the state of an image pull operation.
type PullStatus string

const (
	PullStatusPulling PullStatus = "pulling"
	PullStatusSuccess PullStatus = "success"
	PullStatusError   PullStatus = "error"
)

// PullProgressStatus represents the state of an individual pull component.
type PullProgressStatus string

const (
	PullProgressStatusPulling PullProgressStatus = "pulling"
	PullProgressStatusSuccess PullProgressStatus = "success"
	PullProgressStatusSkipped PullProgressStatus = "skipped"
)

// PullReport contains a progress update or result from an image pull.
type PullReport struct {
	Status   PullStatus    `json:"status,omitempty"`
	Stream   string        `json:"stream,omitempty"`
	Error    string        `json:"error,omitempty"`
	Images   []string      `json:"images,omitempty"`
	ID       string        `json:"id,omitempty"`
	Progress *PullProgress `json:"pullProgress,omitempty"`
}

// PullProgress contains transfer information for an individual pull component.
type PullProgress struct {
	Status PullProgressStatus `json:"status,omitempty"`

	// Current is the number of bytes transferred.
	Current uint64 `json:"current,omitempty"`

	// Total is the component size in bytes, or -1 if unknown.
	Total int64 `json:"total,omitempty"`

	// ProgressComponentID identifies the component being transferred.
	ProgressComponentID string `json:"progressComponentID,omitempty"`
}
