package tracker

// framerate.go provides sample-timing-based frame rate detection.
//
// NOTE: FrameRateDetector is not currently used in the decoder pipeline.
// Frame rate is determined by the parser based on frame number observation
// and the optional FrameRate config field. Retained for potential future
// use in adaptive bit clock tuning.

import (
	"goltclib/internal/ltc"
	"math"
)

// FrameRateDetector estimates frame rate from observed sample spacing.
type FrameRateDetector struct {
	sampleRate int
	frameRates []float64
	history    []float64
	windowSize int
}

// StandardFrameRates lists supported LTC frame rates.
var StandardFrameRates = []float64{ltc.FrameRate24, ltc.FrameRate25, ltc.FrameRate2997, ltc.FrameRate30}

// NewFrameRateDetector creates a detector for the given sample rate.
func NewFrameRateDetector(sampleRate int) *FrameRateDetector {
	return &FrameRateDetector{
		sampleRate: sampleRate,
		frameRates: StandardFrameRates,
		history:    make([]float64, 0),
		windowSize: 5,
	}
}

// AddSample records a samples-per-frame observation.
func (frd *FrameRateDetector) AddSample(samplesPerFrame float64) {
	if samplesPerFrame <= 0 {
		return
	}

	detectedFPS := float64(frd.sampleRate) / samplesPerFrame
	frd.history = append(frd.history, detectedFPS)

	if len(frd.history) > frd.windowSize {
		frd.history = frd.history[1:]
	}
}

// Detect returns the closest standard frame rate for the current history.
func (frd *FrameRateDetector) Detect() float64 {
	if len(frd.history) == 0 {
		return ltc.FrameRate30
	}

	var sum float64
	for _, fps := range frd.history {
		sum += fps
	}
	averageFPS := sum / float64(len(frd.history))

	return findClosestFrameRate(averageFPS, frd.frameRates)
}

func findClosestFrameRate(fps float64, rates []float64) float64 {
	closest := rates[0]
	minDiff := math.Abs(fps - closest)

	for _, r := range rates {
		diff := math.Abs(fps - r)
		if diff < minDiff {
			minDiff = diff
			closest = r
		}
	}

	return closest
}

// Reset clears the frame rate detection history.
func (frd *FrameRateDetector) Reset() {
	frd.history = frd.history[:0]
}

// SetWindowSize updates the moving average window size.
func (frd *FrameRateDetector) SetWindowSize(size int) {
	if size > 0 {
		frd.windowSize = size
		if len(frd.history) > size {
			frd.history = frd.history[len(frd.history)-size:]
		}
	}
}

// CalculateBitPeriod returns the nominal bit period in samples.
func CalculateBitPeriod(sampleRate int, frameRate float64) uint64 {
	return uint64(float64(sampleRate) / (80.0 * frameRate))
}

// CalculateSamplesPerFrame returns samples per LTC frame.
func CalculateSamplesPerFrame(sampleRate int, frameRate float64) float64 {
	return float64(sampleRate) / frameRate
}
