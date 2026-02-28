package goltclib

import (
	"goltclib/internal/audio"
	"goltclib/internal/decoder"
	"goltclib/internal/ltc"
)

// Timecode represents a decoded SMPTE/EBU timecode.
type Timecode = ltc.Timecode

// SignalLevel categorizes signal strength.
type SignalLevel = ltc.SignalLevel

const (
	// SignalLevelNone indicates no usable signal.
	SignalLevelNone = ltc.SignalLevelNone
	// SignalLevelWeak indicates a weak signal.
	SignalLevelWeak = ltc.SignalLevelWeak
	// SignalLevelGood indicates a strong signal.
	SignalLevelGood = ltc.SignalLevelGood
	// SignalLevelClipping indicates a clipping signal.
	SignalLevelClipping = ltc.SignalLevelClipping
)

// Decoder is a real-time LTC audio decoder.
type Decoder = decoder.Decoder

// DecoderConfig configures the LTC decoder.
type DecoderConfig = decoder.DecoderConfig

// NewDecoder creates a new LTC decoder.
func NewDecoder(cfg DecoderConfig) *Decoder {
	return decoder.NewDecoder(cfg)
}

// AudioConfig configures the audio capture device.
type AudioConfig = audio.AudioConfig

// FormatType represents an audio sample format.
type FormatType = audio.FormatType

const (
	// FormatS16 represents 16-bit signed integer audio samples.
	FormatS16 = audio.FormatS16
	// FormatS24 represents 24-bit signed integer audio samples.
	FormatS24 = audio.FormatS24
	// FormatS32 represents 32-bit signed integer audio samples.
	FormatS32 = audio.FormatS32
	// FormatF32 represents 32-bit float audio samples.
	FormatF32 = audio.FormatF32
	// FormatU8 represents 8-bit unsigned integer audio samples.
	FormatU8 = audio.FormatU8
)

// AudioCapture interface defines the audio capture behavior.
type AudioCapture = audio.AudioCapture

// AudioDevice represents an audio capture device implementation.
type AudioDevice = audio.AudioDevice

// DeviceInfo represents an available audio input device.
type DeviceInfo = audio.DeviceInfo

// ListDevices lists all available audio input devices.
func ListDevices() ([]DeviceInfo, error) {
	return audio.ListDevices()
}

// GetDefaultInputDevice gets the default audio input device.
func GetDefaultInputDevice() (DeviceInfo, error) {
	return audio.GetDefaultInputDevice()
}

// NewAudioDevice creates a new audio capture device.
func NewAudioDevice(cfg AudioConfig) (*AudioDevice, error) {
	return audio.NewAudioDevice(cfg)
}
