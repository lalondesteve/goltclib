package ltc

import "fmt"

const (
	// FrameRate24 is the 24 fps timecode rate.
	FrameRate24 float64 = 24
	// FrameRate25 is the 25 fps timecode rate.
	FrameRate25 float64 = 25
	// FrameRate2997 is the 29.97 fps drop-frame rate.
	FrameRate2997 float64 = 29.97
	// FrameRate30 is the 30 fps timecode rate.
	FrameRate30 float64 = 30
)

// SignalLevel categorizes signal strength.
type SignalLevel int

const (
	// SignalLevelNone indicates no usable signal.
	SignalLevelNone SignalLevel = iota
	// SignalLevelWeak indicates a weak signal.
	SignalLevelWeak
	// SignalLevelGood indicates a strong signal.
	SignalLevelGood
	// SignalLevelClipping indicates a clipping signal.
	SignalLevelClipping
)

// Timecode represents a decoded SMPTE/EBU timecode value.
type Timecode struct {
	Hours         int
	Minutes       int
	Seconds       int
	Frames        int
	DropFrame     bool
	ColorFrame    bool
	FrameRate     float64
	UserBits      [8]byte
	Valid         bool
	DBFS          float32
	SignalLevel   SignalLevel
	BitConfidence float64
	Reverse       bool
}

// String formats the timecode using drop-frame notation when needed.
func (tc Timecode) String() string {
	sep := ":"
	if tc.DropFrame {
		sep = ";"
	}
	return fmt.Sprintf("%02d:%02d:%02d%s%02d", tc.Hours, tc.Minutes, tc.Seconds, sep, tc.Frames)
}
