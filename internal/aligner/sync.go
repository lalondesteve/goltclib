package aligner

// sync.go provides confidence-based sync word detection.
//
// NOTE: This module is not currently integrated into the decoder pipeline.
// FrameAligner uses direct pattern matching for better performance.
// Retained for future use where confidence-weighted sync detection is needed.

// SyncDetector provides confidence-based sync word detection.
// Note: Currently defined but not integrated into FrameAligner.
// FrameAligner uses direct pattern matching for better performance.
// Reserved for future use where confidence metrics are needed.
type SyncDetector struct {
	confidence    float64
	matches       int
	consecutive   int
	bestOffset    int
	minConfidence float64
}

// NewSyncDetector creates a SyncDetector with default thresholds.
func NewSyncDetector() *SyncDetector {
	return &SyncDetector{
		confidence:    0.0,
		matches:       0,
		consecutive:   0,
		bestOffset:    -1,
		minConfidence: 0.8,
	}
}

// FindSyncWithConfidence locates the best sync position and returns confidence.
func (s *SyncDetector) FindSyncWithConfidence(bits []int) (int, bool, float64) {
	if len(bits) < 80 {
		return -1, false, 0.0
	}

	s.reset()

	for offset := 0; offset <= len(bits)-80; offset++ {
		score := s.calculateSyncScore(bits, offset)

		if score > s.confidence {
			s.confidence = score
			s.bestOffset = offset

			if score >= s.minConfidence {
				s.consecutive++
			}
		} else {
			s.consecutive = 0
		}
	}

	if s.bestOffset >= 0 && s.confidence >= s.minConfidence {
		return s.bestOffset, true, s.confidence
	}

	return -1, false, s.confidence
}

func (s *SyncDetector) calculateSyncScore(bits []int, offset int) float64 {
	matches := 0

	syncPattern := []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1}

	for i := 0; i < len(syncPattern); i++ {
		if offset+i >= len(bits) {
			break
		}
		if bits[offset+i] == syncPattern[i] {
			matches++
		}
	}

	return float64(matches) / float64(len(syncPattern))
}

// FindPartialSync searches for the best approximate sync word match
// and returns the corresponding 80-bit frame if confidence exceeds 50%.
func (s *SyncDetector) FindPartialSync(bits []int) []int {
	if len(bits) < 80 {
		return nil
	}

	bestScore := 0.0
	bestOffset := 0

	for offset := 0; offset < 80; offset++ {
		score := s.calculateSyncScore(bits, offset)
		if score > bestScore {
			bestScore = score
			bestOffset = offset
		}
	}

	if bestScore > 0.5 {
		if bestOffset+80 <= len(bits) {
			return bits[bestOffset : bestOffset+80]
		}
	}

	return nil
}

func (s *SyncDetector) reset() {
	s.confidence = 0.0
	s.matches = 0
	s.consecutive = 0
	s.bestOffset = -1
}

// Confidence returns the confidence score from the last sync detection.
func (s *SyncDetector) Confidence() float64 {
	return s.confidence
}

// IsLocked reports whether the detector has seen consecutive sync matches.
func (s *SyncDetector) IsLocked() bool {
	return s.consecutive >= 3
}
