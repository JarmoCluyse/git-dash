package layout

import (
	"strings"
	"testing"

	"github.com/jarmocluyse/git-dash/ui/size"
)

func TestHeightCalculator_ValidateTerminalHeight(t *testing.T) {
	sizeService := size.NewService()
	calc := NewHeightCalculator(sizeService)

	tests := []struct {
		name           string
		input          int
		expectedHeight int
		expectError    bool
	}{
		{"valid height", 50, 50, false},
		{"zero height", 0, 40, true},
		{"negative height", -5, 40, true},
		{"too small height", 5, 10, true},
		{"minimum height", 10, 10, false},
		{"large height", 200, 200, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.ValidateTerminalHeight(tt.input)

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if result != tt.expectedHeight {
				t.Errorf("expected height %d, got %d", tt.expectedHeight, result)
			}
		})
	}
}

func TestHeightCalculator_CalculateContentAreaHeight(t *testing.T) {
	tests := []struct {
		name           string
		terminalHeight int
		reservedLines  int
		expected       int
		expectError    bool
	}{
		{"normal case", 30, 5, 25, false},
		{"minimal space", 10, 8, 2, false},
		{"too small result", 5, 6, 4, false},       // Uses minimum height (10) - 6 = 4
		{"size service default", 24, 5, 19, false}, // Uses size service default (24) - 5 = 19
		{"negative reserved", 20, -2, 22, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sizeService := size.NewService()
			if tt.terminalHeight != 24 { // Only update if different from default
				sizeService.UpdateSize(80, tt.terminalHeight)
			}
			calc := NewHeightCalculator(sizeService)

			result, err := calc.CalculateContentAreaHeight(tt.reservedLines)

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if result != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestHeightCalculator_CountContentLines(t *testing.T) {
	sizeService := size.NewService()
	calc := NewHeightCalculator(sizeService)

	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{"empty content", "", 0},
		{"single line", "hello", 1},
		{"multiple lines", "line1\nline2\nline3", 3},
		{"trailing newline", "line1\nline2\n", 3},
		{"multiple newlines", "line1\n\n\nline2", 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.CountContentLines(tt.content)
			if result != tt.expected {
				t.Errorf("expected %d lines, got %d", tt.expected, result)
			}
		})
	}
}

// Benchmark tests for performance
func BenchmarkCalculateContentAreaHeight(b *testing.B) {
	sizeService := size.NewService()
	sizeService.UpdateSize(80, 50)
	calc := NewHeightCalculator(sizeService)
	for i := 0; i < b.N; i++ {
		calc.CalculateContentAreaHeight(5)
	}
}

func BenchmarkCountContentLines(b *testing.B) {
	sizeService := size.NewService()
	calc := NewHeightCalculator(sizeService)
	content := strings.Repeat("line\n", 100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calc.CountContentLines(content)
	}
}
