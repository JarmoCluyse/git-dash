package project

// StatusType represents the overall status category for display
type StatusType int

const (
	// StatusClean means no changes, no unpushed commits
	StatusClean StatusType = iota
	// StatusDirty means there are uncommitted changes
	StatusDirty
	// StatusAhead means there are unpushed commits
	StatusAhead
	// StatusConflict means there are merge conflicts
	StatusConflict
	// StatusError means there was an error getting status
	StatusError
)

// String returns the string representation of the status type
func (s StatusType) String() string {
	switch s {
	case StatusClean:
		return "clean"
	case StatusDirty:
		return "dirty"
	case StatusAhead:
		return "ahead"
	case StatusConflict:
		return "conflict"
	case StatusError:
		return "error"
	default:
		return "unknown"
	}
}
