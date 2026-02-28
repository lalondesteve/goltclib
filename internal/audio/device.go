package audio

import (
	"fmt"

	"github.com/gen2brain/malgo"
)

// ListDevices returns the available audio input devices.
func ListDevices() ([]DeviceInfo, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to init context: %w", err)
	}
	defer ctx.Free()

	malgoDevices, err := ctx.Devices(malgo.Capture)
	if err != nil {
		return nil, fmt.Errorf("failed to get devices: %w", err)
	}

	devices := make([]DeviceInfo, 0, len(malgoDevices))
	for _, d := range malgoDevices {
		id := string(d.ID[:])
		id = trimTrailingZeros(id)

		info, err := ctx.DeviceInfo(malgo.Capture, d.ID, malgo.Shared)
		var sampleRates []int
		var channels int
		if err != nil {
			devices = append(devices, DeviceInfo{
				ID:          id,
				Name:        d.Name(),
				IsDefault:   d.IsDefault == 1,
				SampleRates: sampleRates,
				Channels:    channels,
			})
			continue
		}
		if len(info.Formats) > 0 {
			channels = int(info.Formats[0].Channels)
			sampleRates = make([]int, 0, len(info.Formats))
			seen := make(map[int]bool)
			for _, f := range info.Formats {
				sr := int(f.SampleRate)
				if !seen[sr] {
					seen[sr] = true
					sampleRates = append(sampleRates, sr)
				}
			}
		}

		devices = append(devices, DeviceInfo{
			ID:          id,
			Name:        d.Name(),
			IsDefault:   d.IsDefault == 1,
			SampleRates: sampleRates,
			Channels:    channels,
		})
	}

	return devices, nil
}

// GetDefaultInputDevice returns the system default audio input device.
func GetDefaultInputDevice() (DeviceInfo, error) {
	devices, err := ListDevices()
	if err != nil {
		return DeviceInfo{}, fmt.Errorf("failed to list devices: %w", err)
	}

	for _, d := range devices {
		if d.IsDefault {
			return d, nil
		}
	}

	if len(devices) == 0 {
		return DeviceInfo{}, fmt.Errorf("no audio input devices available")
	}

	return devices[0], nil
}

// GetDeviceInfo finds a device by ID within a list.
func GetDeviceInfo(devices []DeviceInfo, id string) (DeviceInfo, error) {
	for _, d := range devices {
		if d.ID == id {
			return d, nil
		}
	}
	return DeviceInfo{}, fmt.Errorf("device not found: %s", id)
}

func trimTrailingZeros(s string) string {
	for len(s) > 0 && s[len(s)-1] == 0 {
		s = s[:len(s)-1]
	}
	return s
}
