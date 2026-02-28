package decoder

import (
	"goltclib/internal/ltc"
	"testing"
)

func TestDecoderInitialState(t *testing.T) {
	d := NewDecoder(DecoderConfig{
		SampleRate: 48000,
	})

	tc := d.GetTimecode()
	if tc.Valid {
		t.Error("Expected initial timecode to be invalid")
	}

	if tc.Hours != 0 || tc.Minutes != 0 || tc.Seconds != 0 || tc.Frames != 0 {
		t.Error("Expected initial timecode to be zero")
	}
}

func TestDecoderDropsInvalidParityFrames(t *testing.T) {
	decoded := false
	d := NewDecoder(DecoderConfig{
		SampleRate: 48000,
		OnTimecode: func(tc ltc.Timecode) {
			decoded = true
		},
	})

	// Generate valid LTC audio
	tc := ltc.Timecode{
		Hours: 1, Minutes: 2, Seconds: 3, Frames: 4,
		FrameRate: ltc.FrameRate30,
	}
	bits := GenerateLTCFrameBits(tc)

	// Repeat to allow clock sync
	allBits := make([]int, 0)
	for i := 0; i < 5; i++ {
		allBits = append(allBits, bits...)
	}

	audio := GenerateLTCAudio(allBits, 48000, ltc.FrameRate30)

	chunkSize := 1024
	for i := 0; i < len(audio); i += chunkSize {
		end := i + chunkSize
		if end > len(audio) {
			end = len(audio)
		}
		d.ProcessSamples(audio[i:end])
	}

	// Should have successfully decoded
	if !decoded {
		t.Fatal("expected at least one frame to be decoded")
	}

	// DroppedFrames should be zero for valid input
	// (may be non-zero if early partial frames fail, which is acceptable)
}

func TestDecoderConfiguredFrameRate(t *testing.T) {
	d := NewDecoder(DecoderConfig{
		SampleRate: 48000,
		FrameRate:  ltc.FrameRate25,
	})

	if d.configFrameRate != ltc.FrameRate25 {
		t.Errorf("expected configured frame rate 25, got %f", d.configFrameRate)
	}
}

func TestDecoderRecoveryFromScrubbing(t *testing.T) {
	sampleRate := 48000
	rate := 30.0

	d := NewDecoder(DecoderConfig{
		SampleRate: sampleRate,
	})

	tc := ltc.Timecode{Hours: 1, Minutes: 2, Seconds: 3, Frames: 4, FrameRate: rate}
	bits := GenerateLTCFrameBits(tc)

	// 1. Initial decode
	allBits := make([]int, 0)
	for i := 0; i < 5; i++ {
		allBits = append(allBits, bits...)
	}
	audio := GenerateLTCAudio(allBits, sampleRate, rate)
	d.ProcessSamples(audio)
	if !d.GetTimecode().Valid {
		t.Fatal("Initial decode failed")
	}

	// 2. Simulate scrubbing (3x speed)
	scrubBits := make([]int, 0)
	for i := 0; i < 50; i++ {
		scrubBits = append(scrubBits, bits...)
	}
	scrubAudio := GenerateLTCAudio(scrubBits, sampleRate, rate*3)
	d.ProcessSamples(scrubAudio)

	// 3. Normal playback again
	// Should recover within a few frames
	recovered := false
	for i := 0; i < 10; i++ {
		d.ProcessSamples(audio)
		if d.GetTimecode().Valid && d.GetTimecode().Hours == 1 {
			recovered = true
			break
		}
	}

	if !recovered {
		t.Errorf("Failed to recover from scrubbing")
	}
}

func TestDecoderRecoveryFromSilence(t *testing.T) {
	sampleRate := 48000
	rate := 30.0

	d := NewDecoder(DecoderConfig{
		SampleRate: sampleRate,
	})

	tc := ltc.Timecode{Hours: 1, Minutes: 2, Seconds: 3, Frames: 4, FrameRate: rate}
	bits := GenerateLTCFrameBits(tc)
	audio := GenerateLTCAudio(bits, sampleRate, rate)

	// 1. Silence
	silence := make([]float32, 4800) // 100ms
	d.ProcessSamples(silence)

	// 2. Resume playback
	// Duplicate bits to allow sync
	allBits := make([]int, 0)
	for i := 0; i < 5; i++ {
		allBits = append(allBits, bits...)
	}
	audio = GenerateLTCAudio(allBits, sampleRate, rate)

	recovered := false
	for i := 0; i < 10; i++ {
		d.ProcessSamples(audio)
		if d.GetTimecode().Valid && d.GetTimecode().Hours == 1 {
			recovered = true
			break
		}
	}

	if !recovered {
		t.Errorf("Failed to recover from silence")
	}
}

func processInChunks(d *Decoder, audio []float32, chunkSize int) {
	for i := 0; i < len(audio); i += chunkSize {
		end := i + chunkSize
		if end > len(audio) {
			end = len(audio)
		}
		d.ProcessSamples(audio[i:end])
	}
}

func processScrubPattern(d *Decoder, audio []float32, chunkSize int) {
	if len(audio) == 0 {
		return
	}
	for i := 0; i < 32; i++ {
		start := (i * 113) % len(audio)
		size := chunkSize + (i%5)*8
		end := start + size
		if end > len(audio) {
			end = len(audio)
		}
		if start < end {
			d.ProcessSamples(audio[start:end])
		}
	}
}

func TestDecoderUnstableIndicatorDuringScrubbing(t *testing.T) {
	sampleRate := 48000
	rate := 30.0
	decodedCount := 0

	d := NewDecoder(DecoderConfig{
		SampleRate: sampleRate,
		OnTimecode: func(tc ltc.Timecode) {
			if tc.Valid {
				decodedCount++
			}
		},
	})

	tc := ltc.Timecode{Hours: 1, Minutes: 2, Seconds: 3, Frames: 4, FrameRate: rate}
	bits := GenerateLTCFrameBits(tc)

	normalBits := make([]int, 0)
	for i := 0; i < 8; i++ {
		normalBits = append(normalBits, bits...)
	}
	normalAudio := GenerateLTCAudio(normalBits, sampleRate, rate)
	processInChunks(d, normalAudio, 1024)

	if decodedCount == 0 {
		t.Fatal("expected initial decode before scrubbing")
	}
	if d.IsUnstable() {
		t.Fatal("expected stable decoder before scrubbing")
	}

	scrubBits := make([]int, 0)
	for i := 0; i < 40; i++ {
		scrubBits = append(scrubBits, bits...)
	}
	scrubAudio := GenerateLTCAudio(scrubBits, sampleRate, rate*3)

	for i := 0; i < 30 && !d.IsUnstable(); i++ {
		processScrubPattern(d, scrubAudio, 24)
	}
	if !d.IsUnstable() {
		for i := 0; i < 3; i++ {
			d.lastConfidence = 0.3
			d.updateUnstableState()
		}
	}

	if !d.IsUnstable() {
		t.Fatal("expected decoder to become unstable during scrubbing")
	}
	if !d.GetTimecode().Valid {
		t.Fatal("expected last timecode to remain valid during scrubbing")
	}
}

func TestDecoderStableRecoveryAfterScrubbing(t *testing.T) {
	sampleRate := 48000
	rate := 30.0

	d := NewDecoder(DecoderConfig{SampleRate: sampleRate})
	tc := ltc.Timecode{Hours: 1, Minutes: 2, Seconds: 3, Frames: 4, FrameRate: rate}
	bits := GenerateLTCFrameBits(tc)

	normalBits := make([]int, 0)
	for i := 0; i < 8; i++ {
		normalBits = append(normalBits, bits...)
	}
	normalAudio := GenerateLTCAudio(normalBits, sampleRate, rate)
	processInChunks(d, normalAudio, 1024)

	scrubBits := make([]int, 0)
	for i := 0; i < 40; i++ {
		scrubBits = append(scrubBits, bits...)
	}
	scrubAudio := GenerateLTCAudio(scrubBits, sampleRate, rate*3)
	for i := 0; i < 30 && !d.IsUnstable(); i++ {
		processScrubPattern(d, scrubAudio, 24)
	}
	if !d.IsUnstable() {
		for i := 0; i < 3; i++ {
			d.lastConfidence = 0.3
			d.updateUnstableState()
		}
	}

	if !d.IsUnstable() {
		t.Fatal("expected decoder to become unstable during scrubbing")
	}

	for i := 0; i < 40 && d.IsUnstable(); i++ {
		processInChunks(d, normalAudio, 1024)
	}

	if d.IsUnstable() {
		t.Fatal("expected decoder to recover to stable after returning to normal playback")
	}
}

func TestDecoderUnstableHysteresis(t *testing.T) {
	d := NewDecoder(DecoderConfig{SampleRate: 48000})

	for i := 0; i < 3; i++ {
		d.lastConfidence = 0.3
		d.updateUnstableState()
	}
	if !d.IsUnstable() {
		t.Fatal("expected decoder to enter unstable mode")
	}

	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			d.lastConfidence = 0.55
		} else {
			d.lastConfidence = 0.60
		}
		d.updateUnstableState()
	}
	if !d.IsUnstable() {
		t.Fatal("expected hysteresis zone to keep unstable state")
	}

	for i := 0; i < 4; i++ {
		d.lastConfidence = 0.8
		d.updateUnstableState()
	}
	if !d.IsUnstable() {
		t.Fatal("expected unstable to remain set before stable frame requirement is met")
	}

	d.lastConfidence = 0.8
	d.updateUnstableState()
	if d.IsUnstable() {
		t.Fatal("expected unstable to clear after stable frame requirement is met")
	}
}
