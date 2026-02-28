# 10 - Add CLI Flags for Output Format and Sample Rate

## Priority: MEDIUM (usability)
## Depends on: 02 (UDP/OSC fixes), 07 (TerminalOutput io.Writer refactor)
## Estimated effort: Medium

---

## Problem

The CLI in `cmd/goltclib/main.go` hardcodes:
- Sample rate to 48000 (line 46)
- Output to terminal only (line 49)
- No way to enable JSON, UDP, or OSC output despite those modules existing

---

## Changes required

**File: `cmd/goltclib/main.go`**

### 1. Add new flags

```go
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
    ...
}
```

### 2. Use sampleRate flag

Replace `sampleRate := 48000` with:
```go
sampleRate := *sampleRateFlag
```

### 3. Build output list

After flag parsing and device setup, build a list of active outputs:

```go
var outputs []output.Output

// Terminal output is always active
disp := output.NewTerminalOutput()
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
```

### 4. Fan out timecode to all outputs

Update the decoder's `OnTimecode` callback to write to all outputs:
```go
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
```

### 5. Add imports

Add `"io"` to the import block (if not already present).

### 6. Display active outputs on startup

After setting up outputs, print what's active:
```go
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
```

---

## Verification

```bash
go build ./cmd/goltclib/
go vet ./cmd/goltclib/
go test ./cmd/goltclib/ -v

# Manual smoke tests:
./cmd/goltclib/goltclib -list
./cmd/goltclib/goltclib -help
```

Verify `-help` shows all new flags with descriptions.
