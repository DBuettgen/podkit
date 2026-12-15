package container

import "strconv"

// ChangeKind identifies the type of a filesystem change.
type ChangeKind int

const (
	// ChangeModified indicates a modified filesystem entry.
	ChangeModified ChangeKind = iota

	// ChangeAdded indicates an added filesystem entry.
	ChangeAdded

	// ChangeDeleted indicates a deleted filesystem entry.
	ChangeDeleted
)

// String returns the human-readable change kind.
func (k ChangeKind) String() string {
	switch k {
	case ChangeModified:
		return "modified"
	case ChangeAdded:
		return "added"
	case ChangeDeleted:
		return "deleted"
	default:
		return "unknown(" + strconv.Itoa(int(k)) + ")"
	}
}

// Change describes a change to the container filesystem.
type Change struct {
	Path string     `json:"Path"`
	Kind ChangeKind `json:"Kind"`
}
