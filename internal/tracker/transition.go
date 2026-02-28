package tracker

import "goltclib/internal/signal"

// BitEvent represents a decoded Manchester bit with timing metadata.
type BitEvent struct {
	BitValue    int
	SampleStart uint64
	SampleEnd   uint64
	Transitions int
	Confidence  float64
}

// TransitionTracker accumulates transitions and emits bit events.
type TransitionTracker struct {
	sampleRate   int
	frameRate    float64
	transitions  []signal.Transition
	lastPosition uint64
	state        TrackerState
	clock        *BitClock
}

// TrackerState describes the bit tracking state.
type TrackerState int

const (
	// StateSearching indicates the tracker is searching for sync.
	StateSearching TrackerState = iota // Looking for initial sync
	// StateTracking indicates transitions are being tracked.
	StateTracking // Found transitions, accumulating
	// StateLocked indicates a stable bit clock has been achieved.
	StateLocked // Stable bit clock achieved
)

// Note: State machine defined but not actively used in current implementation.
// Reserved for future enhancements (e.g., signal quality metrics, adaptive thresholding).

// SpeedInfo reports the measured playback speed.
type SpeedInfo struct {
	NominalSpeed float64
	ActualSpeed  float64
	IsValid      bool
}

// TransitionTrackerInterface defines transition tracking behavior.
type TransitionTrackerInterface interface {
	AddTransition(signal.Transition)
	GetBitEvents() []BitEvent
	DetectFrameRate([]BitEvent) float64
	GetSpeed() SpeedInfo
	Reset()
}

// NewTransitionTracker constructs a TransitionTracker.
func NewTransitionTracker(sampleRate int, frameRate float64) *TransitionTracker {
	return &TransitionTracker{
		sampleRate:  sampleRate,
		frameRate:   frameRate,
		transitions: make([]signal.Transition, 0),
		state:       StateSearching,
		clock:       NewBitClock(sampleRate, frameRate),
	}
}

// AddTransition appends a new transition for processing.
func (t *TransitionTracker) AddTransition(trans signal.Transition) {
	t.transitions = append(t.transitions, trans)
	t.lastPosition = trans.SamplePosition
}

// GetBitEvents returns decoded bit events from the current transitions.
func (t *TransitionTracker) GetBitEvents() []BitEvent {
	bitEvents := t.clock.ProcessTransitions(t.transitions)
	t.transitions = t.transitions[:0]
	return bitEvents
}

// DetectFrameRate returns the current frame rate.
func (t *TransitionTracker) DetectFrameRate(bitEvents []BitEvent) float64 {
	// Disable auto frame rate detection from bit timing - it's too unreliable
	// Frame rate will be determined by the timecode parser based on frame numbers
	return t.frameRate
}

// GetSpeed computes the playback speed ratio from observed transition spacing.
func (t *TransitionTracker) GetSpeed() SpeedInfo {
	if len(t.transitions) < 2 {
		return SpeedInfo{IsValid: false}
	}

	firstPeriod := t.transitions[1].SamplePosition - t.transitions[0].SamplePosition
	expectedPeriod := float64(t.sampleRate) / (80.0 * t.frameRate)

	if firstPeriod == 0 {
		return SpeedInfo{IsValid: false}
	}

	actualSpeed := expectedPeriod / float64(firstPeriod)

	return SpeedInfo{
		NominalSpeed: 1.0,
		ActualSpeed:  actualSpeed,
		IsValid:      true,
	}
}

// Reset clears the tracker state.
func (t *TransitionTracker) Reset() {
	t.transitions = t.transitions[:0]
	t.lastPosition = 0
	t.state = StateSearching
	t.clock.Reset()
}

// State returns the current tracker state.
func (t *TransitionTracker) State() TrackerState {
	return t.state
}

// SetFrameRate updates the tracker frame rate and clock.
func (t *TransitionTracker) SetFrameRate(fps float64) {
	t.frameRate = fps
	if t.clock != nil {
		t.clock.SetFrameRate(fps)
	}
}
