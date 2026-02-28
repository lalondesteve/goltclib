package signal

import (
	"goltclib/internal/ltc"
	"strings"
)

// SignalQuality summarizes measured signal metrics.
type SignalQuality struct {
	PeakAmplitude float32
	RMSAmplitude  float32
	DBFS          float32
	IsClipping    bool
	IsValid       bool
	Level         ltc.SignalLevel
}

const (
	// DBFSNoSignal is the threshold for no-signal classification.
	DBFSNoSignal float32 = -36
	// DBFSWeakSignal is the threshold for weak signal classification.
	DBFSWeakSignal float32 = -24
	// DBFSGoodSignal is the threshold for good signal classification.
	DBFSGoodSignal float32 = -6
	// DBFSClipping is the threshold for clipping classification.
	DBFSClipping float32 = -3
)

// AnalyzeSignalQuality calculates signal metrics for a sample buffer.
func AnalyzeSignalQuality(samples []float32) SignalQuality {
	peak := CalculatePeak(samples)
	rms := CalculateRMS(samples)
	dbfs := CalculateDBFS(rms)

	quality := SignalQuality{
		PeakAmplitude: peak,
		RMSAmplitude:  rms,
		DBFS:          dbfs,
		IsClipping:    peak > 0.999,
		IsValid:       true,
	}

	quality.Level = classifySignalLevel(dbfs)

	return quality
}

func classifySignalLevel(dbfs float32) ltc.SignalLevel {
	switch {
	case dbfs < DBFSNoSignal:
		return ltc.SignalLevelNone
	case dbfs < DBFSWeakSignal:
		return ltc.SignalLevelWeak
	case dbfs < DBFSClipping:
		return ltc.SignalLevelGood
	default:
		return ltc.SignalLevelClipping
	}
}

// String returns a human-readable description of the signal quality level.
func (q SignalQuality) String() string {
	switch q.Level {
	case ltc.SignalLevelNone:
		return "No signal"
	case ltc.SignalLevelWeak:
		return "Weak signal"
	case ltc.SignalLevelGood:
		return "Good signal"
	case ltc.SignalLevelClipping:
		return "Clipping"
	default:
		return "Unknown"
	}
}

// LevelShortString returns a short string label for a SignalLevel.
func LevelShortString(level ltc.SignalLevel) string {
	switch level {
	case ltc.SignalLevelNone:
		return "No signal"
	case ltc.SignalLevelWeak:
		return "Weak"
	case ltc.SignalLevelGood:
		return "Good"
	case ltc.SignalLevelClipping:
		return "Clipping"
	default:
		return "Unknown"
	}
}

// LevelBar returns a text bar visualizing signal level.
func LevelBar(level ltc.SignalLevel) string {
	var filled int
	switch level {
	case ltc.SignalLevelNone:
		filled = 0
	case ltc.SignalLevelWeak:
		filled = 3
	case ltc.SignalLevelGood:
		filled = 7
	case ltc.SignalLevelClipping:
		filled = 10
	}

	return strings.Repeat("█", filled) + strings.Repeat("░", 10-filled)
}
