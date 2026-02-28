package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"goltclib/internal/audio"
	"goltclib/internal/decoder"
	"goltclib/internal/ltc"
	"goltclib/internal/output"
)

func main() {
	listDevices := flag.Bool("list", false, "List available audio input devices")
	deviceID := flag.String("device", "", "Audio input device ID (use -list to see available)")
	sampleRateFlag := flag.Int("samplerate", 48000, "Audio sample rate in Hz")
	fpsFlag := flag.Float64("fps", 0, "Expected frame rate (24, 25, 29.97, 30). 0 for auto-detect")
	jsonOutput := flag.String("json", "", "Write JSON output to file (use - for stdout)")
	udpAddr := flag.String("udp", "", "Send timecode via UDP (host:port)")
	udpFormat := flag.String("udp-format", "json", "UDP payload format: json or binary")
	oscHost := flag.String("osc-host", "", "Send timecode via OSC to host")
	oscPort := flag.Int("osc-port", 9000, "OSC destination port")
	oscAddr := flag.String("osc-addr", "/timecode", "OSC address pattern")
	flag.Parse()

	fmt.Println("LTC Timecode Decoder")
	fmt.Println("====================")
	fmt.Println()

	if *listDevices {
		devices, err := audio.ListDevices()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error listing devices: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Available audio input devices:")
		fmt.Println()
		for _, d := range devices {
			marker := ""
			if d.IsDefault {
				marker = " (default)"
			}
			fmt.Printf("  ID: %s%s\n", d.ID, marker)
			fmt.Printf("      Name: %s\n", d.Name)
			fmt.Println()
		}
		return
	}

	sampleRate := *sampleRateFlag
	channels := 1

	var outputs []output.Output

	d := decoder.NewDecoder(decoder.DecoderConfig{
		SampleRate: sampleRate,
		FrameRate:  *fpsFlag,
		OnTimecode: func(tc ltc.Timecode) {
			for _, out := range outputs {
				if err := out.Write(tc); err != nil {
					fmt.Fprintf(os.Stderr, "Output error: %v\n", err)
				}
			}
		},
	})

	// Terminal output is always active
	disp := output.NewTerminalOutputWithUnstable(d)
	outputs = append(outputs, disp)
	defer disp.Close()

	// JSON file output
	if *jsonOutput != "" {
		var w io.Writer
		if *jsonOutput == "-" {
			w = os.Stdout
		} else {
			f, err := os.Create(*jsonOutput)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating JSON output file: %v\n", err)
				os.Exit(1)
			}
			defer f.Close()
			w = f
		}
		jsonOut := output.NewJSONOutput(w)
		outputs = append(outputs, jsonOut)
	}

	// UDP output
	if *udpAddr != "" {
		udpOut, err := output.NewUDPOutput(output.UDPConfig{
			Address: *udpAddr,
			Format:  *udpFormat,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating UDP output: %v\n", err)
			os.Exit(1)
		}
		outputs = append(outputs, udpOut)
		defer udpOut.Close()
	}

	// OSC output
	if *oscHost != "" {
		oscOut, err := output.NewOSCOutput(output.OSCConfig{
			Address: *oscAddr,
			Host:    *oscHost,
			Port:    *oscPort,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating OSC output: %v\n", err)
			os.Exit(1)
		}
		outputs = append(outputs, oscOut)
		defer oscOut.Close()
	}

	// Display active outputs on startup
	fmt.Printf("Sample rate: %d Hz\n", sampleRate)
	if *fpsFlag > 0 {
		fmt.Printf("Frame rate: %.2f fps (fixed)\n", *fpsFlag)
	} else {
		fmt.Println("Frame rate: auto-detect")
	}
	if *udpAddr != "" {
		fmt.Printf("UDP output: %s (%s)\n", *udpAddr, *udpFormat)
	}
	if *oscHost != "" {
		fmt.Printf("OSC output: %s:%d %s\n", *oscHost, *oscPort, *oscAddr)
	}
	if *jsonOutput != "" {
		fmt.Printf("JSON output: %s\n", *jsonOutput)
	}
	fmt.Println()

	audioCfg := audio.AudioConfig{
		SampleRate: sampleRate,
		Channels:   channels,
		Format:     audio.FormatF32,
		OnData: func(samples []float32) {
			d.ProcessSamples(samples)
		},
	}

	if *deviceID != "" {
		devices, err := audio.ListDevices()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error listing devices to match substring: %v\n", err)
			os.Exit(1)
		}

		matchedID, found, matchedName := matchDeviceID(devices, *deviceID)
		if !found {
			fmt.Fprintf(os.Stderr, "Warning: Could not find audio device matching %q, using default\n", *deviceID)
		} else {
			fmt.Printf("Matched %q to device %q (%s)\n", *deviceID, matchedName, matchedID)
			// TODO: Fix cgo pointer issue with custom device selection in malgo
			audioCfg.DeviceID = matchedID
		}
	}

	a, err := audio.NewAudioDevice(audioCfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating audio device: %v\n", err)
		os.Exit(1)
	}
	defer a.Close()

	fmt.Println("Starting audio capture...")
	if err := a.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting audio: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Listening for LTC signal...")
	fmt.Println("Press Ctrl+C to exit")
	fmt.Println()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case err := <-a.Errors():
			fmt.Fprintf(os.Stderr, "Audio error: %v\n", err)
		case <-sigChan:
			fmt.Println("\nShutting down...")
			a.Stop()
			return
		}
	}
}

func matchDeviceID(devices []audio.DeviceInfo, input string) (string, bool, string) {
	for _, d := range devices {
		if d.ID == input {
			return d.ID, true, d.Name
		}
	}

	searchStr := strings.ToLower(input)
	for _, d := range devices {
		if strings.Contains(strings.ToLower(d.Name), searchStr) || strings.Contains(strings.ToLower(d.ID), searchStr) {
			return d.ID, true, d.Name
		}
	}

	return input, false, ""
}
