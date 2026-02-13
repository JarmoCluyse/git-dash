package git

import (
	"testing"
)

func TestParseBooleanOutput(t *testing.T) {
	exec := &CommandExecutor{}

	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"lowercase true", "true", true},
		{"uppercase TRUE", "TRUE", true},
		{"with whitespace", "  true  \n", true},
		{"false", "false", false},
		{"empty", "", false},
		{"invalid", "not-a-bool", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := exec.parseBooleanOutput(tt.input)
			if result != tt.expected {
				t.Errorf("parseBooleanOutput(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParseWorktreeOutput(t *testing.T) {
	exec := &CommandExecutor{}

	tests := []struct {
		name     string
		input    string
		expected []WorktreeInfo
	}{
		{
			name: "single worktree",
			input: `worktree /path/to/repo
HEAD abc123
branch refs/heads/main

`,
			expected: []WorktreeInfo{
				{Path: "/path/to/repo", Branch: "main", IsMain: false},
			},
		},
		{
			name: "multiple worktrees",
			input: `worktree /path/to/main
HEAD abc123
branch refs/heads/main

worktree /path/to/feature
HEAD def456
branch refs/heads/feature-x

`,
			expected: []WorktreeInfo{
				{Path: "/path/to/main", Branch: "main", IsMain: false},
				{Path: "/path/to/feature", Branch: "feature-x", IsMain: false},
			},
		},
		{
			name: "bare repo",
			input: `worktree /path/to/repo.git
bare

`,
			expected: []WorktreeInfo{
				{Path: "/path/to/repo.git", Branch: "", IsMain: true},
			},
		},
		{
			name:     "empty output",
			input:    "",
			expected: []WorktreeInfo{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := exec.parseWorktreeOutput(tt.input)

			if len(result) != len(tt.expected) {
				t.Fatalf("got %d worktrees, want %d", len(result), len(tt.expected))
			}

			for i, wt := range result {
				if wt.Path != tt.expected[i].Path {
					t.Errorf("worktree[%d].Path = %q, want %q", i, wt.Path, tt.expected[i].Path)
				}
				if wt.Branch != tt.expected[i].Branch {
					t.Errorf("worktree[%d].Branch = %q, want %q", i, wt.Branch, tt.expected[i].Branch)
				}
				if wt.IsMain != tt.expected[i].IsMain {
					t.Errorf("worktree[%d].IsMain = %v, want %v", i, wt.IsMain, tt.expected[i].IsMain)
				}
			}
		})
	}
}

func TestParseStatusOutput(t *testing.T) {
	exec := &CommandExecutor{}

	tests := []struct {
		name     string
		input    string
		expected Status
	}{
		{
			name:     "clean repo",
			input:    "# branch.oid abc123\n# branch.head main\n",
			expected: Status{},
		},
		{
			name: "modified files",
			input: `# branch.oid abc123
# branch.head main
1 .M N... 100644 100644 100644 abc123 def456 file1.txt
1 .M N... 100644 100644 100644 abc123 def456 file2.txt
`,
			expected: Status{Modified: 2},
		},
		{
			name: "staged files",
			input: `# branch.oid abc123
1 M. N... 100644 100644 100644 abc123 def456 file1.txt
`,
			expected: Status{Staged: 1},
		},
		{
			name: "untracked files",
			input: `# branch.oid abc123
? untracked1.txt
? untracked2.txt
`,
			expected: Status{Untracked: 2},
		},
		{
			name: "conflicts",
			input: `# branch.oid abc123
u UU N... 100644 100644 100644 abc123 def456 conflicted.txt
`,
			expected: Status{Conflicts: 1},
		},
		{
			name: "mixed status",
			input: `# branch.oid abc123
1 M. N... 100644 100644 100644 abc123 def456 staged.txt
1 .M N... 100644 100644 100644 abc123 def456 modified.txt
? untracked.txt
`,
			expected: Status{Staged: 1, Modified: 1, Untracked: 1},
		},
		{
			name:     "empty output",
			input:    "",
			expected: Status{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := &Status{}
			exec.parseStatusOutput(tt.input, status)

			if status.Modified != tt.expected.Modified {
				t.Errorf("Modified = %d, want %d", status.Modified, tt.expected.Modified)
			}
			if status.Staged != tt.expected.Staged {
				t.Errorf("Staged = %d, want %d", status.Staged, tt.expected.Staged)
			}
			if status.Untracked != tt.expected.Untracked {
				t.Errorf("Untracked = %d, want %d", status.Untracked, tt.expected.Untracked)
			}
			if status.Conflicts != tt.expected.Conflicts {
				t.Errorf("Conflicts = %d, want %d", status.Conflicts, tt.expected.Conflicts)
			}
		})
	}
}

func TestParseAheadBehind(t *testing.T) {
	exec := &CommandExecutor{}

	tests := []struct {
		name     string
		input    string
		expected Status
	}{
		{
			name:     "5 behind, 3 ahead",
			input:    "5\t3",
			expected: Status{Behind: 5, Unpushed: 3},
		},
		{
			name:     "0 behind, 10 ahead",
			input:    "0\t10",
			expected: Status{Behind: 0, Unpushed: 10},
		},
		{
			name:     "up to date",
			input:    "0\t0",
			expected: Status{Behind: 0, Unpushed: 0},
		},
		{
			name:     "empty output",
			input:    "",
			expected: Status{},
		},
		{
			name:     "invalid format",
			input:    "invalid",
			expected: Status{},
		},
		{
			name:     "with whitespace",
			input:    "  2\t5  \n",
			expected: Status{Behind: 2, Unpushed: 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := &Status{}
			exec.parseAheadBehind(tt.input, status)

			if status.Behind != tt.expected.Behind {
				t.Errorf("Behind = %d, want %d", status.Behind, tt.expected.Behind)
			}
			if status.Unpushed != tt.expected.Unpushed {
				t.Errorf("Unpushed = %d, want %d", status.Unpushed, tt.expected.Unpushed)
			}
		})
	}
}

func TestStatusMethods(t *testing.T) {
	tests := []struct {
		name            string
		status          Status
		expectClean     bool
		expectChanges   bool
		expectConflicts bool
		expectAhead     bool
		expectBehind    bool
	}{
		{
			name:            "clean status",
			status:          Status{},
			expectClean:     true,
			expectChanges:   false,
			expectConflicts: false,
			expectAhead:     false,
			expectBehind:    false,
		},
		{
			name:            "with modifications",
			status:          Status{Modified: 2},
			expectClean:     false,
			expectChanges:   true,
			expectConflicts: false,
			expectAhead:     false,
			expectBehind:    false,
		},
		{
			name:            "with conflicts",
			status:          Status{Conflicts: 1},
			expectClean:     false,
			expectChanges:   false,
			expectConflicts: true,
			expectAhead:     false,
			expectBehind:    false,
		},
		{
			name:            "ahead of remote",
			status:          Status{Unpushed: 5},
			expectClean:     false,
			expectChanges:   false,
			expectConflicts: false,
			expectAhead:     true,
			expectBehind:    false,
		},
		{
			name:            "behind remote",
			status:          Status{Behind: 3},
			expectClean:     true, // Clean in terms of local changes
			expectChanges:   false,
			expectConflicts: false,
			expectAhead:     false,
			expectBehind:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.status.IsClean() != tt.expectClean {
				t.Errorf("IsClean() = %v, want %v", tt.status.IsClean(), tt.expectClean)
			}
			if tt.status.HasChanges() != tt.expectChanges {
				t.Errorf("HasChanges() = %v, want %v", tt.status.HasChanges(), tt.expectChanges)
			}
			if tt.status.HasConflicts() != tt.expectConflicts {
				t.Errorf("HasConflicts() = %v, want %v", tt.status.HasConflicts(), tt.expectConflicts)
			}
			if tt.status.IsAhead() != tt.expectAhead {
				t.Errorf("IsAhead() = %v, want %v", tt.status.IsAhead(), tt.expectAhead)
			}
			if tt.status.IsBehind() != tt.expectBehind {
				t.Errorf("IsBehind() = %v, want %v", tt.status.IsBehind(), tt.expectBehind)
			}
		})
	}
}
