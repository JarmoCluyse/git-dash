package project

import (
	"testing"

	"github.com/jarmocluyse/git-dash/internal/git"
)

func TestGetStatusType(t *testing.T) {
	tests := []struct {
		name     string
		repo     Repository
		expected StatusType
	}{
		{
			name:     "error takes priority",
			repo:     Repository{Error: &testError{"test error"}},
			expected: StatusError,
		},
		{
			name:     "bare repo is clean",
			repo:     Repository{IsBare: true},
			expected: StatusClean,
		},
		{
			name:     "conflicts take priority",
			repo:     Repository{Status: &git.Status{Conflicts: 1, Modified: 2, Unpushed: 3}},
			expected: StatusConflict,
		},
		{
			name:     "changes mean dirty",
			repo:     Repository{Status: &git.Status{Modified: 2}},
			expected: StatusDirty,
		},
		{
			name:     "unpushed means ahead",
			repo:     Repository{Status: &git.Status{Unpushed: 5}},
			expected: StatusAhead,
		},
		{
			name:     "clean status",
			repo:     Repository{Status: &git.Status{}},
			expected: StatusClean,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.repo.GetStatusType()
			if result != tt.expected {
				t.Errorf("GetStatusType() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestFormatStatusCounts(t *testing.T) {
	tests := []struct {
		name     string
		status   *git.Status
		expected string
	}{
		{
			name:     "nil status",
			status:   nil,
			expected: "",
		},
		{
			name:     "clean status",
			status:   &git.Status{},
			expected: "",
		},
		{
			name:     "only modified",
			status:   &git.Status{Modified: 3},
			expected: "3",
		},
		{
			name:     "modified and staged",
			status:   &git.Status{Modified: 2, Staged: 1},
			expected: "3",
		},
		{
			name:     "with untracked",
			status:   &git.Status{Modified: 3, Untracked: 2},
			expected: "3 2",
		},
		{
			name:     "with unpushed",
			status:   &git.Status{Modified: 3, Unpushed: 5},
			expected: "3 5",
		},
		{
			name:     "with behind",
			status:   &git.Status{Unpushed: 5, Behind: 2},
			expected: "5 2",
		},
		{
			name:     "with conflicts",
			status:   &git.Status{Conflicts: 1, Modified: 3},
			expected: "1 3",
		},
		{
			name:     "all types",
			status:   &git.Status{Conflicts: 1, Modified: 2, Untracked: 3, Unpushed: 5, Behind: 1},
			expected: "1 2 3 5 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatStatusCounts(tt.status)
			if result != tt.expected {
				t.Errorf("formatStatusCounts() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestGetIconForStatusType(t *testing.T) {
	tests := []struct {
		statusType StatusType
		expected   string
	}{
		{StatusClean, ""},
		{StatusDirty, ""},
		{StatusAhead, ""},
		{StatusConflict, ""},
		{StatusError, ""},
	}

	for _, tt := range tests {
		t.Run(tt.statusType.String(), func(t *testing.T) {
			result := getIconForStatusType(tt.statusType)
			if result != tt.expected {
				t.Errorf("getIconForStatusType(%v) = %q, want %q", tt.statusType, result, tt.expected)
			}
		})
	}
}

// testError is a simple error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
