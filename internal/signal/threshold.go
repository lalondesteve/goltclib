package signal

import "math"

// ThresholdFactor is the multiplier used for peak-based thresholds.
const ThresholdFactor = 0.1

// CalculateThresholdsFromPeak derives thresholds from a peak amplitude.
func CalculateThresholdsFromPeak(peak float32) (positive, negative float32) {
	positive = peak * ThresholdFactor
	negative = -peak * ThresholdFactor
	return positive, negative
}

// CalculateThresholdsFromRMS derives thresholds from RMS amplitude.
func CalculateThresholdsFromRMS(rms float32) (positive, negative float32) {
	factor := 3.0
	positive = rms * float32(factor)
	negative = -rms * float32(factor)
	return positive, negative
}

// MinThreshold is the minimum threshold to avoid triggering on noise.
const MinThreshold = 0.01

// AutoAdjustThresholds updates thresholds based on current samples.
func (s *SignalProcessor) AutoAdjustThresholds(samples []float32) {
	peak := CalculatePeak(samples)
	if peak > MinThreshold {
		s.positiveThreshold = peak * ThresholdFactor
		s.negativeThreshold = -peak * ThresholdFactor
	} else if peak < MinThreshold/2 {
		// If signal is very weak, don't drop thresholds too low
		s.positiveThreshold = MinThreshold
		s.negativeThreshold = -MinThreshold
	}
}

// CalculatePeak returns the maximum absolute sample value.
func CalculatePeak(samples []float32) float32 {
	var peak float32
	for _, s := range samples {
		abs := s
		if abs < 0 {
			abs = -abs
		}
		if abs > peak {
			peak = abs
		}
	}
	return peak
}

// CalculateRMS returns the root-mean-square amplitude.
func CalculateRMS(samples []float32) float32 {
	if len(samples) == 0 {
		return 0
	}

	var sum float64
	for _, s := range samples {
		sum += float64(s * s)
	}
	return float32(math.Sqrt(sum / float64(len(samples))))
}

// CalculateDBFS converts amplitude to decibels relative to full scale.
func CalculateDBFS(amplitude float32) float32 {
	if amplitude <= 0 {
		return -120
	}
	return 20 * float32(math.Log10(float64(amplitude)))
}
