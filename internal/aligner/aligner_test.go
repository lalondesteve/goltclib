package aligner

import (
	"testing"
)

func TestFrameAligner_NewFrameAligner(t *testing.T) {
	fa := NewFrameAligner()

	if fa.IsAligned() {
		t.Error("expected IsAligned to be false initially")
	}
	if fa.GetAlignment() != -1 {
		t.Errorf("expected initial alignment -1, got %d", fa.GetAlignment())
	}
}

func TestFrameAligner_FindSync(t *testing.T) {
	fa := NewFrameAligner()

	syncBits := []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1, 0, 0, 0, 0}

	idx, found := fa.FindSync(syncBits)

	if !found {
		t.Error("expected to find sync word")
	}
	if idx != 0 {
		t.Errorf("expected sync at position 0, got %d", idx)
	}
}

func TestFrameAligner_FindSyncNotFound(t *testing.T) {
	fa := NewFrameAligner()

	bits := make([]int, 16)

	idx, found := fa.FindSync(bits)

	if found {
		t.Error("expected sync word not to be found")
	}
	if idx != -1 {
		t.Errorf("expected -1, got %d", idx)
	}
}

func TestFrameAligner_ProcessBits(t *testing.T) {
	fa := NewFrameAligner()

	// Create a frame with sync word at the end
	frame := make([]int, 80)

	for i := 0; i < 64; i++ {
		frame[i] = 0
	}

	// Last 16 bits are the sync word: 0011111111111101
	frame[64] = 0
	frame[65] = 0
	frame[66] = 1
	frame[67] = 1
	frame[68] = 1
	frame[69] = 1
	frame[70] = 1
	frame[71] = 1
	frame[72] = 1
	frame[73] = 1
	frame[74] = 1
	frame[75] = 1
	frame[76] = 1
	frame[77] = 1
	frame[78] = 0
	frame[79] = 1

	// Test FindSync directly first
	idx, found := fa.FindSync(frame)
	t.Logf("FindSync result: idx=%d, found=%v", idx, found)

	frames := fa.ProcessBits(frame)

	t.Logf("Number of frames: %d", len(frames))
	if len(frames) != 1 {
		t.Errorf("expected 1 frame, got %d", len(frames))
	}
	if len(frames) > 0 && len(frames[0].Bits) != 80 {
		t.Errorf("expected frame of 80 bits, got %d", len(frames[0].Bits))
	}
}

func TestFrameAligner_Reset(t *testing.T) {
	fa := NewFrameAligner()

	fa.ProcessBits(make([]int, 80))
	fa.Reset()

	if fa.BufferLength() != 0 {
		t.Errorf("expected buffer length 0 after reset, got %d", fa.BufferLength())
	}
	if fa.IsAligned() {
		t.Error("expected IsAligned to be false after reset")
	}
}

func TestParityValidator_ValidateParity(t *testing.T) {
	pv := NewParityValidator()

	frame := make([]int, 80)
	for i := range frame {
		frame[i] = 1
	}

	// All ones = 80 ones = even, should pass
	if !pv.ValidateParity(frame) {
		t.Error("expected even parity (80 ones) to pass")
	}

	frame[0] = 0

	// 79 ones = odd, should fail
	if pv.ValidateParity(frame) {
		t.Error("expected odd parity (79 ones) to fail")
	}
}

func TestParityValidator_ValidateFrameLength(t *testing.T) {
	pv := NewParityValidator()

	frame := make([]int, 80)
	if !pv.ValidateFrameLength(frame) {
		t.Error("expected 80-bit frame to pass")
	}

	shortFrame := make([]int, 40)
	if pv.ValidateFrameLength(shortFrame) {
		t.Error("expected 40-bit frame to fail")
	}
}

func TestParityValidator_HasValidSync(t *testing.T) {
	pv := NewParityValidator()

	frame := make([]int, 80)
	for i := 0; i < 64; i++ {
		frame[i] = 0
	}
	frame[64] = 0
	frame[65] = 0
	frame[66] = 1
	frame[67] = 1
	frame[68] = 1
	frame[69] = 1
	frame[70] = 1
	frame[71] = 1
	frame[72] = 1
	frame[73] = 1
	frame[74] = 1
	frame[75] = 1
	frame[76] = 1
	frame[77] = 1
	frame[78] = 0
	frame[79] = 1

	if !pv.HasValidSync(frame) {
		t.Error("expected valid sync to pass")
	}

	invalidFrame := make([]int, 80)
	if pv.HasValidSync(invalidFrame) {
		t.Error("expected invalid sync to fail")
	}
}

func TestSyncDetector(t *testing.T) {
	sd := NewSyncDetector()

	bits := make([]int, 80)
	// First 16 bits are the sync word: 0011111111111101
	bits[0] = 0
	bits[1] = 0
	bits[2] = 1
	bits[3] = 1
	bits[4] = 1
	bits[5] = 1
	bits[6] = 1
	bits[7] = 1
	bits[8] = 1
	bits[9] = 1
	bits[10] = 1
	bits[11] = 1
	bits[12] = 1
	bits[13] = 1
	bits[14] = 0
	bits[15] = 1

	offset, found, confidence := sd.FindSyncWithConfidence(bits)

	if !found {
		t.Error("expected sync to be found")
	}
	if offset != 0 {
		t.Errorf("expected offset 0, got %d", offset)
	}
	if confidence < 0.8 {
		t.Errorf("expected confidence > 0.8, got %f", confidence)
	}
}

func TestSyncDetector_FindPartialSync(t *testing.T) {
	sd := NewSyncDetector()

	bits := make([]int, 100)
	for i := 0; i < 100; i++ {
		bits[i] = 0
	}

	frame := sd.FindPartialSync(bits)

	if frame != nil && len(frame) != 80 {
		t.Errorf("expected 80-bit frame or nil, got %d", len(frame))
	}
}

func TestParityValidator_CheckEnabled(t *testing.T) {
	pv := NewParityValidator()

	// Frame with valid sync but odd parity
	frame := make([]int, 80)
	// Set sync word: 0011111111111101
	// Sync has 3 zeros (positions 0, 1, 14 in the 16-bit sync word)
	frame[64] = 0
	frame[65] = 0
	frame[66] = 1
	frame[67] = 1
	frame[68] = 1
	frame[69] = 1
	frame[70] = 1
	frame[71] = 1
	frame[72] = 1
	frame[73] = 1
	frame[74] = 1
	frame[75] = 1
	frame[76] = 1
	frame[77] = 1
	frame[78] = 0
	frame[79] = 1
	// Sync has 3 zeros, need payload zeros to be odd for total to be even (valid)
	// or payload zeros to be even for total to be odd (invalid)
	// Current payload has 0 ones, 64 zeros (even), total zeros = 67 (odd) -> parity fails

	if pv.ValidateFrame(frame) {
		t.Error("expected frame with odd parity to fail")
	}

	// Disable parity checking
	pv.SetCheckEnabled(false)
	if !pv.ValidateFrame(frame) {
		t.Error("expected frame to pass with parity checking disabled")
	}
}

func TestFrameAligner_LargeBuffer(t *testing.T) {
	fa := NewFrameAligner()

	// Fill buffer past maxBufferBits
	largeBits := make([]int, 2000)
	fa.ProcessBits(largeBits)

	if fa.BufferLength() > maxBufferBits {
		t.Errorf("expected buffer to be truncated, got %d which is > %d", fa.BufferLength(), maxBufferBits)
	}
	if fa.BufferLength() != minTailBits {
		t.Errorf("expected buffer length %d, got %d", minTailBits, fa.BufferLength())
	}
}
