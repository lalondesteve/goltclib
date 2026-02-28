package decoder

// confidence.go provides bit-level confidence scoring for decoded frames.
//
// NOTE: This module is not currently integrated into the decoder pipeline.
// The decoder uses per-bit confidence from BitEvent instead. This code is
// retained for potential future use in advanced signal quality reporting.

// ConfidenceMetrics aggregates decoding confidence measurements.
type ConfidenceMetrics struct {
	TimingScore     float64
	SyncWordScore   float64
	TransitionScore float64
	OverallScore    float64
	IsValid         bool
}

const (
	// MinConfidenceThreshold is the minimum acceptable confidence.
	MinConfidenceThreshold float64 = 0.5
	// GoodConfidenceThreshold is the threshold for good confidence.
	GoodConfidenceThreshold float64 = 0.8
)

// CalculateConfidence computes confidence metrics for a decoded bitstream.
func CalculateConfidence(bits []int, sampleRate int, frameRate float64) ConfidenceMetrics {
	metrics := ConfidenceMetrics{
		IsValid: len(bits) >= 80,
	}

	if !metrics.IsValid {
		return metrics
	}

	metrics.TimingScore = calculateTimingScore(bits, sampleRate, frameRate)
	metrics.SyncWordScore = calculateSyncWordScore(bits)
	metrics.TransitionScore = calculateTransitionScore(bits)

	metrics.OverallScore = (metrics.TimingScore*0.4 + metrics.SyncWordScore*0.4 + metrics.TransitionScore*0.2)

	return metrics
}

func calculateTimingScore(bits []int, sampleRate int, frameRate float64) float64 {
	transitions := countTransitions(bits)
	expectedTransitions := 80

	if expectedTransitions == 0 {
		return 0
	}

	ratio := float64(transitions) / float64(expectedTransitions)

	if ratio > 1.0 {
		ratio = 1.0 / ratio
	}

	return ratio
}

func countTransitions(bits []int) int {
	count := 0
	for i := 1; i < len(bits); i++ {
		if bits[i] != bits[i-1] {
			count++
		}
	}
	return count
}

func calculateSyncWordScore(bits []int) float64 {
	if len(bits) < 16 {
		return 0
	}

	// LTC sync word: 0011111111111101 (16 bits, 0x3FFD)
	syncPattern := []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1}

	matches := 0
	for i := 0; i < len(syncPattern); i++ {
		if bits[i] == syncPattern[i] {
			matches++
		}
	}

	return float64(matches) / float64(len(syncPattern))
}

func calculateTransitionScore(bits []int) float64 {
	if len(bits) < 80 {
		return 0
	}

	var validBits int
	for i := 0; i < 80; i++ {
		if bits[i] == 0 || bits[i] == 1 {
			validBits++
		}
	}

	return float64(validBits) / 80.0
}

// IsGood reports whether the confidence meets the good threshold.
func (m ConfidenceMetrics) IsGood() bool {
	return m.OverallScore >= GoodConfidenceThreshold
}

// IsUsable reports whether the confidence meets the minimum threshold.
func (m ConfidenceMetrics) IsUsable() bool {
	return m.OverallScore >= MinConfidenceThreshold
}
