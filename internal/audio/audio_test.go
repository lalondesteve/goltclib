package audio

import (
	"testing"
)

func TestConvertSample(t *testing.T) {
	tests := []struct {
		name     string
		format   FormatType
		input    []byte
		expected float32
	}{
		{
			name:     "FormatU8 zero value",
			format:   FormatU8,
			input:    []byte{0x80},
			expected: 0.0,
		},
		{
			name:     "FormatU8 max value",
			format:   FormatU8,
			input:    []byte{0xFF},
			expected: 0.9921875, // (255-128)/128
		},
		{
			name:     "FormatU8 min value",
			format:   FormatU8,
			input:    []byte{0x00},
			expected: -1.0,
		},
		{
			name:     "FormatS16 zero",
			format:   FormatS16,
			input:    []byte{0x00, 0x00},
			expected: 0.0,
		},
		{
			name:     "FormatS16 half positive",
			format:   FormatS16,
			input:    []byte{0x00, 0x40}, // 16384 in little endian
			expected: 0.5,
		},
		{
			name:     "FormatS24 zero",
			format:   FormatS24,
			input:    []byte{0x00, 0x00, 0x00},
			expected: 0.0,
		},
		{
			name:     "FormatS32 zero",
			format:   FormatS32,
			input:    []byte{0x00, 0x00, 0x00, 0x00},
			expected: 0.0,
		},
		{
			name:     "FormatF32 valid float 1.0",
			format:   FormatF32,
			input:    []byte{0x00, 0x00, 0x80, 0x3f},
			expected: 1.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := convertSample(tc.input, tc.format)
			if got != tc.expected {
				t.Errorf("convertSample(%x, %v) = %v; want %v", tc.input, tc.format, got, tc.expected)
			}
		})
	}
}

func TestFloat32FromBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected float32
	}{
		{
			name:     "valid float 1.0",
			input:    []byte{0x00, 0x00, 0x80, 0x3f},
			expected: 1.0,
		},
		{
			name:     "valid float -1.0",
			input:    []byte{0x00, 0x00, 0x80, 0xbf},
			expected: -1.0,
		},
		{
			name:     "valid float 0.0",
			input:    []byte{0x00, 0x00, 0x00, 0x00},
			expected: 0.0,
		},
		{
			name:     "too short",
			input:    []byte{0x00, 0x00, 0x00},
			expected: 0.0,
		},
		{
			name:     "empty",
			input:    []byte{},
			expected: 0.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := float32FromBytes(tc.input)
			if got != tc.expected {
				t.Errorf("float32FromBytes(%x) = %v; want %v", tc.input, got, tc.expected)
			}
		})
	}
}
