package decoder

import (
	"goltclib/internal/aligner"
	"goltclib/internal/ltc"
	"goltclib/internal/parser"
	"goltclib/internal/signal"
	"goltclib/internal/tracker"
	"sync"
)

// DecoderConfig configures the LTC decoder.
type DecoderConfig struct {
	SampleRate int
	FrameRate  float64 // If non-zero, use this rate instead of auto-detection.
	OnTimecode func(ltc.Timecode)
}

// Decoder performs real-time LTC decoding on audio samples.
type Decoder struct {
	processMu  sync.Mutex
	stateMu    sync.RWMutex
	sampleRate int

	sigProcessor *signal.SignalProcessor
	trk          *tracker.TransitionTracker
	align        *aligner.FrameAligner
	frameParser  *parser.FrameParser
	parity       *aligner.ParityValidator

	onTimecode func(ltc.Timecode)
	timecode   ltc.Timecode

	configFrameRate float64

	totalSamples uint64

	lastDBFS       float32
	lastLevel      ltc.SignalLevel
	lastConfidence float64
	droppedFrames  uint64
	silenceChunks  int

	unstable      bool
	unstableCount int
	stableCount   int

	chunksSinceDecode int
}

const (
	unstableConfidenceThreshold = 0.5
	stableConfidenceThreshold   = 0.65
	unstableFramesRequired      = 3
	stableFramesRequired        = 5
	unstableResyncChunks        = 8
)

// NewDecoder constructs a Decoder with default settings.
func NewDecoder(cfg DecoderConfig) *Decoder {
	fps := ltc.FrameRate30
	if cfg.FrameRate > 0 {
		fps = cfg.FrameRate
	}
	return &Decoder{
		sampleRate:      cfg.SampleRate,
		sigProcessor:    signal.NewSignalProcessor(cfg.SampleRate),
		trk:             tracker.NewTransitionTracker(cfg.SampleRate, fps),
		align:           aligner.NewFrameAligner(),
		frameParser:     parser.NewFrameParser(),
		parity:          aligner.NewParityValidator(),
		onTimecode:      cfg.OnTimecode,
		totalSamples:    0,
		configFrameRate: cfg.FrameRate,
	}
}

// ProcessSamples processes audio samples and emits decoded timecodes.
func (d *Decoder) ProcessSamples(samples []float32) {
	d.processMu.Lock()
	defer d.processMu.Unlock()

	// Auto-adjust thresholds based on signal amplitude
	d.sigProcessor.AutoAdjustThresholds(samples)

	// 1. Signal Processing (Samples -> Transitions)
	quality := signal.AnalyzeSignalQuality(samples)
	d.lastDBFS = quality.DBFS
	d.lastLevel = quality.Level

	if quality.Level == ltc.SignalLevelNone {
		d.silenceChunks++
		// If we have more than 100ms of silence, reset tracker and aligner
		// Assuming typical chunk size is ~10-20ms
		if d.silenceChunks > 10 {
			d.trk.Reset()
			d.align.Reset()
		}
	} else {
		d.silenceChunks = 0
	}

	transitions := d.sigProcessor.Process(samples, d.totalSamples)
	d.totalSamples += uint64(len(samples))

	// 2. Transition Tracking (Transitions -> BitEvents)
	for _, trans := range transitions {
		d.trk.AddTransition(trans)
	}

	bitEvents := d.trk.GetBitEvents()

	// Auto-detect frame rate periodically based on bits
	if len(bitEvents) > 0 {
		d.trk.DetectFrameRate(bitEvents)
	}

	// 3. Manchester Decoding (BitEvents -> bits)
	// (tracker already computes the BitValue using Manchester rules)
	bits := make([]int, len(bitEvents))
	var totalConf float64
	for i, be := range bitEvents {
		bits[i] = be.BitValue
		totalConf += be.Confidence
	}
	if len(bitEvents) > 0 {
		d.lastConfidence = totalConf / float64(len(bitEvents))
		d.updateUnstableState()
	} else if len(transitions) > 0 {
		d.lastConfidence = 0
		d.updateUnstableState()
	}

	// 4. Frame Alignment (bits -> 80-bit frames)
	frames := d.align.ProcessBits(bits)

	decodedThisChunk := false

	// 5. Frame Parsing (80-bit frames -> Timecode)
	for _, frame := range frames {
		// Validate frame integrity before parsing
		if !d.parity.ValidateFrame(frame.Bits) {
			d.droppedFrames++
			if !d.IsUnstable() {
				continue
			}
		}

		tc := d.frameParser.Parse(frame.Bits)
		if tc.Valid {
			if d.configFrameRate > 0 {
				tc.FrameRate = d.configFrameRate
			}
			tc.Reverse = frame.Reverse
			tc.DBFS = d.lastDBFS
			tc.SignalLevel = d.lastLevel
			tc.BitConfidence = d.lastConfidence

			d.trk.SetFrameRate(tc.FrameRate)

			d.stateMu.Lock()
			d.timecode = tc
			d.stateMu.Unlock()
			decodedThisChunk = true
			if d.onTimecode != nil {
				d.onTimecode(tc)
			}
		}
	}

	d.updateResyncState(decodedThisChunk)
}

// GetTimecode returns the last decoded timecode.
func (d *Decoder) GetTimecode() ltc.Timecode {
	d.stateMu.RLock()
	defer d.stateMu.RUnlock()
	return d.timecode
}

// DroppedFrames returns the number of frames dropped due to validation failures.
func (d *Decoder) DroppedFrames() uint64 {
	d.stateMu.RLock()
	defer d.stateMu.RUnlock()
	return d.droppedFrames
}

func (d *Decoder) updateUnstableState() {
	d.stateMu.Lock()
	defer d.stateMu.Unlock()

	if d.lastConfidence < unstableConfidenceThreshold {
		d.unstableCount++
		d.stableCount = 0
		if d.unstableCount >= unstableFramesRequired {
			d.unstable = true
		}
	} else if d.lastConfidence > stableConfidenceThreshold {
		d.stableCount++
		d.unstableCount = 0
		if d.stableCount >= stableFramesRequired {
			d.unstable = false
		}
	}
}

func (d *Decoder) updateResyncState(decodedThisChunk bool) {
	d.stateMu.Lock()
	defer d.stateMu.Unlock()

	if decodedThisChunk {
		d.chunksSinceDecode = 0
		return
	}

	d.chunksSinceDecode++
	if d.unstable && d.chunksSinceDecode >= unstableResyncChunks {
		d.trk.Reset()
		d.align.Reset()
		d.chunksSinceDecode = 0
	}
}

// IsUnstable returns true if the decoder is in unstable mode (for terminal display only).
func (d *Decoder) IsUnstable() bool {
	d.stateMu.RLock()
	defer d.stateMu.RUnlock()
	return d.unstable
}
