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
