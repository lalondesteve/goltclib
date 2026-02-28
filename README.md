# goltclib

`goltclib` is a real-time Linear Timecode (LTC) audio decoder written in pure Go. It decodes Manchester-biphase encoded audio signals to extract SMPTE/EBU timecode in real-time. 

Unlike other libraries that focus on processing audio files, `goltclib` is built specifically for **live audio input** streams, providing low-latency timecode extraction from system audio interfaces.

## Features

- **Real-time LTC Decoding:** Extracts SMPTE/EBU timecode directly from live audio streams.
- **Cross-Platform Audio Capture:** Uses [malgo](https://github.com/gen2brain/malgo) (miniaudio) for native audio capture on macOS, Linux, and Windows.
- **Auto-Framerate Detection:** Automatically detects standard framerates (24, 25, 29.97 DF, 30 fps).
- **Timecode Parsing:** Full extraction of `HH:MM:SS:FF`, Drop-Frame flag, Color-Frame flag, and 32-bit User Bits.
- **Pure Go Core:** The signal processing and decoding pipeline is written entirely in Go.

## Installation

To use `goltclib` as a library in your own Go project:

```bash
go get github.com/yourusername/goltclib
```
*(Note: Replace the URL with your actual repository path)*

## Library Usage

`goltclib` provides a simple top-level API for integrating LTC decoding into any Go application. 

Here is a complete example of capturing default audio input and decoding timecode in real-time:

```go
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"goltclib"
)

func main() {
	sampleRate := 48000
	channels := 1

	// 1. Create the decoder
	decoder := goltclib.NewDecoder(goltclib.DecoderConfig{
		SampleRate: sampleRate,
		OnTimecode: func(tc goltclib.Timecode) {
			// This callback fires every time a valid frame is decoded
			fmt.Printf("Timecode: %s (Drop-Frame: %v, UserBits: %v)\n", tc.String(), tc.DropFrame, tc.UserBits)
		},
	})

	// 2. Configure audio capture
	audioCfg := goltclib.AudioConfig{
		SampleRate: sampleRate,
		Channels:   channels,
		OnData: func(samples []float32) {
			// Feed live audio samples directly into the decoder
			decoder.ProcessSamples(samples)
		},
	}

	// 3. Initialize and start the audio device
	device, err := goltclib.NewAudioDevice(audioCfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating audio device: %v\n", err)
		os.Exit(1)
	}
	defer device.Close()

	fmt.Println("Starting audio capture. Listening for LTC...")
	if err := device.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting audio: %v\n", err)
		os.Exit(1)
	}

	// Wait for interrupt signal to exit gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	device.Stop()
}
```

### Listing Audio Devices

You can list available audio devices if you need to capture from a specific interface:

```go
devices, err := goltclib.ListDevices()
if err != nil {
    panic(err)
}

for _, d := range devices {
    fmt.Printf("Device: %s (ID: %s)\n", d.Name, d.ID)
}

// Then set the DeviceID in AudioConfig
// audioCfg.DeviceID = devices[0].ID
```

## CLI Tool

This repository also includes a standalone command-line application that displays live timecode in the terminal.

### Running the CLI

```bash
go run ./cmd/goltclib
```

To list available audio devices:
```bash
go run ./cmd/goltclib -list
```

To specify an audio input device by ID:
```bash
go run ./cmd/goltclib -device "your-device-id"
```

## Acknowledgments

- The decoding algorithm and state machine principles are inspired by the excellent [libltc](https://x42.github.io/libltc/) POSIX-C library.
- Audio capture is powered by [malgo](https://github.com/gen2brain/malgo).
