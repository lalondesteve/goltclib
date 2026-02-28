package tracker

import (
	"math"
	"testing"

	"goltclib/internal/ltc"
	"goltclib/internal/signal"
)

func TestBitClock_ProcessTransitions(t *testing.T) {
	bc := NewBitClock(48000, ltc.FrameRate30) // clockTarget = 20

	transitions := []signal.Transition{
		{SamplePosition: 0, Direction: 1},
		{SamplePosition: 10, Direction: -1}, // First half of 1
		{SamplePosition: 20, Direction: 1},  // Second half of 1 -> outputs 1
		{SamplePosition: 40, Direction: -1}, // Full clock -> outputs 0
	}

	events := bc.ProcessTransitions(transitions)

	if len(events) != 2 {
		t.Fatalf("expected 2 bit events, got %d", len(events))
	}
	if events[0].BitValue != 1 {
		t.Errorf("expected first bit 1, got %d", events[0].BitValue)
	}
	if events[1].BitValue != 0 {
		t.Errorf("expected second bit 0, got %d", events[1].BitValue)
	}
}

func TestBitClock_BitPeriod(t *testing.T) {
	bc := NewBitClock(48000, ltc.FrameRate30)
	bitPeriod := bc.BitPeriod()

	expected := uint64(48000 / (80 * 30))
	if bitPeriod != expected {
		t.Errorf("expected bit period %d, got %d", expected, bitPeriod)
	}
}

func TestTransitionTracker_AddTransition(t *testing.T) {
	tt := NewTransitionTracker(48000, ltc.FrameRate30)

	tt.AddTransition(signal.Transition{SamplePosition: 100, Direction: 1})
	tt.AddTransition(signal.Transition{SamplePosition: 200, Direction: -1})

	if len(tt.transitions) != 2 {
		t.Errorf("expected 2 transitions, got %d", len(tt.transitions))
	}
}

func TestTransitionTracker_Reset(t *testing.T) {
	tt := NewTransitionTracker(48000, ltc.FrameRate30)
	tt.AddTransition(signal.Transition{SamplePosition: 100, Direction: 1})

	tt.Reset()

	if len(tt.transitions) != 0 {
		t.Errorf("expected 0 transitions after reset, got %d", len(tt.transitions))
	}
}

func TestTransitionTracker_SetFrameRate(t *testing.T) {
	tt := NewTransitionTracker(48000, ltc.FrameRate30)
	tt.SetFrameRate(ltc.FrameRate25)

	if tt.frameRate != ltc.FrameRate25 {
		t.Errorf("expected frame rate 25, got %f", tt.frameRate)
	}
}

func TestSpeedInfo(t *testing.T) {
	speed := SpeedInfo{
		NominalSpeed: 1.0,
		ActualSpeed:  1.0,
		IsValid:      true,
	}

	if !speed.IsValid {
		t.Error("expected IsValid to be true")
	}
	if speed.NominalSpeed != 1.0 {
		t.Errorf("expected NominalSpeed 1.0, got %f", speed.NominalSpeed)
	}
}

func TestFindClosestFrameRate(t *testing.T) {
	tests := []struct {
		input    float64
		expected float64
	}{
		{ltc.FrameRate24, ltc.FrameRate24},
		{24.9, ltc.FrameRate25},
		{29.0, ltc.FrameRate2997},
		{29.9, ltc.FrameRate2997},
		{ltc.FrameRate30, ltc.FrameRate30},
		{25.5, ltc.FrameRate25},
	}

	for _, tt := range tests {
		result := findClosestFrameRate(tt.input, StandardFrameRates)
		if math.Abs(result-tt.expected) > 0.01 {
			t.Errorf("expected %f for input %f, got %f", tt.expected, tt.input, result)
		}
	}
}

func TestCalculateBitPeriod(t *testing.T) {
	tests := []struct {
		sampleRate int
		frameRate  float64
		expected   uint64
	}{
		{48000, ltc.FrameRate24, 25},
		{48000, ltc.FrameRate25, 24},
		{48000, ltc.FrameRate2997, 20},
		{48000, ltc.FrameRate30, 20},
		{44100, ltc.FrameRate30, 18},
	}

	for _, tt := range tests {
		result := CalculateBitPeriod(tt.sampleRate, tt.frameRate)
		if result != tt.expected {
			t.Errorf("expected %d for sampleRate=%d fps=%.2f, got %d",
				tt.expected, tt.sampleRate, tt.frameRate, result)
		}
	}
}

func TestFrameRateDetector(t *testing.T) {
	frd := NewFrameRateDetector(48000)

	samplesPerFrame := 48000.0 / ltc.FrameRate30
	frd.AddSample(samplesPerFrame)

	detected := frd.Detect()
	if math.Abs(detected-ltc.FrameRate30) > 0.01 {
		t.Errorf("expected 30 fps, got %f", detected)
	}
}

func TestFrameRateDetector_Reset(t *testing.T) {
	frd := NewFrameRateDetector(48000)
	frd.AddSample(1600)
	frd.Reset()

	if len(frd.history) != 0 {
		t.Errorf("expected empty history after reset, got %d", len(frd.history))
	}
}

func TestFrameRateDetector_MultipleSamples(t *testing.T) {
	frd := NewFrameRateDetector(48000)
	frd.SetWindowSize(3)

	frd.AddSample(2000)
	frd.AddSample(2000)
	frd.AddSample(2000)

	detected := frd.Detect()
	if detected != ltc.FrameRate24 {
		t.Errorf("expected 24 fps, got %f", detected)
	}
}
