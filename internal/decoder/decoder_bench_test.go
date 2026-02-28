package decoder

import (
	"fmt"
	"goltclib/internal/ltc"
	"testing"
)

func BenchmarkDecoder_ProcessSamples(b *testing.B) {
	sampleRate := 48000
	rate := ltc.FrameRate30

	expectedTC := ltc.Timecode{
		Hours:     10,
		Minutes:   30,
		Seconds:   45,
		Frames:    12,
		FrameRate: rate,
		DropFrame: false,
	}

	bits := GenerateLTCFrameBits(expectedTC)

	// Duplicate to create a 1-second buffer
	allBits := make([]int, 0)
	for i := 0; i < int(rate); i++ {
		allBits = append(allBits, bits...)
	}

	audio := GenerateLTCAudio(allBits, sampleRate, rate)

	d := NewDecoder(DecoderConfig{
		SampleRate: sampleRate,
		OnTimecode: func(tc ltc.Timecode) {},
	})

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		d.ProcessSamples(audio)
	}
}

func BenchmarkDecoder_ChunkSizes(b *testing.B) {
	sampleRate := 48000
	rate := ltc.FrameRate30

	expectedTC := ltc.Timecode{
		Hours:     10,
		Minutes:   30,
		Seconds:   45,
		Frames:    12,
		FrameRate: rate,
	}

	bits := GenerateLTCFrameBits(expectedTC)
	allBits := make([]int, 0)
	for i := 0; i < int(rate); i++ {
		allBits = append(allBits, bits...)
	}

	audio := GenerateLTCAudio(allBits, sampleRate, rate)

	chunkSizes := []int{256, 512, 1024, 2048, 4096}

	for _, chunkSize := range chunkSizes {
		b.Run(fmt.Sprintf("ChunkSize_%d", chunkSize), func(b *testing.B) {
			d := NewDecoder(DecoderConfig{
				SampleRate: sampleRate,
				OnTimecode: func(tc ltc.Timecode) {},
			})
			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				for j := 0; j < len(audio); j += chunkSize {
					end := j + chunkSize
					if end > len(audio) {
						end = len(audio)
					}
					d.ProcessSamples(audio[j:end])
				}
			}
		})
	}
}
