// Package header provides application header rendering functionality.
package header

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/jarmocluyse/git-dash/internal/config"
	"github.com/jarmocluyse/git-dash/internal/repomanager"
	"github.com/jarmocluyse/git-dash/internal/theme/types"
	"github.com/jarmocluyse/git-dash/ui/size"
)

// Renderer handles rendering of application headers/titles.
type Renderer struct {
	titleStyle  lipgloss.Style
	sizeService size.Service
	repomanager *repomanager.RepoManager
	config      *config.Config
}

// NewRenderer creates a new header renderer with the given theme and size service.
func NewRenderer(
	themeConfig types.Theme,
	sizeService size.Service,
	repomanager *repomanager.RepoManager,
	config *config.Config,
) *Renderer {
	return &Renderer{
		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(themeConfig.Colors.Title)).
			Background(lipgloss.Color(themeConfig.Colors.TitleBackground)).
			Padding(0, 1),
		sizeService: sizeService,
		repomanager: repomanager,
		config:      config,
	}
}

// Render renders a header with the given title text.
func (h *Renderer) RenderTitle() string {
	width := h.sizeService.GetWidth()
	title := "git-dash"
	configName := h.config.Title
	repoCount := len(h.repomanager.GetItems())

	leftContent := fmt.Sprintf("%s", title)
	var rightContent string
	if configName == "" {
		rightContent = fmt.Sprintf("(%d)", repoCount)

	} else {
		rightContent = fmt.Sprintf("%s - (%d)", configName, repoCount)

	}

	totalContentWidth := len(leftContent) + len(rightContent)
	spacing := h.sizeService.GetContentWidth() - totalContentWidth

	var content string
	if spacing < 0 {
		content = leftContent
		return h.titleStyle.Width(width).Render(content)
	}

	content = leftContent + strings.Repeat(" ", spacing) + rightContent
	return h.titleStyle.Width(width).Render(content)
}

// RenderWithCount renders a header with title on left and count on right.
func (h *Renderer) RenderSubtitle(leftInfo, rightInfo string) string {
	width := h.sizeService.GetWidth()
	totalContentWidth := len(leftInfo) + len(rightInfo)
	spacing := h.sizeService.GetContentWidth() - totalContentWidth

	var content string
	if spacing < 0 {
		content = leftInfo
		return h.titleStyle.Width(width).Render(content)
	}

	content = leftInfo + strings.Repeat(" ", spacing) + rightInfo
	return h.titleStyle.Width(width).Render(content)
}

// RenderWithSpacing renders a header with title and adds 2 newlines below.
// Returns 3 total lines: 1 for header + 2 for spacing.
func (h *Renderer) RenderSpacing(title string) string {
	return "\n"
}
