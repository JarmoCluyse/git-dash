package size

// Service provides terminal size information and management.
type Service interface {
	GetWidth() int
	GetHeight() int
	GetContentWidth() int
	GetContentHeight() int
	UpdateSize(width, height int)
}

// service implements the Service interface.
type service struct {
	width  int
	height int
}

// NewService creates a new size service with default dimensions.
func NewService() Service {
	return &service{
		width:  80, // Default terminal width
		height: 24, // Default terminal height
	}
}

// GetWidth returns the current terminal width.
func (s *service) GetWidth() int {
	return s.width
}

// GetHeight returns the current terminal height.
func (s *service) GetHeight() int {
	return s.height
}

// GetContentWidth returns the usable content width (with padding considerations).
func (s *service) GetContentWidth() int {
	if s.width < 4 {
		return s.width
	}
	return s.width - 2 // Account for typical padding
}

// GetContentHeight returns the usable content height (with header/footer considerations).
func (s *service) GetContentHeight() int {
	if s.height < 6 {
		return s.height
	}
	return s.height - 4 // Account for header and help lines
}

// UpdateSize updates the terminal dimensions.
func (s *service) UpdateSize(width, height int) {
	if width > 0 {
		s.width = width
	}
	if height > 0 {
		s.height = height
	}
}
