package audio

import (
	"fmt"

	"github.com/gen2brain/malgo"
)

// AudioError describes a capture error with context.
type AudioError struct {
	Type           string
	SamplePosition uint32
	Details        error
}

// Error returns the formatted audio error.
func (e *AudioError) Error() string {
	return fmt.Sprintf("audio error [%s] at sample %d: %v", e.Type, e.SamplePosition, e.Details)
}

// AudioCapture defines the behavior of an audio capture device.
type AudioCapture interface {
	Start() error
	Stop()
	Close()
	OnData(func([]float32))
	SampleRate() int
	IsRunning() bool
	Errors() <-chan error
}

// AudioConfig configures audio capture settings.
type AudioConfig struct {
	SampleRate int
	Channels   int
	DeviceID   string
	Format     FormatType
	OnData     func([]float32)
}

// DeviceInfo describes an audio input device.
type DeviceInfo struct {
	ID          string
	Name        string
	IsDefault   bool
	SampleRates []int
	Channels    int
}

// FormatType identifies a sample format.
type FormatType int

const (
	// FormatS16 represents 16-bit signed integer samples.
	FormatS16 FormatType = iota
	// FormatS24 represents 24-bit signed integer samples.
	FormatS24
	// FormatS32 represents 32-bit signed integer samples.
	FormatS32
	// FormatF32 represents 32-bit float samples.
	FormatF32
	// FormatU8 represents 8-bit unsigned integer samples.
	FormatU8
)

// MalgoFormat converts FormatType to a malgo format.
func (f FormatType) MalgoFormat() malgo.FormatType {
	switch f {
	case FormatS16:
		return malgo.FormatS16
	case FormatS24:
		return malgo.FormatS24
	case FormatS32:
		return malgo.FormatS32
	case FormatF32:
		return malgo.FormatF32
	case FormatU8:
		return malgo.FormatU8
	default:
		return malgo.FormatF32
	}
}

var supportedSampleRates = []int{
	8000, 11025, 16000, 22050, 32000, 44100, 48000,
	88200, 96000, 176400, 192000,
}

// SupportedSampleRates returns the supported sample rates.
func SupportedSampleRates() []int {
	result := make([]int, len(supportedSampleRates))
	copy(result, supportedSampleRates)
	return result
}

// IsValidSampleRate reports whether a rate is supported.
func IsValidSampleRate(rate int) bool {
	for _, r := range supportedSampleRates {
		if r == rate {
			return true
		}
	}
	return false
}
