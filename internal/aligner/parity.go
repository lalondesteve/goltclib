package aligner

// ParityValidator validates LTC frame parity and sync.
type ParityValidator struct {
	checkEnabled bool
}

// NewParityValidator constructs a ParityValidator with parity checking enabled.
func NewParityValidator() *ParityValidator {
	return &ParityValidator{
		checkEnabled: true,
	}
}

// ValidateParity verifies even parity across the frame bits.
func (p *ParityValidator) ValidateParity(frame []int) bool {
	if len(frame) != 80 {
		return false
	}

	zeroCount := 0
	for _, b := range frame {
		if b == 0 {
			zeroCount++
		}
	}

	return zeroCount%2 == 0
}

// CountZeros counts zero bits in the frame.
func (p *ParityValidator) CountZeros(frame []int) int {
	count := 0
	for _, b := range frame {
		if b == 0 {
			count++
		}
	}
	return count
}

// CountOnes counts one bits in the frame.
func (p *ParityValidator) CountOnes(frame []int) int {
	count := 0
	for _, b := range frame {
		if b == 1 {
			count++
		}
	}
	return count
}

// ValidateFrameLength verifies the frame length is 80 bits.
func (p *ParityValidator) ValidateFrameLength(frame []int) bool {
	return len(frame) == FrameBits
}

// HasValidSync verifies the frame contains the forward sync word at the end.
func (p *ParityValidator) HasValidSync(frame []int) bool {
	if len(frame) < 16 {
		return false
	}

	syncStart := 64
	expectedFirst8 := []int{0, 0, 1, 1, 1, 1, 1, 1}
	expectedLast8 := []int{1, 1, 1, 1, 1, 1, 0, 1}

	for i := 0; i < 8; i++ {
		if frame[syncStart+i] != expectedFirst8[i] {
			return false
		}
	}

	for i := 0; i < 8; i++ {
		if frame[syncStart+8+i] != expectedLast8[i] {
			return false
		}
	}

	return true
}

// ValidateFrame validates length, sync word, and parity.
func (p *ParityValidator) ValidateFrame(frame []int) bool {
	if !p.ValidateFrameLength(frame) {
		return false
	}

	if !p.HasValidSync(frame) {
		return false
	}

	if p.checkEnabled {
		return p.ValidateParity(frame)
	}
	return true
}

// SetCheckEnabled enables or disables parity checking.
func (p *ParityValidator) SetCheckEnabled(enabled bool) {
	p.checkEnabled = enabled
}

// IsCheckEnabled reports whether parity checking is enabled.
func (p *ParityValidator) IsCheckEnabled() bool {
	return p.checkEnabled
}
