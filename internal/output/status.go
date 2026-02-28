package output

// status.go provides signal and output state types for display integration.
//
// NOTE: OutputState and SignalIndicator are not currently used by the decoder
// or CLI. Retained for future GUI or dashboard integration.

import (
	"goltclib/internal/ltc"
	"goltclib/internal/signal"
)

// SignalIndicator summarizes signal strength for display.
type SignalIndicator struct {
	Level  float32
	Status ltc.SignalLevel
}

// Bar returns a text bar for the signal level.
func (s *SignalIndicator) Bar() string {
	return signal.LevelBar(s.Status)
}

// String returns a short label for the signal level.
func (s SignalIndicator) String() string {
	return signal.LevelShortString(s.Status)
}

// OutputState tracks current and last-valid timecode state.
type OutputState struct {
	Current     ltc.Timecode
	LastValid   ltc.Timecode
	HasSignal   bool
	SignalValid bool
}

// Display returns the display string for the output state.
func (o *OutputState) Display() string {
	if !o.SignalValid {
		return "--:--:--:--"
	}
	return o.LastValid.String()
}

// NewOutputState constructs a new OutputState.
func NewOutputState() *OutputState {
	return &OutputState{}
}
