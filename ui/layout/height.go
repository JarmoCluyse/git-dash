package layout

import (
	"errors"
	"strings"

	"github.com/jarmocluyse/git-dash/ui/size"
)

// HeightCalculator provides clean, testable height calculation functions
type HeightCalculator struct {
	minTerminalHeight int
	defaultHeight     int
	sizeService       size.Service
}

// NewHeightCalculator creates a new height calculator with sensible defaults
func NewHeightCalculator(sizeService size.Service) *HeightCalculator {
	return &HeightCalculator{
		minTerminalHeight: 10,
		defaultHeight:     40,
		sizeService:       sizeService,
	}
}

// ValidateTerminalHeight ensures the terminal height is usable
func (h *HeightCalculator) ValidateTerminalHeight(height int) (int, error) {
	if height <= 0 {
		return h.defaultHeight, errors.New("invalid height: must be positive")
	}
	if height < h.minTerminalHeight {
		return h.minTerminalHeight, errors.New("height too small, using minimum")
	}
	return height, nil
}

// CalculateContentAreaHeight calculates available space for content using size service
func (h *HeightCalculator) CalculateContentAreaHeight(reservedLines int) (int, error) {
	totalHeight := h.sizeService.GetHeight()
	validHeight, err := h.ValidateTerminalHeight(totalHeight)
	// Use the validated height even if there was an error (it's been corrected)

	contentHeight := validHeight - reservedLines
	if contentHeight < 1 {
		return 1, errors.New("content area too small")
	}
	return contentHeight, err
}

// CountContentLines counts actual lines in content, handling ANSI escapes
func (h *HeightCalculator) CountContentLines(content string) int {
	if content == "" {
		return 0
	}

	// Split by newlines
	lines := strings.Split(content, "\n")

	// TODO: Handle ANSI escape sequences that might affect line counting
	// For now, return simple line count
	return len(lines)
}
