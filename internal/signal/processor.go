package signal

// SignalProcessor converts audio samples into thresholded transitions.
type SignalProcessor struct {
	positiveThreshold float32
	negativeThreshold float32
	lastState         int
	sampleRate        int
}

// Transition describes a zero-crossing event in the signal.
type Transition struct {
	SamplePosition uint64
	Direction      int
}

const (
	// DefaultPositiveThreshold is the default positive threshold for detection.
	DefaultPositiveThreshold float32 = 0.1
	// DefaultNegativeThreshold is the default negative threshold for detection.
	DefaultNegativeThreshold float32 = -0.1
)

// NewSignalProcessor creates a SignalProcessor for the given sample rate.
func NewSignalProcessor(sampleRate int) *SignalProcessor {
	return &SignalProcessor{
		positiveThreshold: DefaultPositiveThreshold,
		negativeThreshold: DefaultNegativeThreshold,
		lastState:         0,
		sampleRate:        sampleRate,
	}
}

// Process converts samples into transition events.
func (s *SignalProcessor) Process(samples []float32, startSample uint64) []Transition {
	transitions := make([]Transition, 0, len(samples)/20)

	for i, sample := range samples {
		currentState := s.determineState(sample)

		if currentState != s.lastState {
			transitions = append(transitions, Transition{
				SamplePosition: startSample + uint64(i),
				Direction:      currentState - s.lastState,
			})
			s.lastState = currentState
		}
	}

	return transitions
}

func (s *SignalProcessor) determineState(sample float32) int {
	if sample > s.positiveThreshold {
		return 1
	}
	if sample < s.negativeThreshold {
		return 0
	}
	return s.lastState
}

// SetThresholds updates the positive and negative detection thresholds.
func (s *SignalProcessor) SetThresholds(positive, negative float32) {
	s.positiveThreshold = positive
	s.negativeThreshold = negative
}

// Reset clears the current threshold state.
func (s *SignalProcessor) Reset() {
	s.lastState = 0
}

// SampleRate returns the configured sample rate.
func (s *SignalProcessor) SampleRate() int {
	return s.sampleRate
}
