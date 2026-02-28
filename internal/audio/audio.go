package audio

// #include <stdlib.h>
import "C"

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/gen2brain/malgo"
)

// AudioDevice manages real-time audio capture.
type AudioDevice struct {
	context  *malgo.AllocatedContext
	device   *malgo.Device
	onData   func([]float32)
	onDataMu sync.RWMutex
	config   AudioConfig
	running  atomic.Bool
	errChan  chan error
	deviceID unsafe.Pointer // C-allocated device ID
}

// NewAudioDevice initializes a new audio capture device.
func NewAudioDevice(cfg AudioConfig) (*AudioDevice, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to init context: %w", err)
	}

	deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
	deviceConfig.Capture.Format = cfg.Format.MalgoFormat()
	deviceConfig.Capture.Channels = uint32(cfg.Channels)
	deviceConfig.SampleRate = uint32(cfg.SampleRate)

	var deviceIDPtr unsafe.Pointer
	if cfg.DeviceID != "" {
		deviceID, err := parseDeviceID(cfg.DeviceID)
		if err != nil {
			return nil, err
		}
		deviceIDPtr = deviceID.Pointer()
		if deviceIDPtr == nil {
			return nil, fmt.Errorf("failed to allocate device ID")
		}
		deviceConfig.Capture.DeviceID = deviceIDPtr
	}

	a := &AudioDevice{
		context:  ctx,
		config:   cfg,
		onData:   cfg.OnData,
		errChan:  make(chan error, 100),
		deviceID: deviceIDPtr,
	}

	deviceCallbacks := malgo.DeviceCallbacks{
		Data: a.onDeviceData,
	}

	device, err := malgo.InitDevice(ctx.Context, deviceConfig, deviceCallbacks)
	if err != nil {
		ctx.Free()
		return nil, fmt.Errorf("failed to create device: %w", err)
	}

	a.device = device

	return a, nil
}

func parseDeviceID(id string) (malgo.DeviceID, error) {
	var deviceID malgo.DeviceID
	// The id string could be shorter than malgo.DeviceID size (256 bytes)
	// We just copy what we have.
	if len(id) > len(deviceID) {
		return deviceID, fmt.Errorf("invalid device ID length: too long")
	}
	copy(deviceID[:], id)
	return deviceID, nil
}

func bytesPerSample(f FormatType) int {
	switch f {
	case FormatU8:
		return 1
	case FormatS16:
		return 2
	case FormatS24:
		return 3
	case FormatS32, FormatF32:
		return 4
	default:
		return 4
	}
}

func convertSample(b []byte, f FormatType) float32 {
	if len(b) < bytesPerSample(f) {
		return 0
	}
	switch f {
	case FormatU8:
		return (float32(b[0]) - 128.0) / 128.0
	case FormatS16:
		return float32(int16(binary.LittleEndian.Uint16(b))) / 32768.0
	case FormatS24:
		val := int32(b[0]) | int32(b[1])<<8 | int32(b[2])<<16
		if val&0x800000 != 0 {
			val |= -16777216 // Sign-extend
		}
		return float32(val) / 8388608.0
	case FormatS32:
		return float32(int32(binary.LittleEndian.Uint32(b))) / 2147483648.0
	case FormatF32:
		return float32FromBytes(b)
	default:
		return float32FromBytes(b)
	}
}

func (a *AudioDevice) onDeviceData(pOutputSample, pInputSamples []byte, framecount uint32) {
	a.onDataMu.RLock()
	cb := a.onData
	a.onDataMu.RUnlock()

	if cb == nil {
		return
	}

	bps := uint32(bytesPerSample(a.config.Format))
	sampleCount := framecount * uint32(a.config.Channels)
	samples := make([]float32, sampleCount)

	for i := uint32(0); i < sampleCount; i++ {
		offset := i * bps
		if offset+bps > uint32(len(pInputSamples)) {
			select {
			case a.errChan <- &AudioError{
				Type:           "buffer_underrun",
				SamplePosition: i,
				Details:        fmt.Errorf("expected at least %d bytes, got %d", offset+bps, len(pInputSamples)),
			}:
			default:
			}
			break
		}
		samples[i] = convertSample(pInputSamples[offset:offset+bps], a.config.Format)
	}

	cb(samples)
}

// Errors returns a channel of audio capture errors.
func (a *AudioDevice) Errors() <-chan error {
	return a.errChan
}

func float32FromBytes(b []byte) float32 {
	if len(b) < 4 {
		return 0
	}
	bits := binary.LittleEndian.Uint32(b)
	return math.Float32frombits(bits)
}

// Start begins audio capture.
func (a *AudioDevice) Start() error {
	if err := a.device.Start(); err != nil {
		return fmt.Errorf("failed to start device: %w", err)
	}
	a.running.Store(true)
	return nil
}

// Stop halts audio capture.
func (a *AudioDevice) Stop() {
	a.device.Stop()
	a.running.Store(false)
}

// Close releases audio resources.
func (a *AudioDevice) Close() {
	if a.device != nil {
		a.device.Uninit()
	}
	if a.deviceID != nil {
		C.free(a.deviceID)
		a.deviceID = nil
	}
	if a.context != nil {
		a.context.Free()
	}
}

// OnData sets the audio callback for captured samples.
func (a *AudioDevice) OnData(callback func([]float32)) {
	a.onDataMu.Lock()
	a.onData = callback
	a.onDataMu.Unlock()
}

// SampleRate returns the configured sample rate.
func (a *AudioDevice) SampleRate() int {
	return a.config.SampleRate
}

// IsRunning reports whether the device is capturing audio.
func (a *AudioDevice) IsRunning() bool {
	return a.running.Load()
}
