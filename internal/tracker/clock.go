package tracker

import (
	"goltclib/internal/signal"
	"math"
)

// BitClock converts transitions into Manchester bit events.
type BitClock struct {
	sampleRate   int
	frameRate    float64
	clockTarget  float64
	lastPosition uint64
	halfOne      bool
	initialized  bool

	bitCount int
	dropouts int

	dtHistory  []float64
	maxHistory int
}

// NewBitClock constructs a BitClock with the given sample and frame rates.
func NewBitClock(sampleRate int, frameRate float64) *BitClock {
	clockTarget := float64(sampleRate) / (80.0 * frameRate)
	return &BitClock{
		sampleRate:  sampleRate,
		frameRate:   frameRate,
		clockTarget: clockTarget,
		halfOne:     false,
		maxHistory:  16,
		dtHistory:   make([]float64, 0, 16),
	}
}

// ProcessTransitions converts transitions into bit events.
func (bc *BitClock) ProcessTransitions(transitions []signal.Transition) []BitEvent {
	if len(transitions) == 0 {
		return nil
	}

	bitEvents := make([]BitEvent, 0, len(transitions)/2)

	for _, trans := range transitions {
		if !bc.initialized {
			bc.lastPosition = trans.SamplePosition
			bc.initialized = true
			continue
		}

		dt := float64(trans.SamplePosition - bc.lastPosition)

		// Ignore noise/glitches (less than 1/3 of a cell)
		if dt < bc.clockTarget*0.33 {
			continue
		}

		bc.lastPosition = trans.SamplePosition

		// A dropout or severe speed change - be more tolerant during scrubbing
		if dt > bc.clockTarget*1.75 {
			bc.dropouts++
			variance := bc.TimingVariance()
			// If we have high timing variance (scrubbing), process with low confidence
			// instead of resetting
			if variance > 0.5 {
				// Process with very low confidence
				conf := 0.1
				bitEvents = append(bitEvents, BitEvent{
					BitValue:    0,
					SampleStart: trans.SamplePosition - uint64(dt),
					SampleEnd:   trans.SamplePosition,
					Transitions: 1,
					Confidence:  conf,
				})
				bc.bitCount++
				bc.dtHistory = bc.appendDtHistory(dt)
				if bc.dropouts > 32 {
					bc.Reset()
				}
				continue
			}
			// High dropout count and low variance - full reset
			bc.halfOne = false
			if bc.dropouts > 16 {
				bc.Reset()
			}
			continue
		}
		bc.dropouts = 0

		// Threshold for deciding between half and full clock is typically around 0.75 * clockTarget
		isFullClock := dt > bc.clockTarget*0.75

		if isFullClock {
			if bc.halfOne {
				// We missed a transition, reset halfOne
				bc.halfOne = false
			}

			conf := 1.0 - math.Abs(dt-bc.clockTarget)/bc.clockTarget
			if conf < 0 {
				conf = 0
			}

			bitEvents = append(bitEvents, BitEvent{
				BitValue:    0,
				SampleStart: trans.SamplePosition - uint64(dt),
				SampleEnd:   trans.SamplePosition,
				Transitions: 1,
				Confidence:  conf,
			})
			bc.bitCount++

			// Smooth clock target
			bc.clockTarget = (bc.clockTarget*7.0 + dt) / 8.0
			bc.dtHistory = bc.appendDtHistory(dt)
		} else {
			if bc.halfOne {
				// Second half of a '1'
				bc.halfOne = false

				conf := 1.0 - math.Abs(dt-(bc.clockTarget/2))/(bc.clockTarget/2)
				if conf < 0 {
					conf = 0
				}

				bitEvents = append(bitEvents, BitEvent{
					BitValue:    1,
					SampleStart: trans.SamplePosition - uint64(dt)*2,
					SampleEnd:   trans.SamplePosition,
					Transitions: 2,
					Confidence:  conf,
				})
				bc.bitCount++

				// Smooth clock target based on the full bit length (2 * dt)
				bc.clockTarget = (bc.clockTarget*7.0 + dt*2.0) / 8.0
				bc.dtHistory = bc.appendDtHistory(dt)
			} else {
				// First half of a '1'
				bc.halfOne = true
			}
		}
	}

	return bitEvents
}

// SetFrameRate updates the clock target for a new frame rate.
func (bc *BitClock) SetFrameRate(fps float64) {
	bc.frameRate = fps
	bc.clockTarget = float64(bc.sampleRate) / (80.0 * fps)
}

// Reset clears the internal clock state.
func (bc *BitClock) Reset() {
	bc.bitCount = 0
	bc.dropouts = 0
	bc.lastPosition = 0
	bc.halfOne = false
	bc.initialized = false
	bc.clockTarget = float64(bc.sampleRate) / (80.0 * bc.frameRate)
	bc.dtHistory = make([]float64, 0, bc.maxHistory)
}

func (bc *BitClock) appendDtHistory(dt float64) []float64 {
	bc.dtHistory = append(bc.dtHistory, dt)
	if len(bc.dtHistory) > bc.maxHistory {
		bc.dtHistory = bc.dtHistory[1:]
	}
	return bc.dtHistory
}

// TimingVariance returns the variance of recent dt values (for jitter detection).
func (bc *BitClock) TimingVariance() float64 {
	if len(bc.dtHistory) < 4 {
		return 0
	}
	var sum, mean float64
	for _, v := range bc.dtHistory {
		sum += v
	}
	mean = sum / float64(len(bc.dtHistory))
	var variance float64
	for _, v := range bc.dtHistory {
		diff := v - mean
		variance += diff * diff
	}
	return variance / float64(len(bc.dtHistory))
}

// BitPeriod returns the current bit period in samples.
func (bc *BitClock) BitPeriod() uint64 {
	return uint64(bc.clockTarget)
}

// BitCount returns the number of bits produced since last reset.
func (bc *BitClock) BitCount() int {
	return bc.bitCount
}
