package image

// PruneReport describes an individual resource affected by pruning.
type PruneReport struct {
	ID    string `json:"Id"`
	Size  uint64 `json:"Size"`
	Error string `json:"Err,omitempty"`
}
