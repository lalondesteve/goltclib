package signal

import (
	"goltclib/internal/ltc"
	"math"
	"testing"
)

func TestSignalProcessor_Process(t *testing.T) {
	sp := NewSignalProcessor(48000)

	samples := []float32{
		0.0, 0.05, 0.1, 0.15, 0.2, 0.15, 0.1, 0.05,
		0.0, -0.05, -0.1, -0.15, -0.2, -0.15, -0.1, -0.05,
	}

	transitions := sp.Process(samples, 0)

	if len(transitions) != 2 {
		t.Errorf("expected 2 transitions, got %d", len(transitions))
	}

	if transitions[0].Direction != 1 {
		t.Errorf("expected rising edge, got %d", transitions[0].Direction)
	}

	if transitions[1].Direction != -1 {
		t.Errorf("expected falling edge, got %d", transitions[1].Direction)
	}
}

func TestSignalProcessor_Hysteresis(t *testing.T) {
	sp := NewSignalProcessor(48000)
	sp.SetThresholds(0.1, -0.1)

	samples := []float32{
		0.05, 0.08, 0.09, 0.095, 0.1, 0.15,
	}

	transitions := sp.Process(samples, 0)

	if len(transitions) != 1 {
		t.Errorf("expected 1 transition due to hysteresis, got %d", len(transitions))
	}
}

func TestSignalProcessor_Reset(t *testing.T) {
	sp := NewSignalProcessor(48000)

	sp.Process([]float32{0.2}, 0)

	sp.Reset()

	if sp.lastState != 0 {
		t.Errorf("expected lastState to be 0 after reset, got %d", sp.lastState)
	}
}

func TestCalculatePeak(t *testing.T) {
	samples := []float32{0.1, -0.2, 0.15, -0.25, 0.05}

	peak := CalculatePeak(samples)

	if peak != 0.25 {
		t.Errorf("expected peak 0.25, got %f", peak)
	}
}

func TestCalculateRMS(t *testing.T) {
	samples := []float32{1.0, -1.0, 1.0, -1.0}

	rms := CalculateRMS(samples)

	if math.Abs(float64(rms)-1.0) > 0.001 {
		t.Errorf("expected RMS 1.0, got %f", rms)
	}
}

func TestCalculateDBFS(t *testing.T) {
	tests := []struct {
		amplitude float32
		expected  float32
	}{
		{1.0, 0},
		{0.5, -6.02},
		{0.25, -12.04},
		{0.0, -120},
	}

	for _, tt := range tests {
		dbfs := CalculateDBFS(tt.amplitude)
		if math.Abs(float64(dbfs)-float64(tt.expected)) > 0.1 {
			t.Errorf("expected DBFS %f, got %f for amplitude %f", tt.expected, dbfs, tt.amplitude)
		}
	}
}

func TestCalculateThresholdsFromPeak(t *testing.T) {
	positive, negative := CalculateThresholdsFromPeak(1.0)

	if positive != 0.1 {
		t.Errorf("expected positive threshold 0.1, got %f", positive)
	}
	if negative != -0.1 {
		t.Errorf("expected negative threshold -0.1, got %f", negative)
	}
}

func TestAnalyzeSignalQuality_GoodSignal(t *testing.T) {
	samples := make([]float32, 480)
	for i := range samples {
		samples[i] = float32(i%100) / 100.0 * 0.3
	}

	quality := AnalyzeSignalQuality(samples)

	if quality.Level != ltc.SignalLevelGood {
		t.Errorf("expected SignalLevelGood, got %v", quality.Level)
	}
	if quality.IsClipping {
		t.Error("expected no clipping")
	}
}

func TestAnalyzeSignalQuality_Clipping(t *testing.T) {
	samples := []float32{1.0, 1.0, 1.0, 1.0}

	quality := AnalyzeSignalQuality(samples)

	if !quality.IsClipping {
		t.Error("expected clipping to be detected")
	}
	if quality.Level != ltc.SignalLevelClipping {
		t.Errorf("expected SignalLevelClipping, got %v", quality.Level)
	}
}

func TestSignalProcessor_AutoAdjustThresholds(t *testing.T) {
	sp := NewSignalProcessor(48000)

	samples := []float32{0.5, -0.5, 0.5, -0.5}

	sp.AutoAdjustThresholds(samples)

	if sp.positiveThreshold <= 0 {
		t.Error("expected positive threshold to be set")
	}
	if sp.negativeThreshold >= 0 {
		t.Error("expected negative threshold to be set")
	}
}

func generateSineWave(freq, sampleRate, amplitude float64, durationSec float64) []float32 {
	samples := make([]float32, int(durationSec*float64(sampleRate)))
	for i := range samples {
		samples[i] = float32(amplitude * math.Sin(2.0*math.Pi*freq*float64(i)/float64(sampleRate)))
	}
	return samples
}

func addNoise(samples []float32, noiseAmplitude float32) {
	for i := range samples {
		// simple pseudo-random noise
		noise := float32((i%100)-50) / 50.0 * noiseAmplitude
		samples[i] += noise
	}
}

func TestSignalProcessor_VaryingLevels(t *testing.T) {
	levels := []float32{
		float32(math.Pow(10, -3.0/20.0)),  // -3dB
		float32(math.Pow(10, -18.0/20.0)), // -18dB
		float32(math.Pow(10, -36.0/20.0)), // -36dB
	}

	for _, amp := range levels {
		sp := NewSignalProcessor(48000)
		samples := generateSineWave(1000, 48000, float64(amp), 0.1) // 1kHz sine wave

		sp.AutoAdjustThresholds(samples)
		transitions := sp.Process(samples, 0)

		// 1kHz sine wave for 0.1s should have ~200 transitions
		if len(transitions) < 190 || len(transitions) > 210 {
			t.Errorf("expected ~200 transitions for amplitude %f, got %d", amp, len(transitions))
		}
	}
}

func TestSignalProcessor_NoiseRejection(t *testing.T) {
	sp := NewSignalProcessor(48000)
	samples := generateSineWave(1000, 48000, 0.5, 0.1) // 1kHz sine wave, 0.5 amp

	// Add noise that is below the threshold
	addNoise(samples, 0.05)

	sp.AutoAdjustThresholds(samples) // thresholds will be around +/- 0.5
	transitions := sp.Process(samples, 0)

	if len(transitions) < 190 || len(transitions) > 210 {
		t.Errorf("expected noise rejection to still yield ~200 transitions, got %d", len(transitions))
	}
}

func TestSignalProcessor_PhaseInversion(t *testing.T) {
	sp := NewSignalProcessor(48000)

	samples := generateSineWave(1000, 48000, 0.5, 0.01)

	// Invert phase
	for i := range samples {
		samples[i] = -samples[i]
	}

	transitions := sp.Process(samples, 0)

	if len(transitions) == 0 {
		t.Error("expected transitions even with phase inversion")
	}
}

func TestSignalProcessor_DropoutRecovery(t *testing.T) {
	sp := NewSignalProcessor(48000)

	samples := generateSineWave(1000, 48000, 0.5, 0.1)

	// Introduce a dropout (zero signal) in the middle
	for i := 2000; i < 2500; i++ {
		samples[i] = 0.0
	}

	transitions := sp.Process(samples, 0)

	// We expect slightly fewer transitions due to dropout, but it should recover
	if len(transitions) < 170 || len(transitions) > 195 {
		t.Errorf("expected dropout recovery to yield ~180-190 transitions, got %d", len(transitions))
	}
}
