package types

// ViewState represents the different view states in the application.
type ViewState int

const (
	ListView ViewState = iota
	SettingsView
	DetailsView
	ActionConfigView
	HelpModal
)

// String returns the string representation of the view state.
func (v ViewState) String() string {
	switch v {
	case ListView:
		return "ListView"
	case SettingsView:
		return "SettingsView"
	case DetailsView:
		return "DetailsView"
	case ActionConfigView:
		return "ActionConfigView"
	case HelpModal:
		return "HelpModal"
	default:
		return "Unknown"
	}
}
