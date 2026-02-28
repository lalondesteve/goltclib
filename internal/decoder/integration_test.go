package decoder

import (
	"fmt"
	"goltclib/internal/ltc"
	"goltclib/internal/parser"
	"testing"
)

// GenerateLTCFrameBits creates an 80-bit frame from a given timecode
func GenerateLTCFrameBits(tc ltc.Timecode) []int {
	frame := make([]int, 80)

	// Frames
	copy(frame[0:4], parser.EncodeBCD(tc.Frames)[0:4])
	copy(frame[8:10], parser.EncodeBCD(tc.Frames)[4:6])

	if tc.DropFrame {
		frame[10] = 1
	}
	if tc.ColorFrame {
		frame[11] = 1
	}

	// Seconds
	copy(frame[16:20], parser.EncodeBCD(tc.Seconds)[0:4])
	copy(frame[24:27], parser.EncodeBCD(tc.Seconds)[4:7])

	// Minutes
	copy(frame[32:36], parser.EncodeBCD(tc.Minutes)[0:4])
	copy(frame[40:43], parser.EncodeBCD(tc.Minutes)[4:7])

	// Hours
	copy(frame[48:52], parser.EncodeBCD(tc.Hours)[0:4])
	copy(frame[56:58], parser.EncodeBCD(tc.Hours)[4:6])

	// User bits
	userBitsEncoded := parser.EncodeUserBits(tc.UserBits)
	copy(frame[4:8], userBitsEncoded[0:4])
	copy(frame[12:16], userBitsEncoded[4:8])
	copy(frame[20:24], userBitsEncoded[8:12])
	copy(frame[28:32], userBitsEncoded[12:16])
	copy(frame[36:40], userBitsEncoded[16:20])
	copy(frame[44:48], userBitsEncoded[20:24])
	copy(frame[52:56], userBitsEncoded[24:28])
	copy(frame[60:64], userBitsEncoded[28:32])

	// Sync word: 0011 1111 1111 1101 -> 16 bits
	syncBits := []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1}
	copy(frame[64:80], syncBits)

	// Ensure even parity across the frame by toggling an unused BGF bit if needed.
	zeroCount := 0
	for _, bit := range frame {
		if bit == 0 {
			zeroCount++
		}
	}
	if zeroCount%2 != 0 {
		frame[59] ^= 1
	}

	return frame
}

func GenerateLTCAudio(bits []int, sampleRate int, frameRate float64) []float32 {
	samplesPerBit := float64(sampleRate) / (80.0 * frameRate)

	samples := make([]float32, 0)
	currentLevel := float32(0.8) // start high

	var currentSample float64

	for _, b := range bits {
		// Transition at the start of bit
		currentLevel = -currentLevel

		bitSamples := int(currentSample+samplesPerBit) - int(currentSample)

		if b == 0 {
			for i := 0; i < bitSamples; i++ {
				samples = append(samples, currentLevel)
			}
		} else { // b == 1
			halfSamples := bitSamples / 2
			for i := 0; i < halfSamples; i++ {
				samples = append(samples, currentLevel)
			}

			// Transition in the middle
			currentLevel = -currentLevel

			for i := halfSamples; i < bitSamples; i++ {
				samples = append(samples, currentLevel)
			}
		}

		currentSample += samplesPerBit
	}

	// add a final few samples so the last transition is caught
	for i := 0; i < 10; i++ {
		samples = append(samples, currentLevel)
	}

	return samples
}

func TestIntegration_DecodeStandardFrameRates(t *testing.T) {
	sampleRate := 48000

	rates := []float64{ltc.FrameRate24, ltc.FrameRate25, ltc.FrameRate2997, ltc.FrameRate30}

	for _, rate := range rates {
		t.Run(fmt.Sprintf("%.2ffps", rate), func(t *testing.T) {
			expectedTC := ltc.Timecode{
				Hours:     10,
				Minutes:   30,
				Seconds:   45,
				Frames:    12,
				FrameRate: rate,
				DropFrame: rate == ltc.FrameRate2997,
				UserBits:  [8]byte{0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8},
			}

			bits := GenerateLTCFrameBits(expectedTC)

			// Duplicate frame multiple times to allow clock sync
			allBits := make([]int, 0)
			for i := 0; i < 5; i++ {
				allBits = append(allBits, bits...)
			}

			audio := GenerateLTCAudio(allBits, sampleRate, rate)

			var decodedTC ltc.Timecode
			decoded := false

			d := NewDecoder(DecoderConfig{
				SampleRate: sampleRate,
				OnTimecode: func(tc ltc.Timecode) {
					decodedTC = tc
					decoded = true
				},
			})

			// Process in chunks to simulate real-time
			chunkSize := 1024
			for i := 0; i < len(audio); i += chunkSize {
				end := i + chunkSize
				if end > len(audio) {
					end = len(audio)
				}
				d.ProcessSamples(audio[i:end])
			}

			if !decoded {
				t.Logf("Total bits extracted: %d", d.align.BufferLength())
				t.Fatalf("Failed to decode timecode at %.2f fps", rate)
			}

			if decodedTC.Hours != expectedTC.Hours ||
				decodedTC.Minutes != expectedTC.Minutes ||
				decodedTC.Seconds != expectedTC.Seconds ||
				decodedTC.Frames != expectedTC.Frames {
				t.Errorf("Expected TC %02d:%02d:%02d:%02d, got %02d:%02d:%02d:%02d",
					expectedTC.Hours, expectedTC.Minutes, expectedTC.Seconds, expectedTC.Frames,
					decodedTC.Hours, decodedTC.Minutes, decodedTC.Seconds, decodedTC.Frames)
			}

			if decodedTC.DropFrame != expectedTC.DropFrame {
				t.Errorf("Expected DropFrame=%v, got %v", expectedTC.DropFrame, decodedTC.DropFrame)
			}

			for i := 0; i < 8; i++ {
				if decodedTC.UserBits[i] != expectedTC.UserBits[i] {
					t.Errorf("UserBit[%d] mismatch. Expected %x, got %x", i, expectedTC.UserBits[i], decodedTC.UserBits[i])
				}
			}
		})
	}
}
