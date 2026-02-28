# Codebase complete review plan for refactor-ready analysis

**Session ID:** ses_35e210960ffeMtL4l4a8pJIv0i
**Created:** 2/28/2026, 1:31:09 AM
**Updated:** 2/28/2026, 1:48:04 AM

---

## User

can we run a complete code review of this codebase? It is still not public and all refactoring is still on the table 

---

## Assistant (Plan · claude-opus-4-6 · 169.8s)



I'll conduct a thorough code review of the codebase. Let me start by exploring the project structure and reading through all the code.

**Tool: task**

**Input:**
```json
{
  "description": "Explore codebase structure",
  "prompt": "Explore the codebase at /home/steve/goltclib thoroughly. I need:\n\n1. The complete directory tree structure\n2. List all .go files with their paths\n3. List all config files (go.mod, go.sum, Makefile, Dockerfile, etc.)\n4. List any test files\n5. List any documentation files\n\nReturn the full directory listing and file paths.",
  "subagent_type": "explore"
}
```

**Output:**
```
task_id: ses_35e20f484ffeazR8vc33vRJKg3 (for resuming to continue this task if needed)

<task_result>
Here is the complete exploration of the `/home/steve/goltclib` codebase:

---

## 1. Complete Directory Tree Structure

```
/home/steve/goltclib/
├── .git/
├── cmd/
│   └── goltclib/
│       ├── main.go
│       └── main_test.go
├── internal/
│   ├── aligner/
│   │   ├── aligner.go
│   │   ├── aligner_test.go
│   │   ├── parity.go
│   │   └── sync.go
│   ├── audio/
│   │   ├── audio.go
│   │   ├── audio_test.go
│   │   ├── device.go
│   │   └── types.go
│   ├── decoder/
│   │   ├── confidence.go
│   │   ├── decoder.go
│   │   ├── decoder_bench_test.go
│   │   ├── decoder_concurrent_test.go
│   │   ├── decoder_test.go
│   │   └── integration_test.go
│   ├── ltc/
│   │   ├── timecode.go
│   │   └── timecode_test.go
│   ├── network/
│   │   (empty)
│   ├── output/
│   │   ├── json.go
│   │   ├── osc.go
│   │   ├── output_test.go
│   │   ├── status.go
│   │   ├── terminal.go
│   │   ├── types.go
│   │   └── udp.go
│   ├── parser/
│   │   ├── bcd.go
│   │   ├── flags.go
│   │   ├── parser.go
│   │   ├── parser_test.go
│   │   └── userbits.go
│   ├── signal/
│   │   ├── processor.go
│   │   ├── quality.go
│   │   ├── signal_test.go
│   │   └── threshold.go
│   └── tracker/
│       ├── clock.go
│       ├── framerate.go
│       ├── tracker_test.go
│       └── transition.go
├── AGENTS.md
├── README.md
├── plan-fixes.md
├── go.mod
├── go.sum
├── goltclib           (binary)
├── goltclib.go
├── goltclib_test.go
└── main               (binary)
```

---

## 2. All .go Source Files (27 files)

| # | Absolute Path |
|---|---|
| 1 | `/home/steve/goltclib/goltclib.go` |
| 2 | `/home/steve/goltclib/cmd/goltclib/main.go` |
| 3 | `/home/steve/goltclib/internal/aligner/aligner.go` |
| 4 | `/home/steve/goltclib/internal/aligner/parity.go` |
| 5 | `/home/steve/goltclib/internal/aligner/sync.go` |
| 6 | `/home/steve/goltclib/internal/audio/audio.go` |
| 7 | `/home/steve/goltclib/internal/audio/device.go` |
| 8 | `/home/steve/goltclib/internal/audio/types.go` |
| 9 | `/home/steve/goltclib/internal/decoder/confidence.go` |
| 10 | `/home/steve/goltclib/internal/decoder/decoder.go` |
| 11 | `/home/steve/goltclib/internal/ltc/timecode.go` |
| 12 | `/home/steve/goltclib/internal/output/json.go` |
| 13 | `/home/steve/goltclib/internal/output/osc.go` |
| 14 | `/home/steve/goltclib/internal/output/status.go` |
| 15 | `/home/steve/goltclib/internal/output/terminal.go` |
| 16 | `/home/steve/goltclib/internal/output/types.go` |
| 17 | `/home/steve/goltclib/internal/output/udp.go` |
| 18 | `/home/steve/goltclib/internal/parser/bcd.go` |
| 19 | `/home/steve/goltclib/internal/parser/flags.go` |
| 20 | `/home/steve/goltclib/internal/parser/parser.go` |
| 21 | `/home/steve/goltclib/internal/parser/userbits.go` |
| 22 | `/home/steve/goltclib/internal/signal/processor.go` |
| 23 | `/home/steve/goltclib/internal/signal/quality.go` |
| 24 | `/home/steve/goltclib/internal/signal/threshold.go` |
| 25 | `/home/steve/goltclib/internal/tracker/clock.go` |
| 26 | `/home/steve/goltclib/internal/tracker/framerate.go` |
| 27 | `/home/steve/goltclib/internal/tracker/transition.go` |

---

## 3. Config / Build Files (2 files)

| # | Absolute Path | Type |
|---|---|---|
| 1 | `/home/steve/goltclib/go.mod` | Go module definition |
| 2 | `/home/steve/goltclib/go.sum` | Go dependency checksums |

No Makefile, Dockerfile, docker-compose, .yaml, .toml, .json, or .env files were found.

---

## 4. Test Files (13 files)

| # | Absolute Path |
|---|---|
| 1 | `/home/steve/goltclib/goltclib_test.go` |
| 2 | `/home/steve/goltclib/cmd/goltclib/main_test.go` |
| 3 | `/home/steve/goltclib/internal/aligner/aligner_test.go` |
| 4 | `/home/steve/goltclib/internal/audio/audio_test.go` |
| 5 | `/home/steve/goltclib/internal/decoder/decoder_test.go` |
| 6 | `/home/steve/goltclib/internal/decoder/decoder_bench_test.go` |
| 7 | `/home/steve/goltclib/internal/decoder/decoder_concurrent_test.go` |
| 8 | `/home/steve/goltclib/internal/decoder/integration_test.go` |
| 9 | `/home/steve/goltclib/internal/ltc/timecode_test.go` |
| 10 | `/home/steve/goltclib/internal/output/output_test.go` |
| 11 | `/home/steve/goltclib/internal/parser/parser_test.go` |
| 12 | `/home/steve/goltclib/internal/signal/signal_test.go` |
| 13 | `/home/steve/goltclib/internal/tracker/tracker_test.go` |

Every package except `network` (which is empty) has at least one test file. The `decoder` package is the most heavily tested with 4 test files (unit, bench, concurrent, and integration).

---

## 5. Documentation Files (3 files)

| # | Absolute Path | Description |
|---|---|---|
| 1 | `/home/steve/goltclib/README.md` | Project README |
| 2 | `/home/steve/goltclib/AGENTS.md` | AI agent coding guidelines |
| 3 | `/home/steve/goltclib/plan-fixes.md` | Fix planning document |

---

## Summary

- **Total directories**: 12 (excluding `.git/`)
- **Total .go source files**: 27 (non-test)
- **Total test files**: 13
- **Total .go files overall**: 40
- **Config files**: 2 (`go.mod`, `go.sum`)
- **Documentation files**: 3
- **Compiled binaries**: 2 (`goltclib`, `main` -- in repo root)
- **Empty package**: `internal/network/` (placeholder, no files)

The project follows standard Go project layout with `cmd/` for the entry point and `internal/` for private packages. The internal packages cover the full LTC decoding pipeline: **audio** capture, **signal** processing, **aligner** (sync/parity), **decoder**, **parser** (BCD/flags/userbits), **ltc** (timecode model), **tracker** (framerate/clock/transitions), and **output** (terminal/UDP/OSC/JSON).
</task_result>
```

**Tool: task**

**Input:**
```json
{
  "description": "Read all Go source files",
  "prompt": "Read ALL Go source files in /home/steve/goltclib. Read every .go file completely (not just snippets). For each file, report:\n1. The full file path\n2. The complete file contents\n3. Package name\n4. All imports\n5. All exported types, functions, and variables\n6. All unexported types, functions, and variables\n\nBe very thorough - read every single line of every .go file.",
  "subagent_type": "explore"
}
```

**Output:**
```
task_id: ses_35e20eb53ffeoXa0B5be0yAfo0 (for resuming to continue this task if needed)

<task_result>
All 40 `.go` files have been read completely. Here is the thorough report for each file:

---

## FILE 1: `/home/steve/goltclib/goltclib.go`

**Complete contents:** (64 lines) -- see above

**Package:** `goltclib`

**Imports:**
- `goltclib/internal/audio`
- `goltclib/internal/decoder`
- `goltclib/internal/ltc`

**Exported types (type aliases):**
- `Timecode` = `ltc.Timecode`
- `Decoder` = `decoder.Decoder`
- `DecoderConfig` = `decoder.DecoderConfig`
- `AudioConfig` = `audio.AudioConfig`
- `FormatType` = `audio.FormatType`
- `AudioCapture` = `audio.AudioCapture`
- `AudioDevice` = `audio.AudioDevice`
- `DeviceInfo` = `audio.DeviceInfo`

**Exported constants:**
- `FormatS16` = `audio.FormatS16`
- `FormatS24` = `audio.FormatS24`
- `FormatS32` = `audio.FormatS32`
- `FormatF32` = `audio.FormatF32`
- `FormatU8` = `audio.FormatU8`

**Exported functions:**
- `NewDecoder(cfg DecoderConfig) *Decoder`
- `ListDevices() ([]DeviceInfo, error)`
- `GetDefaultInputDevice() (DeviceInfo, error)`
- `NewAudioDevice(cfg AudioConfig) (*AudioDevice, error)`

**Unexported types/functions/variables:** None

---

## FILE 2: `/home/steve/goltclib/goltclib_test.go`

**Complete contents:** (15 lines) -- see above

**Package:** `goltclib`

**Imports:**
- `testing`

**Exported functions:** None

**Unexported functions:**
- `TestNewDecoderInitialState(t *testing.T)` (test function, exported by convention)

---

## FILE 3: `/home/steve/goltclib/cmd/goltclib/main.go`

**Complete contents:** (134 lines) -- see above

**Package:** `main`

**Imports:**
- `flag`
- `fmt`
- `os`
- `os/signal`
- `strings`
- `syscall`
- `goltclib/internal/audio`
- `goltclib/internal/decoder`
- `goltclib/internal/ltc`
- `goltclib/internal/output`

**Exported functions:** None (main package)

**Unexported functions:**
- `main()`
- `matchDeviceID(devices []audio.DeviceInfo, input string) (string, bool, string)`

---

## FILE 4: `/home/steve/goltclib/cmd/goltclib/main_test.go`

**Complete contents:** (58 lines) -- see above

**Package:** `main`

**Imports:**
- `testing`
- `goltclib/internal/audio`

**Exported functions (test functions):**
- `TestMatchDeviceIDExact(t *testing.T)`
- `TestMatchDeviceIDSubstring(t *testing.T)`
- `TestMatchDeviceIDNotFound(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 5: `/home/steve/goltclib/internal/ltc/timecode.go`

**Complete contents:** (40 lines) -- see above

**Package:** `ltc`

**Imports:**
- `fmt`

**Exported constants:**
- `FrameRate24 float64 = 24`
- `FrameRate25 float64 = 25`
- `FrameRate2997 float64 = 29.97`
- `FrameRate30 float64 = 30`

**Exported types:**
- `Timecode` struct with fields:
  - `Hours int`
  - `Minutes int`
  - `Seconds int`
  - `Frames int`
  - `DropFrame bool`
  - `ColorFrame bool`
  - `FrameRate float64`
  - `UserBits [8]byte`
  - `Valid bool`
  - `DBFS float64`
  - `SignalLevel string`
  - `BitConfidence float64`
  - `Reverse bool`

**Exported methods:**
- `(tc Timecode) String() string`

**Unexported types/functions/variables:** None

---

## FILE 6: `/home/steve/goltclib/internal/ltc/timecode_test.go`

**Complete contents:** (17 lines) -- see above

**Package:** `ltc`

**Imports:**
- `testing`

**Exported functions (test):**
- `TestTimecodeString(t *testing.T)`
- `TestTimecodeStringDropFrame(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 7: `/home/steve/goltclib/internal/output/json.go`

**Complete contents:** (74 lines) -- see above

**Package:** `output`

**Imports:**
- `encoding/json`
- `fmt`
- `goltclib/internal/ltc`
- `io`
- `time`

**Exported types:**
- `JSONOutput` struct with fields:
  - `Writer io.Writer`

**Exported functions:**
- `NewJSONOutput(w io.Writer) *JSONOutput`

**Exported methods:**
- `(j *JSONOutput) Write(tc ltc.Timecode) error`
- `(j *JSONOutput) Close() error`

**Unexported types:**
- `jsonTimecode` struct with fields:
  - `Timecode string` (json:"timecode")
  - `Hours int` (json:"hours")
  - `Minutes int` (json:"minutes")
  - `Seconds int` (json:"seconds")
  - `Frames int` (json:"frames")
  - `DropFrame bool` (json:"dropFrame")
  - `ColorFrame bool` (json:"colorFrame")
  - `FrameRate float64` (json:"frameRate")
  - `UserBits string` (json:"userBits")
  - `Timestamp string` (json:"timestamp")

---

## FILE 8: `/home/steve/goltclib/internal/output/udp.go`

**Complete contents:** (89 lines) -- see above

**Package:** `output`

**Imports:**
- `fmt`
- `goltclib/internal/ltc`
- `net`

**Exported types:**
- `UDPConfig` struct with fields:
  - `Address string`
  - `Format string`
- `UDPOutput` struct with fields:
  - `conn *net.UDPConn` (unexported)
  - `config UDPConfig` (unexported)

**Exported functions:**
- `NewUDPOutput(config UDPConfig) (*UDPOutput, error)`

**Exported methods:**
- `(u *UDPOutput) Write(tc ltc.Timecode) error`
- `(u *UDPOutput) Close() error`

**Unexported methods:**
- `(u *UDPOutput) writeBinary(tc ltc.Timecode) error`
- `(u *UDPOutput) writeJSON(tc ltc.Timecode) error`

---

## FILE 9: `/home/steve/goltclib/internal/output/osc.go`

**Complete contents:** (78 lines) -- see above

**Package:** `output`

**Imports:**
- `fmt`
- `goltclib/internal/ltc`
- `net`

**Exported types:**
- `OSCConfig` struct with fields:
  - `Address string`
  - `Host string`
  - `Port int`
- `OSCOutput` struct with fields:
  - `conn *net.UDPConn` (unexported)
  - `config OSCConfig` (unexported)

**Exported functions:**
- `NewOSCOutput(config OSCConfig) (*OSCOutput, error)`

**Exported methods:**
- `(o *OSCOutput) Write(tc ltc.Timecode) error`
- `(o *OSCOutput) Close() error`

**Unexported types/functions/variables:** None

---

## FILE 10: `/home/steve/goltclib/internal/output/terminal.go`

**Complete contents:** (134 lines) -- see above

**Package:** `output`

**Imports:**
- `fmt`
- `goltclib/internal/ltc`
- `time`

**Exported constants:**
- `ANSIClear = "\033[2J"`
- `ANSIHome = "\033[H"`
- `ANSIGreen = "\033[32m"`
- `ANSIYellow = "\033[33m"`
- `ANSIWhite = "\033[37m"`
- `ANSIBold = "\033[1m"`
- `ANSINormal = "\033[0m"`
- `ANSICursorOff = "\033[?25l"`
- `ANSICursorOn = "\033[?25h"`

**Exported types:**
- `TerminalOutput` struct with fields:
  - `updateInterval time.Duration` (unexported)
  - `useANSI bool` (unexported)
  - `lastUpdate time.Time` (unexported)
  - `frameCount int` (unexported)
  - `fps float64` (unexported)

**Exported functions:**
- `NewTerminalOutput() *TerminalOutput`

**Exported methods:**
- `(t *TerminalOutput) Write(tc ltc.Timecode) error`
- `(t *TerminalOutput) Close() error`

**Unexported methods:**
- `(t *TerminalOutput) renderANSI(tc ltc.Timecode)`
- `(t *TerminalOutput) renderPlain(tc ltc.Timecode)`
- `(t *TerminalOutput) updateFPS()`

**Unexported functions:**
- `clearScreen()`
- `moveCursor(row, col int)`

---

## FILE 11: `/home/steve/goltclib/internal/output/status.go`

**Complete contents:** (43 lines) -- see above

**Package:** `output`

**Imports:**
- `goltclib/internal/ltc`
- `goltclib/internal/signal`

**Exported types:**
- `SignalIndicator` struct with fields:
  - `Level float32`
  - `Status signal.SignalLevel`
- `OutputState` struct with fields:
  - `Current ltc.Timecode`
  - `LastValid ltc.Timecode`
  - `HasSignal bool`
  - `SignalValid bool`

**Exported methods:**
- `(s *SignalIndicator) Bar() string`
- `(s SignalIndicator) String() string`
- `(o *OutputState) Display() string`

**Exported functions:**
- `NewOutputState() *OutputState`

**Unexported types/functions/variables:** None

---

## FILE 12: `/home/steve/goltclib/internal/output/types.go`

**Complete contents:** (9 lines) -- see above

**Package:** `output`

**Imports:**
- `goltclib/internal/ltc`

**Exported types:**
- `Output` interface with methods:
  - `Write(tc ltc.Timecode) error`
  - `Close() error`

**Unexported types/functions/variables:** None

---

## FILE 13: `/home/steve/goltclib/internal/output/output_test.go`

**Complete contents:** (97 lines) -- see above

**Package:** `output`

**Imports:**
- `bytes`
- `encoding/json`
- `goltclib/internal/ltc`
- `goltclib/internal/signal`
- `testing`

**Exported functions (test):**
- `TestJSONOutput_Write(t *testing.T)`
- `TestSignalIndicator_Bar(t *testing.T)`
- `TestSignalIndicatorString(t *testing.T)`
- `TestOutputState_Display(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 14: `/home/steve/goltclib/internal/audio/device.go`

**Complete contents:** (100 lines) -- see above

**Package:** `audio`

**Imports:**
- `fmt`
- `github.com/gen2brain/malgo`

**Exported functions:**
- `ListDevices() ([]DeviceInfo, error)`
- `GetDefaultInputDevice() (DeviceInfo, error)`
- `GetDeviceInfo(devices []DeviceInfo, id string) (DeviceInfo, error)`

**Unexported functions:**
- `trimTrailingZeros(s string) string`

---

## FILE 15: `/home/steve/goltclib/internal/audio/audio.go`

**Complete contents:** (159 lines) -- see above

**Package:** `audio`

**Imports:**
- `encoding/binary`
- `fmt`
- `math`
- `unsafe`
- `github.com/gen2brain/malgo`

**Exported types:**
- `AudioDevice` struct with fields:
  - `context *malgo.AllocatedContext` (unexported)
  - `device *malgo.Device` (unexported)
  - `onData func([]float32)` (unexported)
  - `config AudioConfig` (unexported)
  - `running bool` (unexported)
  - `errChan chan error` (unexported)
  - `deviceID *malgo.DeviceID` (unexported)

**Exported functions:**
- `NewAudioDevice(cfg AudioConfig) (*AudioDevice, error)`

**Exported methods:**
- `(a *AudioDevice) Errors() <-chan error`
- `(a *AudioDevice) Start() error`
- `(a *AudioDevice) Stop()`
- `(a *AudioDevice) Close()`
- `(a *AudioDevice) OnData(callback func([]float32))`
- `(a *AudioDevice) SampleRate() int`
- `(a *AudioDevice) IsRunning() bool`

**Unexported functions:**
- `parseDeviceID(id string) (malgo.DeviceID, error)`
- `float32FromBytes(b []byte) float32`

**Unexported methods:**
- `(a *AudioDevice) onDeviceData(pOutputSample, pInputSamples []byte, framecount uint32)`

---

## FILE 16: `/home/steve/goltclib/internal/audio/types.go`

**Complete contents:** (104 lines) -- see above

**Package:** `audio`

**Imports:**
- `fmt`
- `github.com/gen2brain/malgo`

**Exported types:**
- `AudioError` struct with fields:
  - `Type string`
  - `SamplePosition uint32`
  - `Details error`
- `AudioCapture` interface with methods:
  - `Start() error`
  - `Stop()`
  - `Close()`
  - `OnData(func([]float32))`
  - `SampleRate() int`
  - `IsRunning() bool`
  - `Errors() <-chan error`
- `AudioConfig` struct with fields:
  - `SampleRate int`
  - `Channels int`
  - `DeviceID string`
  - `Format FormatType`
  - `OnData func([]float32)`
- `DeviceInfo` struct with fields:
  - `ID string`
  - `Name string`
  - `IsDefault bool`
  - `SampleRates []int`
  - `Channels int`
- `FormatType int`

**Exported constants:**
- `FormatS16 FormatType = iota`
- `FormatS24`
- `FormatS32`
- `FormatF32`
- `FormatU8`

**Exported methods:**
- `(e *AudioError) Error() string`
- `(f FormatType) MalgoFormat() malgo.FormatType`

**Exported functions:**
- `SupportedSampleRates() []int`
- `IsValidSampleRate(rate int) bool`

**Unexported variables:**
- `supportedSampleRates = []int{8000, 11025, 16000, 22050, 32000, 44100, 48000, 88200, 96000, 176400, 192000}`

---

## FILE 17: `/home/steve/goltclib/internal/audio/audio_test.go`

**Complete contents:** (48 lines) -- see above

**Package:** `audio`

**Imports:**
- `testing`

**Exported functions (test):**
- `TestFloat32FromBytes(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 18: `/home/steve/goltclib/internal/decoder/confidence.go`

**Complete contents:** (106 lines) -- see above

**Package:** `decoder`

**Imports:** None

**Exported types:**
- `ConfidenceMetrics` struct with fields:
  - `TimingScore float64`
  - `SyncWordScore float64`
  - `TransitionScore float64`
  - `OverallScore float64`
  - `IsValid bool`

**Exported constants:**
- `MinConfidenceThreshold float64 = 0.5`
- `GoodConfidenceThreshold float64 = 0.8`

**Exported functions:**
- `CalculateConfidence(bits []int, sampleRate int, frameRate float64) ConfidenceMetrics`

**Exported methods:**
- `(m ConfidenceMetrics) IsGood() bool`
- `(m ConfidenceMetrics) IsUsable() bool`

**Unexported functions:**
- `calculateTimingScore(bits []int, sampleRate int, frameRate float64) float64`
- `countTransitions(bits []int) int`
- `calculateSyncWordScore(bits []int) float64`
- `calculateTransitionScore(bits []int) float64`

---

## FILE 19: `/home/steve/goltclib/internal/decoder/decoder.go`

**Complete contents:** (126 lines) -- see above

**Package:** `decoder`

**Imports:**
- `errors`
- `goltclib/internal/aligner`
- `goltclib/internal/ltc`
- `goltclib/internal/parser`
- `goltclib/internal/signal`
- `goltclib/internal/tracker`
- `sync`

**Exported variables:**
- `ErrNoSync = errors.New("no sync word found")`

**Exported types:**
- `DecoderConfig` struct with fields:
  - `SampleRate int`
  - `OnTimecode func(ltc.Timecode)`
- `Decoder` struct with fields:
  - `processMu sync.Mutex` (unexported)
  - `stateMu sync.RWMutex` (unexported)
  - `sampleRate int` (unexported)
  - `sigProcessor *signal.SignalProcessor` (unexported)
  - `trk *tracker.TransitionTracker` (unexported)
  - `align *aligner.FrameAligner` (unexported)
  - `frameParser *parser.FrameParser` (unexported)
  - `onTimecode func(ltc.Timecode)` (unexported)
  - `timecode ltc.Timecode` (unexported)
  - `totalSamples uint64` (unexported)
  - `lastDBFS float64` (unexported)
  - `lastLevel string` (unexported)
  - `lastConfidence float64` (unexported)

**Exported functions:**
- `NewDecoder(cfg DecoderConfig) *Decoder`

**Exported methods:**
- `(d *Decoder) ProcessSamples(samples []float32)`
- `(d *Decoder) GetTimecode() ltc.Timecode`

**Unexported types/functions/variables:** None (all unexported items are struct fields listed above)

---

## FILE 20: `/home/steve/goltclib/internal/decoder/decoder_test.go`

**Complete contents:** (37 lines) -- see above

**Package:** `decoder`

**Imports:**
- `goltclib/internal/ltc`
- `testing`

**Exported functions (test):**
- `TestDecoderInitialState(t *testing.T)`
- `TestDecoderProcessSamples(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 21: `/home/steve/goltclib/internal/decoder/integration_test.go`

**Complete contents:** (170 lines) -- see above

**Package:** `decoder`

**Imports:**
- `goltclib/internal/ltc`
- `goltclib/internal/parser`
- `testing`

**Exported functions:**
- `GenerateLTCFrameBits(tc ltc.Timecode) []int`
- `GenerateLTCAudio(bits []int, sampleRate int, frameRate float64) []float32`

**Exported functions (test):**
- `TestIntegration_DecodeStandardFrameRates(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 22: `/home/steve/goltclib/internal/decoder/decoder_bench_test.go`

**Complete contents:** (87 lines) -- see above

**Package:** `decoder`

**Imports:**
- `fmt`
- `goltclib/internal/ltc`
- `testing`

**Exported functions (benchmark):**
- `BenchmarkDecoder_ProcessSamples(b *testing.B)`
- `BenchmarkDecoder_ChunkSizes(b *testing.B)`

**Unexported types/functions/variables:** None

---

## FILE 23: `/home/steve/goltclib/internal/decoder/decoder_concurrent_test.go`

**Complete contents:** (38 lines) -- see above

**Package:** `decoder`

**Imports:**
- `sync`
- `testing`
- `time`

**Exported functions (test):**
- `TestDecoderConcurrentAccess(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 24: `/home/steve/goltclib/internal/parser/bcd.go`

**Complete contents:** (54 lines) -- see above

**Package:** `parser`

**Imports:** None

**Exported functions:**
- `DecodeBCD(units []int, tens []int) (int, bool)`
- `EncodeBCD(value int) []int`
- `ValidateBCD(bits []int) bool`

**Unexported types/functions/variables:** None

---

## FILE 25: `/home/steve/goltclib/internal/parser/userbits.go`

**Complete contents:** (37 lines) -- see above

**Package:** `parser`

**Imports:** None

**Exported functions:**
- `EncodeUserBits(bits [8]byte) []int`

**Unexported functions:**
- `extractUserBits(frame []int) [8]byte`

---

## FILE 26: `/home/steve/goltclib/internal/parser/flags.go`

**Complete contents:** (89 lines) -- see above

**Package:** `parser`

**Imports:**
- `goltclib/internal/ltc`

**Exported types:**
- `BGFFlags` struct with fields:
  - `BGF0 int`
  - `BGF1 int`
  - `BGF2 int`

**Exported functions:**
- `IsDropFrameCompatible(tc ltc.Timecode) bool`
- `ValidateDropFrame(tc ltc.Timecode) bool`
- `IsValidTimecode(tc ltc.Timecode) bool`

**Exported methods:**
- `(p *FrameParser) IsDropFrame(frame []int) bool`
- `(p *FrameParser) IsColorFrame(frame []int) bool`

**Unexported methods:**
- `(p *FrameParser) parseBGFFlags(frame []int) BGFFlags`

---

## FILE 27: `/home/steve/goltclib/internal/parser/parser.go`

**Complete contents:** (160 lines) -- see above

**Package:** `parser`

**Imports:**
- `goltclib/internal/ltc`

**Exported types:**
- `FrameParser` struct with fields:
  - `standard TVStandard` (unexported)
  - `maxFramesObserved int` (unexported)
  - `frameCount int` (unexported)
- `TVStandard int`
- `ParseError` struct with fields:
  - `message string` (unexported)

**Exported constants:**
- `TV525_60 TVStandard = iota`
- `TV625_50`
- `TV1125_60`
- `TVFILM_24`

**Exported variables:**
- `ErrInvalidFrameLength = &ParseError{"invalid frame length"}`
- `ErrInvalidFrame = &ParseError{"invalid frame number"}`
- `ErrInvalidSeconds = &ParseError{"invalid seconds"}`
- `ErrInvalidMinutes = &ParseError{"invalid minutes"}`
- `ErrInvalidHours = &ParseError{"invalid hours"}`
- `ErrInvalidDropFrame = &ParseError{"invalid drop frame"}`

**Exported functions:**
- `NewFrameParser() *FrameParser`

**Exported methods:**
- `(p *FrameParser) Parse(frame []int) ltc.Timecode`
- `(p *FrameParser) SetStandard(standard TVStandard)`
- `(p *FrameParser) GetStandard() TVStandard`
- `(p *FrameParser) Reset()`
- `(p *FrameParser) Validate(frame []int) error`
- `(e *ParseError) Error() string`

**Unexported types/functions/variables:** None (beyond struct fields listed above)

---

## FILE 28: `/home/steve/goltclib/internal/parser/parser_test.go`

**Complete contents:** (209 lines) -- see above

**Package:** `parser`

**Imports:**
- `goltclib/internal/ltc`
- `testing`

**Exported functions (test):**
- `TestDecodeBCD(t *testing.T)`
- `TestEncodeBCD(t *testing.T)`
- `TestFrameParser_Parse(t *testing.T)`
- `TestFrameParser_SetStandard(t *testing.T)`
- `TestTimecode_IsValid(t *testing.T)`
- `TestTimecode_IsDropFrameCompatible(t *testing.T)`
- `TestExtractUserBits(t *testing.T)`
- `TestFrameParser_Validate(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 29: `/home/steve/goltclib/internal/tracker/transition.go`

**Complete contents:** (146 lines) -- see above

**Package:** `tracker`

**Imports:**
- `goltclib/internal/ltc`
- `goltclib/internal/signal`
- `math`

**Exported types:**
- `BitEvent` struct with fields:
  - `BitValue int`
  - `SampleStart uint64`
  - `SampleEnd uint64`
  - `Transitions int`
  - `Confidence float64`
- `TransitionTracker` struct with fields:
  - `sampleRate int` (unexported)
  - `frameRate float64` (unexported)
  - `transitions []signal.Transition` (unexported)
  - `lastPosition uint64` (unexported)
  - `state TrackerState` (unexported)
  - `clock *BitClock` (unexported)
- `TrackerState int`
- `SpeedInfo` struct with fields:
  - `NominalSpeed float64`
  - `ActualSpeed float64`
  - `IsValid bool`
- `TransitionTrackerInterface` interface with methods:
  - `AddTransition(signal.Transition)`
  - `GetBitEvents() []BitEvent`
  - `DetectFrameRate([]BitEvent) float64`
  - `GetSpeed() SpeedInfo`
  - `Reset()`

**Exported constants:**
- `StateSearching TrackerState = iota`
- `StateTracking`
- `StateLocked`

**Exported functions:**
- `NewTransitionTracker(sampleRate int, frameRate float64) *TransitionTracker`

**Exported methods:**
- `(t *TransitionTracker) AddTransition(trans signal.Transition)`
- `(t *TransitionTracker) GetBitEvents() []BitEvent`
- `(t *TransitionTracker) DetectFrameRate(bitEvents []BitEvent) float64`
- `(t *TransitionTracker) GetSpeed() SpeedInfo` (note: not documented with comment)
- `(t *TransitionTracker) Reset()`
- `(t *TransitionTracker) State() TrackerState`
- `(t *TransitionTracker) SetFrameRate(fps float64)`

**Unexported functions:**
- `closestFrameRate(fps float64) float64`

---

## FILE 30: `/home/steve/goltclib/internal/tracker/framerate.go`

**Complete contents:** (95 lines) -- see above

**Package:** `tracker`

**Imports:**
- `goltclib/internal/ltc`
- `math`

**Exported types:**
- `FrameRateDetector` struct with fields:
  - `sampleRate int` (unexported)
  - `frameRates []float64` (unexported)
  - `history []float64` (unexported)
  - `windowSize int` (unexported)

**Exported variables:**
- `StandardFrameRates = []float64{ltc.FrameRate24, ltc.FrameRate25, ltc.FrameRate2997, ltc.FrameRate30}`

**Exported functions:**
- `NewFrameRateDetector(sampleRate int) *FrameRateDetector`
- `CalculateBitPeriod(sampleRate int, frameRate float64) uint64`
- `CalculateSamplesPerFrame(sampleRate int, frameRate float64) float64`

**Exported methods:**
- `(frd *FrameRateDetector) AddSample(samplesPerFrame float64)`
- `(frd *FrameRateDetector) Detect() float64`
- `(frd *FrameRateDetector) SetWindowSize(size int)`

**Unexported functions:**
- `findClosestFrameRate(fps float64, rates []float64) float64`

**Unexported methods:**
- `(frd *FrameRateDetector) Reset()` (lowercase `R` -- wait, actually on re-read it is `func (frd *FrameRateDetector) Reset()` which starts with uppercase, so it IS exported. Confirmed on line 73: `func (frd *FrameRateDetector) Reset()` -- this is exported.)

Correction: `Reset()` is exported.

---

## FILE 31: `/home/steve/goltclib/internal/tracker/clock.go`

**Complete contents:** (140 lines) -- see above

**Package:** `tracker`

**Imports:**
- `goltclib/internal/signal`
- `math`

**Exported types:**
- `BitClock` struct with fields:
  - `sampleRate int` (unexported)
  - `frameRate float64` (unexported)
  - `clockTarget float64` (unexported)
  - `lastPosition uint64` (unexported)
  - `halfOne bool` (unexported)
  - `initialized bool` (unexported)
  - `bitCount int` (unexported)

**Exported functions:**
- `NewBitClock(sampleRate int, frameRate float64) *BitClock`

**Exported methods:**
- `(bc *BitClock) ProcessTransitions(transitions []signal.Transition) []BitEvent`
- `(bc *BitClock) SetFrameRate(fps float64)`
- `(bc *BitClock) Reset()`
- `(bc *BitClock) BitPeriod() uint64`
- `(bc *BitClock) BitCount() int`

**Unexported types/functions/variables:** None

---

## FILE 32: `/home/steve/goltclib/internal/tracker/tracker_test.go`

**Complete contents:** (167 lines) -- see above

**Package:** `tracker`

**Imports:**
- `math`
- `testing`
- `goltclib/internal/ltc`
- `goltclib/internal/signal`

**Exported functions (test):**
- `TestBitClock_ProcessTransitions(t *testing.T)`
- `TestBitClock_BitPeriod(t *testing.T)`
- `TestTransitionTracker_AddTransition(t *testing.T)`
- `TestTransitionTracker_Reset(t *testing.T)`
- `TestTransitionTracker_SetFrameRate(t *testing.T)`
- `TestSpeedInfo(t *testing.T)`
- `TestClosestFrameRate(t *testing.T)`
- `TestCalculateBitPeriod(t *testing.T)`
- `TestFrameRateDetector(t *testing.T)`
- `TestFrameRateDetector_Reset(t *testing.T)`
- `TestFrameRateDetector_MultipleSamples(t *testing.T)`

**Unexported types/functions/variables:** None

---

## FILE 33: `/home/steve/goltclib/internal/signal/threshold.go`

**Complete contents:** (66 lines) -- see above

**Package:** `signal`

**Imports:**
- `math`

**Exported constants:**
- `ThresholdFactor = 0.1`

**Exported functions:**
- `CalculateThresholdsFromPeak(peak float32) (positive, negative float32)`
- `CalculateThresholdsFromRMS(rms float32) (positive, negative float32)`
- `CalculatePeak(samples []float32) float32`
- `CalculateRMS(samples []float32) float32`
- `CalculateDBFS(amplitude float32) float32`

**Exported methods:**
- `(s *SignalProcessor) AutoAdjustThresholds(samples []float32)`

**Unexported types/functions/variables:** None

---

## FILE 34: `/home/steve/goltclib/internal/signal/quality.go`

**Complete contents:** (125 lines) -- see above

**Package:** `signal`

**Imports:** None

**Exported types:**
- `SignalQuality` struct with fields:
  - `PeakAmplitude float32`
  - `RMSAmplitude float32`
  - `DBFS float32`
  - `IsClipping bool`
  - `IsValid bool`
  - `Level SignalLevel`
- `SignalLevel int`

**Exported constants:**
- `SignalLevelNone SignalLevel = iota`
- `SignalLevelWeak`
- `SignalLevelGood`
- `SignalLevelClipping`
- `DBFSNoSignal float32 = -36`
- `DBFSWeakSignal float32 = -24`
- `DBFSGoodSignal float32 = -6`
- `DBFSClipping float32 = -3`

**Exported functions:**
- `AnalyzeSignalQuality(samples []float32) SignalQuality`
- `LevelShortString(level SignalLevel) string`
- `LevelBar(level SignalLevel) string`

**Exported methods:**
- `(q SignalQuality) String() string` (note: while the receiver method name `String` is exported, there is no doc comment)

**Unexported functions:**
- `classifySignalLevel(dbfs float32) SignalLevel`

---

## FILE 35: `/home/steve/goltclib/internal/signal/processor.go`

**Complete contents:** (76 lines) -- see above

**Package:** `signal`

**Imports:** None

**Exported types:**
- `SignalProcessor` struct with fields:
  - `positiveThreshold float32` (unexported)
  - `negativeThreshold float32` (unexported)
  - `lastState int` (unexported)
  - `sampleRate int` (unexported)
- `Transition` struct with fields:
  - `SamplePosition uint64`
  - `Direction int`

**Exported constants:**
- `DefaultPositiveThreshold float32 = 0.1`
- `DefaultNegativeThreshold float32 = -0.1`

**Exported functions:**
- `NewSignalProcessor(sampleRate int) *SignalProcessor`

**Exported methods:**
- `(s *SignalProcessor) Process(samples []float32, startSample uint64) []Transition`
- `(s *SignalProcessor) Reset()`
- `(s *SignalProcessor) SampleRate() int`

**Unexported methods:**
- `(s *SignalProcessor) determineState(sample float32) int`
- `(s *SignalProcessor) SetThresholds(positive, negative float32)` (note: `SetThresholds` starts with uppercase so it IS exported, but has no doc comment)

Correction: `SetThresholds` is exported (capital S).

---

## FILE 36: `/home/steve/goltclib/internal/signal/signal_test.go`

**Complete contents:** (237 lines) -- see above

**Package:** `signal`

**Imports:**
- `math`
- `testing`

**Exported functions (test):**
- `TestSignalProcessor_Process(t *testing.T)`
- `TestSignalProcessor_Hysteresis(t *testing.T)`
- `TestSignalProcessor_Reset(t *testing.T)`
- `TestCalculatePeak(t *testing.T)`
- `TestCalculateRMS(t *testing.T)`
- `TestCalculateDBFS(t *testing.T)`
- `TestCalculateThresholdsFromPeak(t *testing.T)`
- `TestAnalyzeSignalQuality_GoodSignal(t *testing.T)`
- `TestAnalyzeSignalQuality_Clipping(t *testing.T)`
- `TestSignalProcessor_AutoAdjustThresholds(t *testing.T)`
- `TestSignalProcessor_VaryingLevels(t *testing.T)`
- `TestSignalProcessor_NoiseRejection(t *testing.T)`
- `TestSignalProcessor_PhaseInversion(t *testing.T)`
- `TestSignalProcessor_DropoutRecovery(t *testing.T)`

**Unexported functions:**
- `generateSineWave(freq, sampleRate, amplitude float64, durationSec float64) []float32`
- `addNoise(samples []float32, noiseAmplitude float32)`

---

## FILE 37: `/home/steve/goltclib/internal/aligner/sync.go`

**Complete contents:** (112 lines) -- see above

**Package:** `aligner`

**Imports:** None

**Exported types:**
- `SyncDetector` struct with fields:
  - `confidence float64` (unexported)
  - `matches int` (unexported)
  - `consecutive int` (unexported)
  - `bestOffset int` (unexported)
  - `minConfidence float64` (unexported)

**Exported functions:**
- `NewSyncDetector() *SyncDetector`

**Exported methods:**
- `(s *SyncDetector) FindSyncWithConfidence(bits []int) (int, bool, float64)`
- `(s *SyncDetector) IsLocked() bool`

**Unexported methods:**
- `(s *SyncDetector) calculateSyncScore(bits []int, offset int) float64`
- `(s *SyncDetector) FindPartialSync(bits []int) []int` -- note: `FindPartialSync` starts with uppercase, so it IS exported but has no doc comment.
- `(s *SyncDetector) reset()`
- `(s *SyncDetector) Confidence() float64` -- note: `Confidence` starts with uppercase, so it IS exported but has no doc comment.

Correction: `FindPartialSync` and `Confidence` are both exported.

---

## FILE 38: `/home/steve/goltclib/internal/aligner/parity.go`

**Complete contents:** (104 lines) -- see above

**Package:** `aligner`

**Imports:** None

**Exported types:**
- `ParityValidator` struct with fields:
  - `checkEnabled bool` (unexported)

**Exported functions:**
- `NewParityValidator() *ParityValidator`

**Exported methods:**
- `(p *ParityValidator) ValidateParity(frame []int) bool`
- `(p *ParityValidator) CountZeros(frame []int) int`
- `(p *ParityValidator) CountOnes(frame []int) int`
- `(p *ParityValidator) ValidateFrameLength(frame []int) bool`
- `(p *ParityValidator) HasValidSync(frame []int) bool`
- `(p *ParityValidator) ValidateFrame(frame []int) bool`
- `(p *ParityValidator) SetCheckEnabled(enabled bool)`
- `(p *ParityValidator) IsCheckEnabled() bool`

**Unexported types/functions/variables:** None

---

## FILE 39: `/home/steve/goltclib/internal/aligner/aligner.go`

**Complete contents:** (185 lines) -- see above

**Package:** `aligner`

**Imports:** None

**Exported constants:**
- `SyncWord = 0x3FFD`
- `FrameBits = 80`

**Unexported constants:**
- `syncWordBits = 16`
- `payloadBits = FrameBits - syncWordBits`
- `maxBufferBits = 1024`
- `minTailBits = payloadBits + syncWordBits - 1`

**Exported types:**
- `AlignedFrame` struct with fields:
  - `Bits []int`
  - `Reverse bool`

**Unexported types:**
- `FrameAligner` struct (note: starts with uppercase `F`, so it IS exported) with fields:
  - `syncWord uint16` (unexported)
  - `syncMask uint16` (unexported)
  - `bitBuffer []int` (unexported)
  - `maxBuffer int` (unexported)
  - `aligned bool` (unexported)
  - `frameStart int` (unexported)

Correction: `FrameAligner` IS exported (capital F).

**Exported variables:**
- `syncWordFirst8 = []int{0, 0, 1, 1, 1, 1, 1, 1}` -- note: starts with lowercase, so it is **unexported**.
- `syncWordLast8 = []int{1, 1, 1, 1, 1, 1, 0, 1}` -- **unexported**
- `reverseSyncWordFirst = []int{1, 0, 1, 1, 1, 1, 1, 1}` -- **unexported**
- `reverseSyncWordLast = []int{1, 1, 1, 1, 1, 1, 0, 0}` -- **unexported**

**Exported functions:**
- `NewFrameAligner() *FrameAligner`

**Exported methods:**
- `(f *FrameAligner) ProcessBits(bits []int) []AlignedFrame` (note: no doc comment)
- `(f *FrameAligner) FindSync(bits []int) (int, bool)`
- `(f *FrameAligner) FindReverseSync(bits []int) (int, bool)` (note: no doc comment)
- `(f *FrameAligner) IsAligned() bool` (note: no doc comment)
- `(f *FrameAligner) GetAlignment() int`
- `(f *FrameAligner) Reset()`
- `(f *FrameAligner) BufferLength() int`

**Unexported methods:**
- `(f *FrameAligner) isSyncWordAt(bits []int, pos int) bool`
- `(f *FrameAligner) isReverseSyncWordAt(bits []int, pos int) bool`

**Unexported functions:**
- `matchesSyncWordAt(bits []int, pos int, first8, last8 []int) bool`

---

## FILE 40: `/home/steve/goltclib/internal/aligner/aligner_test.go`

**Complete contents:** (237 lines) -- see above

**Package:** `aligner`

**Imports:**
- `testing`

**Exported functions (test):**
- `TestFrameAligner_NewFrameAligner(t *testing.T)`
- `TestFrameAligner_FindSync(t *testing.T)`
- `TestFrameAligner_FindSyncNotFound(t *testing.T)`
- `TestFrameAligner_ProcessBits(t *testing.T)`
- `TestFrameAligner_Reset(t *testing.T)`
- `TestParityValidator_ValidateParity(t *testing.T)`
- `TestParityValidator_ValidateFrameLength(t *testing.T)`
- `TestParityValidator_HasValidSync(t *testing.T)`
- `TestSyncDetector(t *testing.T)`
- `TestSyncDetector_FindPartialSync(t *testing.T)`
- `TestFrameAligner_LargeBuffer(t *testing.T)`

**Unexported types/functions/variables:** None

---

## Summary

The repository contains **40 Go source files** across 10 packages:

| Package | Directory | Source Files | Test Files |
|---|---|---|---|
| `goltclib` | `/home/steve/goltclib/` | 1 | 1 |
| `main` | `/home/steve/goltclib/cmd/goltclib/` | 1 | 1 |
| `ltc` | `/home/steve/goltclib/internal/ltc/` | 1 | 1 |
| `output` | `/home/steve/goltclib/internal/output/` | 5 | 1 |
| `audio` | `/home/steve/goltclib/internal/audio/` | 3 | 1 |
| `decoder` | `/home/steve/goltclib/internal/decoder/` | 2 | 4 |
| `parser` | `/home/steve/goltclib/internal/parser/` | 4 | 1 |
| `tracker` | `/home/steve/goltclib/internal/tracker/` | 3 | 1 |
| `signal` | `/home/steve/goltclib/internal/signal/` | 3 | 1 |
| `aligner` | `/home/steve/goltclib/internal/aligner/` | 3 | 1 |

The architecture follows a clean pipeline:
1. **audio** -- captures raw audio via malgo
2. **signal** -- detects zero-crossings with hysteresis thresholds
3. **tracker** -- converts transitions into Manchester-decoded bit events via BitClock
4. **aligner** -- frame alignment using sync word detection (forward and reverse)
5. **parser** -- BCD decoding of 80-bit frames into timecode values
6. **decoder** -- orchestrates the full pipeline
7. **output** -- terminal, JSON, UDP, and OSC output formats
8. **ltc** -- core Timecode type and frame rate constants
</task_result>
```

---

## Assistant (Plan · claude-opus-4-6 · 6.0s)

Now let me read all the source files in detail to conduct the actual code review:

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/goltclib.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/goltclib.go</path>
<type>file</type>
<content>1: package goltclib
2: 
3: import (
4: 	"goltclib/internal/audio"
5: 	"goltclib/internal/decoder"
6: 	"goltclib/internal/ltc"
7: )
8: 
9: // Timecode represents a decoded SMPTE/EBU timecode.
10: type Timecode = ltc.Timecode
11: 
12: // Decoder is a real-time LTC audio decoder.
13: type Decoder = decoder.Decoder
14: 
15: // DecoderConfig configures the LTC decoder.
16: type DecoderConfig = decoder.DecoderConfig
17: 
18: // NewDecoder creates a new LTC decoder.
19: func NewDecoder(cfg DecoderConfig) *Decoder {
20: 	return decoder.NewDecoder(cfg)
21: }
22: 
23: // AudioConfig configures the audio capture device.
24: type AudioConfig = audio.AudioConfig
25: 
26: // FormatType represents an audio sample format.
27: type FormatType = audio.FormatType
28: 
29: const (
30: 	// FormatS16 represents 16-bit signed integer audio samples.
31: 	FormatS16 = audio.FormatS16
32: 	// FormatS24 represents 24-bit signed integer audio samples.
33: 	FormatS24 = audio.FormatS24
34: 	// FormatS32 represents 32-bit signed integer audio samples.
35: 	FormatS32 = audio.FormatS32
36: 	// FormatF32 represents 32-bit float audio samples.
37: 	FormatF32 = audio.FormatF32
38: 	// FormatU8 represents 8-bit unsigned integer audio samples.
39: 	FormatU8 = audio.FormatU8
40: )
41: 
42: // AudioCapture interface defines the audio capture behavior.
43: type AudioCapture = audio.AudioCapture
44: 
45: // AudioDevice represents an audio capture device implementation.
46: type AudioDevice = audio.AudioDevice
47: 
48: // DeviceInfo represents an available audio input device.
49: type DeviceInfo = audio.DeviceInfo
50: 
51: // ListDevices lists all available audio input devices.
52: func ListDevices() ([]DeviceInfo, error) {
53: 	return audio.ListDevices()
54: }
55: 
56: // GetDefaultInputDevice gets the default audio input device.
57: func GetDefaultInputDevice() (DeviceInfo, error) {
58: 	return audio.GetDefaultInputDevice()
59: }
60: 
61: // NewAudioDevice creates a new audio capture device.
62: func NewAudioDevice(cfg AudioConfig) (*AudioDevice, error) {
63: 	return audio.NewAudioDevice(cfg)
64: }

(End of file - total 64 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/goltclib_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/goltclib_test.go</path>
<type>file</type>
<content>1: package goltclib
2: 
3: import "testing"
4: 
5: func TestNewDecoderInitialState(t *testing.T) {
6: 	d := NewDecoder(DecoderConfig{SampleRate: 48000})
7: 	if d == nil {
8: 		t.Fatal("expected decoder to be non-nil")
9: 	}
10: 
11: 	tc := d.GetTimecode()
12: 	if tc.Valid {
13: 		t.Error("expected initial timecode to be invalid")
14: 	}
15: }

(End of file - total 15 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/cmd/goltclib/main.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/cmd/goltclib/main.go</path>
<type>file</type>
<content>1: package main
2: 
3: import (
4: 	"flag"
5: 	"fmt"
6: 	"os"
7: 	"os/signal"
8: 	"strings"
9: 	"syscall"
10: 
11: 	"goltclib/internal/audio"
12: 	"goltclib/internal/decoder"
13: 	"goltclib/internal/ltc"
14: 	"goltclib/internal/output"
15: )
16: 
17: func main() {
18: 	listDevices := flag.Bool("list", false, "List available audio input devices")
19: 	deviceID := flag.String("device", "", "Audio input device ID (use -list to see available)")
20: 	flag.Parse()
21: 
22: 	fmt.Println("LTC Timecode Decoder")
23: 	fmt.Println("====================")
24: 	fmt.Println()
25: 
26: 	if *listDevices {
27: 		devices, err := audio.ListDevices()
28: 		if err != nil {
29: 			fmt.Fprintf(os.Stderr, "Error listing devices: %v\n", err)
30: 			os.Exit(1)
31: 		}
32: 		fmt.Println("Available audio input devices:")
33: 		fmt.Println()
34: 		for _, d := range devices {
35: 			marker := ""
36: 			if d.IsDefault {
37: 				marker = " (default)"
38: 			}
39: 			fmt.Printf("  ID: %s%s\n", d.ID, marker)
40: 			fmt.Printf("      Name: %s\n", d.Name)
41: 			fmt.Println()
42: 		}
43: 		return
44: 	}
45: 
46: 	sampleRate := 48000
47: 	channels := 1
48: 
49: 	disp := output.NewTerminalOutput()
50: 	defer disp.Close()
51: 
52: 	d := decoder.NewDecoder(decoder.DecoderConfig{
53: 		SampleRate: sampleRate,
54: 		OnTimecode: func(tc ltc.Timecode) {
55: 			if err := disp.Write(tc); err != nil {
56: 				fmt.Fprintf(os.Stderr, "Output error: %v\n", err)
57: 			}
58: 		},
59: 	})
60: 
61: 	audioCfg := audio.AudioConfig{
62: 		SampleRate: sampleRate,
63: 		Channels:   channels,
64: 		Format:     audio.FormatF32,
65: 		OnData: func(samples []float32) {
66: 			d.ProcessSamples(samples)
67: 		},
68: 	}
69: 
70: 	if *deviceID != "" {
71: 		devices, err := audio.ListDevices()
72: 		if err != nil {
73: 			fmt.Fprintf(os.Stderr, "Error listing devices to match substring: %v\n", err)
74: 			os.Exit(1)
75: 		}
76: 
77: 		matchedID, found, matchedName := matchDeviceID(devices, *deviceID)
78: 		if !found {
79: 			fmt.Fprintf(os.Stderr, "Warning: Could not find audio device matching %q, using default\n", *deviceID)
80: 		} else {
81: 			fmt.Printf("Matched %q to device %q (%s)\n", *deviceID, matchedName, matchedID)
82: 			// TODO: Fix cgo pointer issue with custom device selection in malgo
83: 			audioCfg.DeviceID = matchedID
84: 		}
85: 	}
86: 
87: 	a, err := audio.NewAudioDevice(audioCfg)
88: 	if err != nil {
89: 		fmt.Fprintf(os.Stderr, "Error creating audio device: %v\n", err)
90: 		os.Exit(1)
91: 	}
92: 	defer a.Close()
93: 
94: 	fmt.Println("Starting audio capture...")
95: 	if err := a.Start(); err != nil {
96: 		fmt.Fprintf(os.Stderr, "Error starting audio: %v\n", err)
97: 		os.Exit(1)
98: 	}
99: 
100: 	fmt.Println("Listening for LTC signal...")
101: 	fmt.Println("Press Ctrl+C to exit")
102: 	fmt.Println()
103: 
104: 	sigChan := make(chan os.Signal, 1)
105: 	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
106: 
107: 	for {
108: 		select {
109: 		case err := <-a.Errors():
110: 			fmt.Fprintf(os.Stderr, "Audio error: %v\n", err)
111: 		case <-sigChan:
112: 			fmt.Println("\nShutting down...")
113: 			a.Stop()
114: 			return
115: 		}
116: 	}
117: }
118: 
119: func matchDeviceID(devices []audio.DeviceInfo, input string) (string, bool, string) {
120: 	for _, d := range devices {
121: 		if d.ID == input {
122: 			return d.ID, true, d.Name
123: 		}
124: 	}
125: 
126: 	searchStr := strings.ToLower(input)
127: 	for _, d := range devices {
128: 		if strings.Contains(strings.ToLower(d.Name), searchStr) || strings.Contains(strings.ToLower(d.ID), searchStr) {
129: 			return d.ID, true, d.Name
130: 		}
131: 	}
132: 
133: 	return input, false, ""
134: }

(End of file - total 134 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/cmd/goltclib/main_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/cmd/goltclib/main_test.go</path>
<type>file</type>
<content>1: package main
2: 
3: import (
4: 	"testing"
5: 
6: 	"goltclib/internal/audio"
7: )
8: 
9: func TestMatchDeviceIDExact(t *testing.T) {
10: 	devices := []audio.DeviceInfo{
11: 		{ID: "abc", Name: "Device A"},
12: 		{ID: "def", Name: "Device B"},
13: 	}
14: 
15: 	matchedID, found, matchedName := matchDeviceID(devices, "def")
16: 	if !found {
17: 		t.Fatal("expected exact match to be found")
18: 	}
19: 	if matchedID != "def" {
20: 		t.Errorf("expected matched ID def, got %s", matchedID)
21: 	}
22: 	if matchedName != "Device B" {
23: 		t.Errorf("expected matched name Device B, got %s", matchedName)
24: 	}
25: }
26: 
27: func TestMatchDeviceIDSubstring(t *testing.T) {
28: 	devices := []audio.DeviceInfo{
29: 		{ID: "abc", Name: "Device Alpha"},
30: 		{ID: "def", Name: "Device Beta"},
31: 	}
32: 
33: 	matchedID, found, matchedName := matchDeviceID(devices, "beta")
34: 	if !found {
35: 		t.Fatal("expected substring match to be found")
36: 	}
37: 	if matchedID != "def" {
38: 		t.Errorf("expected matched ID def, got %s", matchedID)
39: 	}
40: 	if matchedName != "Device Beta" {
41: 		t.Errorf("expected matched name Device Beta, got %s", matchedName)
42: 	}
43: }
44: 
45: func TestMatchDeviceIDNotFound(t *testing.T) {
46: 	devices := []audio.DeviceInfo{{ID: "abc", Name: "Device A"}}
47: 
48: 	matchedID, found, matchedName := matchDeviceID(devices, "missing")
49: 	if found {
50: 		t.Fatal("expected no match")
51: 	}
52: 	if matchedID != "missing" {
53: 		t.Errorf("expected input ID to be returned, got %s", matchedID)
54: 	}
55: 	if matchedName != "" {
56: 		t.Errorf("expected empty matched name, got %s", matchedName)
57: 	}
58: }

(End of file - total 58 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/go.mod"
}
```

**Output:**
```
<path>/home/steve/goltclib/go.mod</path>
<type>file</type>
<content>1: module goltclib
2: 
3: go 1.25.0
4: 
5: require github.com/gen2brain/malgo v0.11.24

(End of file - total 5 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/ltc/timecode.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/ltc/timecode.go</path>
<type>file</type>
<content>1: package ltc
2: 
3: import "fmt"
4: 
5: const (
6: 	// FrameRate24 is the 24 fps timecode rate.
7: 	FrameRate24 float64 = 24
8: 	// FrameRate25 is the 25 fps timecode rate.
9: 	FrameRate25 float64 = 25
10: 	// FrameRate2997 is the 29.97 fps drop-frame rate.
11: 	FrameRate2997 float64 = 29.97
12: 	// FrameRate30 is the 30 fps timecode rate.
13: 	FrameRate30 float64 = 30
14: )
15: 
16: // Timecode represents a decoded SMPTE/EBU timecode value.
17: type Timecode struct {
18: 	Hours         int
19: 	Minutes       int
20: 	Seconds       int
21: 	Frames        int
22: 	DropFrame     bool
23: 	ColorFrame    bool
24: 	FrameRate     float64
25: 	UserBits      [8]byte
26: 	Valid         bool
27: 	DBFS          float64
28: 	SignalLevel   string
29: 	BitConfidence float64
30: 	Reverse       bool
31: }
32: 
33: // String formats the timecode using drop-frame notation when needed.
34: func (tc Timecode) String() string {
35: 	sep := ":"
36: 	if tc.DropFrame {
37: 		sep = ";"
38: 	}
39: 	return fmt.Sprintf("%02d:%02d:%02d%s%02d", tc.Hours, tc.Minutes, tc.Seconds, sep, tc.Frames)
40: }

(End of file - total 40 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/ltc/timecode_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/ltc/timecode_test.go</path>
<type>file</type>
<content>1: package ltc
2: 
3: import "testing"
4: 
5: func TestTimecodeString(t *testing.T) {
6: 	tc := Timecode{Hours: 1, Minutes: 2, Seconds: 3, Frames: 4}
7: 	if tc.String() != "01:02:03:04" {
8: 		t.Errorf("expected 01:02:03:04, got %s", tc.String())
9: 	}
10: }
11: 
12: func TestTimecodeStringDropFrame(t *testing.T) {
13: 	tc := Timecode{Hours: 1, Minutes: 2, Seconds: 3, Frames: 4, DropFrame: true}
14: 	if tc.String() != "01:02:03;04" {
15: 		t.Errorf("expected 01:02:03;04, got %s", tc.String())
16: 	}
17: }

(End of file - total 17 lines)
</content>
```

---

## Assistant (Plan · claude-opus-4-6 · 5.6s)

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/audio/types.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/audio/types.go</path>
<type>file</type>
<content>1: package audio
2: 
3: import (
4: 	"fmt"
5: 
6: 	"github.com/gen2brain/malgo"
7: )
8: 
9: // AudioError describes a capture error with context.
10: type AudioError struct {
11: 	Type           string
12: 	SamplePosition uint32
13: 	Details        error
14: }
15: 
16: // Error returns the formatted audio error.
17: func (e *AudioError) Error() string {
18: 	return fmt.Sprintf("audio error [%s] at sample %d: %v", e.Type, e.SamplePosition, e.Details)
19: }
20: 
21: // AudioCapture defines the behavior of an audio capture device.
22: type AudioCapture interface {
23: 	Start() error
24: 	Stop()
25: 	Close()
26: 	OnData(func([]float32))
27: 	SampleRate() int
28: 	IsRunning() bool
29: 	Errors() <-chan error
30: }
31: 
32: // AudioConfig configures audio capture settings.
33: type AudioConfig struct {
34: 	SampleRate int
35: 	Channels   int
36: 	DeviceID   string
37: 	Format     FormatType
38: 	OnData     func([]float32)
39: }
40: 
41: // DeviceInfo describes an audio input device.
42: type DeviceInfo struct {
43: 	ID          string
44: 	Name        string
45: 	IsDefault   bool
46: 	SampleRates []int
47: 	Channels    int
48: }
49: 
50: // FormatType identifies a sample format.
51: type FormatType int
52: 
53: const (
54: 	// FormatS16 represents 16-bit signed integer samples.
55: 	FormatS16 FormatType = iota
56: 	// FormatS24 represents 24-bit signed integer samples.
57: 	FormatS24
58: 	// FormatS32 represents 32-bit signed integer samples.
59: 	FormatS32
60: 	// FormatF32 represents 32-bit float samples.
61: 	FormatF32
62: 	// FormatU8 represents 8-bit unsigned integer samples.
63: 	FormatU8
64: )
65: 
66: // MalgoFormat converts FormatType to a malgo format.
67: func (f FormatType) MalgoFormat() malgo.FormatType {
68: 	switch f {
69: 	case FormatS16:
70: 		return malgo.FormatS16
71: 	case FormatS24:
72: 		return malgo.FormatS24
73: 	case FormatS32:
74: 		return malgo.FormatS32
75: 	case FormatF32:
76: 		return malgo.FormatF32
77: 	case FormatU8:
78: 		return malgo.FormatU8
79: 	default:
80: 		return malgo.FormatF32
81: 	}
82: }
83: 
84: var supportedSampleRates = []int{
85: 	8000, 11025, 16000, 22050, 32000, 44100, 48000,
86: 	88200, 96000, 176400, 192000,
87: }
88: 
89: // SupportedSampleRates returns the supported sample rates.
90: func SupportedSampleRates() []int {
91: 	result := make([]int, len(supportedSampleRates))
92: 	copy(result, supportedSampleRates)
93: 	return result
94: }
95: 
96: // IsValidSampleRate reports whether a rate is supported.
97: func IsValidSampleRate(rate int) bool {
98: 	for _, r := range supportedSampleRates {
99: 		if r == rate {
100: 			return true
101: 		}
102: 	}
103: 	return false
104: }

(End of file - total 104 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/audio/audio.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/audio/audio.go</path>
<type>file</type>
<content>1: package audio
2: 
3: import (
4: 	"encoding/binary"
5: 	"fmt"
6: 	"math"
7: 	"unsafe"
8: 
9: 	"github.com/gen2brain/malgo"
10: )
11: 
12: // AudioDevice manages real-time audio capture.
13: type AudioDevice struct {
14: 	context  *malgo.AllocatedContext
15: 	device   *malgo.Device
16: 	onData   func([]float32)
17: 	config   AudioConfig
18: 	running  bool
19: 	errChan  chan error
20: 	deviceID *malgo.DeviceID // keep alive to prevent cgo pointer issue
21: }
22: 
23: // NewAudioDevice initializes a new audio capture device.
24: func NewAudioDevice(cfg AudioConfig) (*AudioDevice, error) {
25: 	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
26: 	if err != nil {
27: 		return nil, fmt.Errorf("failed to init context: %w", err)
28: 	}
29: 
30: 	deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
31: 	deviceConfig.Capture.Format = cfg.Format.MalgoFormat()
32: 	deviceConfig.Capture.Channels = uint32(cfg.Channels)
33: 	deviceConfig.SampleRate = uint32(cfg.SampleRate)
34: 
35: 	var deviceIDPtr *malgo.DeviceID
36: 	if cfg.DeviceID != "" {
37: 		deviceID, err := parseDeviceID(cfg.DeviceID)
38: 		if err != nil {
39: 			return nil, err
40: 		}
41: 		// Store deviceID pointer in struct to prevent it from being garbage collected
42: 		// This fixes the cgo pointer check issue
43: 		deviceIDPtr = &deviceID
44: 		deviceConfig.Capture.DeviceID = unsafe.Pointer(deviceIDPtr)
45: 	}
46: 
47: 	a := &AudioDevice{
48: 		context:  ctx,
49: 		config:   cfg,
50: 		onData:   cfg.OnData,
51: 		errChan:  make(chan error, 100),
52: 		deviceID: deviceIDPtr,
53: 	}
54: 
55: 	deviceCallbacks := malgo.DeviceCallbacks{
56: 		Data: a.onDeviceData,
57: 	}
58: 
59: 	device, err := malgo.InitDevice(ctx.Context, deviceConfig, deviceCallbacks)
60: 	if err != nil {
61: 		ctx.Free()
62: 		return nil, fmt.Errorf("failed to create device: %w", err)
63: 	}
64: 
65: 	a.device = device
66: 
67: 	return a, nil
68: }
69: 
70: func parseDeviceID(id string) (malgo.DeviceID, error) {
71: 	var deviceID malgo.DeviceID
72: 	// The id string could be shorter than malgo.DeviceID size (256 bytes)
73: 	// We just copy what we have.
74: 	if len(id) > len(deviceID) {
75: 		return deviceID, fmt.Errorf("invalid device ID length: too long")
76: 	}
77: 	copy(deviceID[:], id)
78: 	return deviceID, nil
79: }
80: 
81: func (a *AudioDevice) onDeviceData(pOutputSample, pInputSamples []byte, framecount uint32) {
82: 	if a.onData == nil {
83: 		return
84: 	}
85: 
86: 	samples := make([]float32, framecount*uint32(a.config.Channels))
87: 
88: 	for i := uint32(0); i < framecount*uint32(a.config.Channels); i++ {
89: 		offset := i * 4
90: 		if offset+4 > uint32(len(pInputSamples)) {
91: 			select {
92: 			case a.errChan <- &AudioError{
93: 				Type:           "buffer_underrun",
94: 				SamplePosition: i,
95: 				Details:        fmt.Errorf("expected at least %d bytes, got %d", offset+4, len(pInputSamples)),
96: 			}:
97: 			default:
98: 			}
99: 			break
100: 		}
101: 		b := pInputSamples[offset : offset+4]
102: 		samples[i] = float32FromBytes(b)
103: 	}
104: 
105: 	a.onData(samples)
106: }
107: 
108: // Errors returns a channel of audio capture errors.
109: func (a *AudioDevice) Errors() <-chan error {
110: 	return a.errChan
111: }
112: 
113: func float32FromBytes(b []byte) float32 {
114: 	if len(b) < 4 {
115: 		return 0
116: 	}
117: 	bits := binary.LittleEndian.Uint32(b)
118: 	return math.Float32frombits(bits)
119: }
120: 
121: // Start begins audio capture.
122: func (a *AudioDevice) Start() error {
123: 	if err := a.device.Start(); err != nil {
124: 		return fmt.Errorf("failed to start device: %w", err)
125: 	}
126: 	a.running = true
127: 	return nil
128: }
129: 
130: // Stop halts audio capture.
131: func (a *AudioDevice) Stop() {
132: 	a.device.Stop()
133: 	a.running = false
134: }
135: 
136: // Close releases audio resources.
137: func (a *AudioDevice) Close() {
138: 	if a.device != nil {
139: 		a.device.Uninit()
140: 	}
141: 	if a.context != nil {
142: 		a.context.Free()
143: 	}
144: }
145: 
146: // OnData sets the audio callback for captured samples.
147: func (a *AudioDevice) OnData(callback func([]float32)) {
148: 	a.onData = callback
149: }
150: 
151: // SampleRate returns the configured sample rate.
152: func (a *AudioDevice) SampleRate() int {
153: 	return a.config.SampleRate
154: }
155: 
156: // IsRunning reports whether the device is capturing audio.
157: func (a *AudioDevice) IsRunning() bool {
158: 	return a.running
159: }

(End of file - total 159 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/audio/device.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/audio/device.go</path>
<type>file</type>
<content>1: package audio
2: 
3: import (
4: 	"fmt"
5: 
6: 	"github.com/gen2brain/malgo"
7: )
8: 
9: // ListDevices returns the available audio input devices.
10: func ListDevices() ([]DeviceInfo, error) {
11: 	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
12: 	if err != nil {
13: 		return nil, fmt.Errorf("failed to init context: %w", err)
14: 	}
15: 	defer ctx.Free()
16: 
17: 	malgoDevices, err := ctx.Devices(malgo.Capture)
18: 	if err != nil {
19: 		return nil, fmt.Errorf("failed to get devices: %w", err)
20: 	}
21: 
22: 	devices := make([]DeviceInfo, 0, len(malgoDevices))
23: 	for _, d := range malgoDevices {
24: 		id := string(d.ID[:])
25: 		id = trimTrailingZeros(id)
26: 
27: 		info, err := ctx.DeviceInfo(malgo.Capture, d.ID, malgo.Shared)
28: 		var sampleRates []int
29: 		var channels int
30: 		if err != nil {
31: 			devices = append(devices, DeviceInfo{
32: 				ID:          id,
33: 				Name:        d.Name(),
34: 				IsDefault:   d.IsDefault == 1,
35: 				SampleRates: sampleRates,
36: 				Channels:    channels,
37: 			})
38: 			continue
39: 		}
40: 		if len(info.Formats) > 0 {
41: 			channels = int(info.Formats[0].Channels)
42: 			sampleRates = make([]int, 0, len(info.Formats))
43: 			seen := make(map[int]bool)
44: 			for _, f := range info.Formats {
45: 				sr := int(f.SampleRate)
46: 				if !seen[sr] {
47: 					seen[sr] = true
48: 					sampleRates = append(sampleRates, sr)
49: 				}
50: 			}
51: 		}
52: 
53: 		devices = append(devices, DeviceInfo{
54: 			ID:          id,
55: 			Name:        d.Name(),
56: 			IsDefault:   d.IsDefault == 1,
57: 			SampleRates: sampleRates,
58: 			Channels:    channels,
59: 		})
60: 	}
61: 
62: 	return devices, nil
63: }
64: 
65: // GetDefaultInputDevice returns the system default audio input device.
66: func GetDefaultInputDevice() (DeviceInfo, error) {
67: 	devices, err := ListDevices()
68: 	if err != nil {
69: 		return DeviceInfo{}, fmt.Errorf("failed to list devices: %w", err)
70: 	}
71: 
72: 	for _, d := range devices {
73: 		if d.IsDefault {
74: 			return d, nil
75: 		}
76: 	}
77: 
78: 	if len(devices) == 0 {
79: 		return DeviceInfo{}, fmt.Errorf("no audio input devices available")
80: 	}
81: 
82: 	return devices[0], nil
83: }
84: 
85: // GetDeviceInfo finds a device by ID within a list.
86: func GetDeviceInfo(devices []DeviceInfo, id string) (DeviceInfo, error) {
87: 	for _, d := range devices {
88: 		if d.ID == id {
89: 			return d, nil
90: 		}
91: 	}
92: 	return DeviceInfo{}, fmt.Errorf("device not found: %s", id)
93: }
94: 
95: func trimTrailingZeros(s string) string {
96: 	for len(s) > 0 && s[len(s)-1] == 0 {
97: 		s = s[:len(s)-1]
98: 	}
99: 	return s
100: }

(End of file - total 100 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/audio/audio_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/audio/audio_test.go</path>
<type>file</type>
<content>1: package audio
2: 
3: import (
4: 	"testing"
5: )
6: 
7: func TestFloat32FromBytes(t *testing.T) {
8: 	tests := []struct {
9: 		name     string
10: 		input    []byte
11: 		expected float32
12: 	}{
13: 		{
14: 			name:     "valid float 1.0",
15: 			input:    []byte{0x00, 0x00, 0x80, 0x3f},
16: 			expected: 1.0,
17: 		},
18: 		{
19: 			name:     "valid float -1.0",
20: 			input:    []byte{0x00, 0x00, 0x80, 0xbf},
21: 			expected: -1.0,
22: 		},
23: 		{
24: 			name:     "valid float 0.0",
25: 			input:    []byte{0x00, 0x00, 0x00, 0x00},
26: 			expected: 0.0,
27: 		},
28: 		{
29: 			name:     "too short",
30: 			input:    []byte{0x00, 0x00, 0x00},
31: 			expected: 0.0,
32: 		},
33: 		{
34: 			name:     "empty",
35: 			input:    []byte{},
36: 			expected: 0.0,
37: 		},
38: 	}
39: 
40: 	for _, tc := range tests {
41: 		t.Run(tc.name, func(t *testing.T) {
42: 			got := float32FromBytes(tc.input)
43: 			if got != tc.expected {
44: 				t.Errorf("float32FromBytes(%x) = %v; want %v", tc.input, got, tc.expected)
45: 			}
46: 		})
47: 	}
48: }

(End of file - total 48 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/signal/processor.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/signal/processor.go</path>
<type>file</type>
<content>1: package signal
2: 
3: // SignalProcessor converts audio samples into thresholded transitions.
4: type SignalProcessor struct {
5: 	positiveThreshold float32
6: 	negativeThreshold float32
7: 	lastState         int
8: 	sampleRate        int
9: }
10: 
11: // Transition describes a zero-crossing event in the signal.
12: type Transition struct {
13: 	SamplePosition uint64
14: 	Direction      int
15: }
16: 
17: const (
18: 	// DefaultPositiveThreshold is the default positive threshold for detection.
19: 	DefaultPositiveThreshold float32 = 0.1
20: 	// DefaultNegativeThreshold is the default negative threshold for detection.
21: 	DefaultNegativeThreshold float32 = -0.1
22: )
23: 
24: // NewSignalProcessor creates a SignalProcessor for the given sample rate.
25: func NewSignalProcessor(sampleRate int) *SignalProcessor {
26: 	return &SignalProcessor{
27: 		positiveThreshold: DefaultPositiveThreshold,
28: 		negativeThreshold: DefaultNegativeThreshold,
29: 		lastState:         0,
30: 		sampleRate:        sampleRate,
31: 	}
32: }
33: 
34: // Process converts samples into transition events.
35: func (s *SignalProcessor) Process(samples []float32, startSample uint64) []Transition {
36: 	transitions := make([]Transition, 0)
37: 
38: 	for i, sample := range samples {
39: 		currentState := s.determineState(sample)
40: 
41: 		if currentState != s.lastState {
42: 			transitions = append(transitions, Transition{
43: 				SamplePosition: startSample + uint64(i),
44: 				Direction:      currentState - s.lastState,
45: 			})
46: 			s.lastState = currentState
47: 		}
48: 	}
49: 
50: 	return transitions
51: }
52: 
53: func (s *SignalProcessor) determineState(sample float32) int {
54: 	if sample > s.positiveThreshold {
55: 		return 1
56: 	}
57: 	if sample < s.negativeThreshold {
58: 		return 0
59: 	}
60: 	return s.lastState
61: }
62: 
63: func (s *SignalProcessor) SetThresholds(positive, negative float32) {
64: 	s.positiveThreshold = positive
65: 	s.negativeThreshold = negative
66: }
67: 
68: // Reset clears the current threshold state.
69: func (s *SignalProcessor) Reset() {
70: 	s.lastState = 0
71: }
72: 
73: // SampleRate returns the configured sample rate.
74: func (s *SignalProcessor) SampleRate() int {
75: 	return s.sampleRate
76: }

(End of file - total 76 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/signal/threshold.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/signal/threshold.go</path>
<type>file</type>
<content>1: package signal
2: 
3: import "math"
4: 
5: // ThresholdFactor is the multiplier used for peak-based thresholds.
6: const ThresholdFactor = 0.1
7: 
8: // CalculateThresholdsFromPeak derives thresholds from a peak amplitude.
9: func CalculateThresholdsFromPeak(peak float32) (positive, negative float32) {
10: 	positive = peak * ThresholdFactor
11: 	negative = -peak * ThresholdFactor
12: 	return positive, negative
13: }
14: 
15: // CalculateThresholdsFromRMS derives thresholds from RMS amplitude.
16: func CalculateThresholdsFromRMS(rms float32) (positive, negative float32) {
17: 	factor := 3.0
18: 	positive = rms * float32(factor)
19: 	negative = -rms * float32(factor)
20: 	return positive, negative
21: }
22: 
23: // AutoAdjustThresholds updates thresholds based on current samples.
24: func (s *SignalProcessor) AutoAdjustThresholds(samples []float32) {
25: 	peak := CalculatePeak(samples)
26: 	if peak > 0 {
27: 		s.positiveThreshold = peak * ThresholdFactor
28: 		s.negativeThreshold = -peak * ThresholdFactor
29: 	}
30: }
31: 
32: // CalculatePeak returns the maximum absolute sample value.
33: func CalculatePeak(samples []float32) float32 {
34: 	var peak float32
35: 	for _, s := range samples {
36: 		abs := s
37: 		if abs < 0 {
38: 			abs = -abs
39: 		}
40: 		if abs > peak {
41: 			peak = abs
42: 		}
43: 	}
44: 	return peak
45: }
46: 
47: // CalculateRMS returns the root-mean-square amplitude.
48: func CalculateRMS(samples []float32) float32 {
49: 	if len(samples) == 0 {
50: 		return 0
51: 	}
52: 
53: 	var sum float64
54: 	for _, s := range samples {
55: 		sum += float64(s * s)
56: 	}
57: 	return float32(math.Sqrt(sum / float64(len(samples))))
58: }
59: 
60: // CalculateDBFS converts amplitude to decibels relative to full scale.
61: func CalculateDBFS(amplitude float32) float32 {
62: 	if amplitude <= 0 {
63: 		return -120
64: 	}
65: 	return 20 * float32(math.Log10(float64(amplitude)))
66: }

(End of file - total 66 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/signal/quality.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/signal/quality.go</path>
<type>file</type>
<content>1: package signal
2: 
3: // SignalQuality summarizes measured signal metrics.
4: type SignalQuality struct {
5: 	PeakAmplitude float32
6: 	RMSAmplitude  float32
7: 	DBFS          float32
8: 	IsClipping    bool
9: 	IsValid       bool
10: 	Level         SignalLevel
11: }
12: 
13: // SignalLevel categorizes signal strength.
14: type SignalLevel int
15: 
16: const (
17: 	// SignalLevelNone indicates no usable signal.
18: 	SignalLevelNone SignalLevel = iota
19: 	// SignalLevelWeak indicates a weak signal.
20: 	SignalLevelWeak
21: 	// SignalLevelGood indicates a strong signal.
22: 	SignalLevelGood
23: 	// SignalLevelClipping indicates a clipping signal.
24: 	SignalLevelClipping
25: )
26: 
27: const (
28: 	// DBFSNoSignal is the threshold for no-signal classification.
29: 	DBFSNoSignal float32 = -36
30: 	// DBFSWeakSignal is the threshold for weak signal classification.
31: 	DBFSWeakSignal float32 = -24
32: 	// DBFSGoodSignal is the threshold for good signal classification.
33: 	DBFSGoodSignal float32 = -6
34: 	// DBFSClipping is the threshold for clipping classification.
35: 	DBFSClipping float32 = -3
36: )
37: 
38: // AnalyzeSignalQuality calculates signal metrics for a sample buffer.
39: func AnalyzeSignalQuality(samples []float32) SignalQuality {
40: 	peak := CalculatePeak(samples)
41: 	rms := CalculateRMS(samples)
42: 	dbfs := CalculateDBFS(rms)
43: 
44: 	quality := SignalQuality{
45: 		PeakAmplitude: peak,
46: 		RMSAmplitude:  rms,
47: 		DBFS:          dbfs,
48: 		IsClipping:    peak > 0.999,
49: 		IsValid:       true,
50: 	}
51: 
52: 	quality.Level = classifySignalLevel(dbfs)
53: 
54: 	return quality
55: }
56: 
57: func classifySignalLevel(dbfs float32) SignalLevel {
58: 	switch {
59: 	case dbfs < DBFSNoSignal:
60: 		return SignalLevelNone
61: 	case dbfs < DBFSWeakSignal:
62: 		return SignalLevelWeak
63: 	case dbfs < DBFSClipping:
64: 		return SignalLevelGood
65: 	default:
66: 		return SignalLevelClipping
67: 	}
68: }
69: 
70: func (q SignalQuality) String() string {
71: 	switch q.Level {
72: 	case SignalLevelNone:
73: 		return "No signal"
74: 	case SignalLevelWeak:
75: 		return "Weak signal"
76: 	case SignalLevelGood:
77: 		return "Good signal"
78: 	case SignalLevelClipping:
79: 		return "Clipping"
80: 	default:
81: 		return "Unknown"
82: 	}
83: }
84: 
85: // LevelShortString returns a short string label for a SignalLevel.
86: func LevelShortString(level SignalLevel) string {
87: 	switch level {
88: 	case SignalLevelNone:
89: 		return "No signal"
90: 	case SignalLevelWeak:
91: 		return "Weak"
92: 	case SignalLevelGood:
93: 		return "Good"
94: 	case SignalLevelClipping:
95: 		return "Clipping"
96: 	default:
97: 		return "Unknown"
98: 	}
99: }
100: 
101: // LevelBar returns a text bar visualizing signal level.
102: func LevelBar(level SignalLevel) string {
103: 	var filled int
104: 	switch level {
105: 	case SignalLevelNone:
106: 		filled = 0
107: 	case SignalLevelWeak:
108: 		filled = 3
109: 	case SignalLevelGood:
110: 		filled = 7
111: 	case SignalLevelClipping:
112: 		filled = 10
113: 	}
114: 
115: 	bar := ""
116: 	for i := 0; i < 10; i++ {
117: 		if i < filled {
118: 			bar += "█"
119: 		} else {
120: 			bar += "░"
121: 		}
122: 	}
123: 
124: 	return bar
125: }

(End of file - total 125 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/signal/signal_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/signal/signal_test.go</path>
<type>file</type>
<content>1: package signal
2: 
3: import (
4: 	"math"
5: 	"testing"
6: )
7: 
8: func TestSignalProcessor_Process(t *testing.T) {
9: 	sp := NewSignalProcessor(48000)
10: 
11: 	samples := []float32{
12: 		0.0, 0.05, 0.1, 0.15, 0.2, 0.15, 0.1, 0.05,
13: 		0.0, -0.05, -0.1, -0.15, -0.2, -0.15, -0.1, -0.05,
14: 	}
15: 
16: 	transitions := sp.Process(samples, 0)
17: 
18: 	if len(transitions) != 2 {
19: 		t.Errorf("expected 2 transitions, got %d", len(transitions))
20: 	}
21: 
22: 	if transitions[0].Direction != 1 {
23: 		t.Errorf("expected rising edge, got %d", transitions[0].Direction)
24: 	}
25: 
26: 	if transitions[1].Direction != -1 {
27: 		t.Errorf("expected falling edge, got %d", transitions[1].Direction)
28: 	}
29: }
30: 
31: func TestSignalProcessor_Hysteresis(t *testing.T) {
32: 	sp := NewSignalProcessor(48000)
33: 	sp.SetThresholds(0.1, -0.1)
34: 
35: 	samples := []float32{
36: 		0.05, 0.08, 0.09, 0.095, 0.1, 0.15,
37: 	}
38: 
39: 	transitions := sp.Process(samples, 0)
40: 
41: 	if len(transitions) != 1 {
42: 		t.Errorf("expected 1 transition due to hysteresis, got %d", len(transitions))
43: 	}
44: }
45: 
46: func TestSignalProcessor_Reset(t *testing.T) {
47: 	sp := NewSignalProcessor(48000)
48: 
49: 	sp.Process([]float32{0.2}, 0)
50: 
51: 	sp.Reset()
52: 
53: 	if sp.lastState != 0 {
54: 		t.Errorf("expected lastState to be 0 after reset, got %d", sp.lastState)
55: 	}
56: }
57: 
58: func TestCalculatePeak(t *testing.T) {
59: 	samples := []float32{0.1, -0.2, 0.15, -0.25, 0.05}
60: 
61: 	peak := CalculatePeak(samples)
62: 
63: 	if peak != 0.25 {
64: 		t.Errorf("expected peak 0.25, got %f", peak)
65: 	}
66: }
67: 
68: func TestCalculateRMS(t *testing.T) {
69: 	samples := []float32{1.0, -1.0, 1.0, -1.0}
70: 
71: 	rms := CalculateRMS(samples)
72: 
73: 	if math.Abs(float64(rms)-1.0) > 0.001 {
74: 		t.Errorf("expected RMS 1.0, got %f", rms)
75: 	}
76: }
77: 
78: func TestCalculateDBFS(t *testing.T) {
79: 	tests := []struct {
80: 		amplitude float32
81: 		expected  float32
82: 	}{
83: 		{1.0, 0},
84: 		{0.5, -6.02},
85: 		{0.25, -12.04},
86: 		{0.0, -120},
87: 	}
88: 
89: 	for _, tt := range tests {
90: 		dbfs := CalculateDBFS(tt.amplitude)
91: 		if math.Abs(float64(dbfs)-float64(tt.expected)) > 0.1 {
92: 			t.Errorf("expected DBFS %f, got %f for amplitude %f", tt.expected, dbfs, tt.amplitude)
93: 		}
94: 	}
95: }
96: 
97: func TestCalculateThresholdsFromPeak(t *testing.T) {
98: 	positive, negative := CalculateThresholdsFromPeak(1.0)
99: 
100: 	if positive != 0.1 {
101: 		t.Errorf("expected positive threshold 0.1, got %f", positive)
102: 	}
103: 	if negative != -0.1 {
104: 		t.Errorf("expected negative threshold -0.1, got %f", negative)
105: 	}
106: }
107: 
108: func TestAnalyzeSignalQuality_GoodSignal(t *testing.T) {
109: 	samples := make([]float32, 480)
110: 	for i := range samples {
111: 		samples[i] = float32(i%100) / 100.0 * 0.3
112: 	}
113: 
114: 	quality := AnalyzeSignalQuality(samples)
115: 
116: 	if quality.Level != SignalLevelGood {
117: 		t.Errorf("expected SignalLevelGood, got %v", quality.Level)
118: 	}
119: 	if quality.IsClipping {
120: 		t.Error("expected no clipping")
121: 	}
122: }
123: 
124: func TestAnalyzeSignalQuality_Clipping(t *testing.T) {
125: 	samples := []float32{1.0, 1.0, 1.0, 1.0}
126: 
127: 	quality := AnalyzeSignalQuality(samples)
128: 
129: 	if !quality.IsClipping {
130: 		t.Error("expected clipping to be detected")
131: 	}
132: 	if quality.Level != SignalLevelClipping {
133: 		t.Errorf("expected SignalLevelClipping, got %v", quality.Level)
134: 	}
135: }
136: 
137: func TestSignalProcessor_AutoAdjustThresholds(t *testing.T) {
138: 	sp := NewSignalProcessor(48000)
139: 
140: 	samples := []float32{0.5, -0.5, 0.5, -0.5}
141: 
142: 	sp.AutoAdjustThresholds(samples)
143: 
144: 	if sp.positiveThreshold <= 0 {
145: 		t.Error("expected positive threshold to be set")
146: 	}
147: 	if sp.negativeThreshold >= 0 {
148: 		t.Error("expected negative threshold to be set")
149: 	}
150: }
151: 
152: func generateSineWave(freq, sampleRate, amplitude float64, durationSec float64) []float32 {
153: 	samples := make([]float32, int(durationSec*float64(sampleRate)))
154: 	for i := range samples {
155: 		samples[i] = float32(amplitude * math.Sin(2.0*math.Pi*freq*float64(i)/float64(sampleRate)))
156: 	}
157: 	return samples
158: }
159: 
160: func addNoise(samples []float32, noiseAmplitude float32) {
161: 	for i := range samples {
162: 		// simple pseudo-random noise
163: 		noise := float32((i%100)-50) / 50.0 * noiseAmplitude
164: 		samples[i] += noise
165: 	}
166: }
167: 
168: func TestSignalProcessor_VaryingLevels(t *testing.T) {
169: 	levels := []float32{
170: 		float32(math.Pow(10, -3.0/20.0)),  // -3dB
171: 		float32(math.Pow(10, -18.0/20.0)), // -18dB
172: 		float32(math.Pow(10, -36.0/20.0)), // -36dB
173: 	}
174: 
175: 	for _, amp := range levels {
176: 		sp := NewSignalProcessor(48000)
177: 		samples := generateSineWave(1000, 48000, float64(amp), 0.1) // 1kHz sine wave
178: 
179: 		sp.AutoAdjustThresholds(samples)
180: 		transitions := sp.Process(samples, 0)
181: 
182: 		// 1kHz sine wave for 0.1s should have ~200 transitions
183: 		if len(transitions) < 190 || len(transitions) > 210 {
184: 			t.Errorf("expected ~200 transitions for amplitude %f, got %d", amp, len(transitions))
185: 		}
186: 	}
187: }
188: 
189: func TestSignalProcessor_NoiseRejection(t *testing.T) {
190: 	sp := NewSignalProcessor(48000)
191: 	samples := generateSineWave(1000, 48000, 0.5, 0.1) // 1kHz sine wave, 0.5 amp
192: 
193: 	// Add noise that is below the threshold
194: 	addNoise(samples, 0.05)
195: 
196: 	sp.AutoAdjustThresholds(samples) // thresholds will be around +/- 0.5
197: 	transitions := sp.Process(samples, 0)
198: 
199: 	if len(transitions) < 190 || len(transitions) > 210 {
200: 		t.Errorf("expected noise rejection to still yield ~200 transitions, got %d", len(transitions))
201: 	}
202: }
203: 
204: func TestSignalProcessor_PhaseInversion(t *testing.T) {
205: 	sp := NewSignalProcessor(48000)
206: 
207: 	samples := generateSineWave(1000, 48000, 0.5, 0.01)
208: 
209: 	// Invert phase
210: 	for i := range samples {
211: 		samples[i] = -samples[i]
212: 	}
213: 
214: 	transitions := sp.Process(samples, 0)
215: 
216: 	if len(transitions) == 0 {
217: 		t.Error("expected transitions even with phase inversion")
218: 	}
219: }
220: 
221: func TestSignalProcessor_DropoutRecovery(t *testing.T) {
222: 	sp := NewSignalProcessor(48000)
223: 
224: 	samples := generateSineWave(1000, 48000, 0.5, 0.1)
225: 
226: 	// Introduce a dropout (zero signal) in the middle
227: 	for i := 2000; i < 2500; i++ {
228: 		samples[i] = 0.0
229: 	}
230: 
231: 	transitions := sp.Process(samples, 0)
232: 
233: 	// We expect slightly fewer transitions due to dropout, but it should recover
234: 	if len(transitions) < 170 || len(transitions) > 195 {
235: 		t.Errorf("expected dropout recovery to yield ~180-190 transitions, got %d", len(transitions))
236: 	}
237: }

(End of file - total 237 lines)
</content>
```

---

## Assistant (Plan · claude-opus-4-6 · 6.0s)

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/tracker/transition.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/tracker/transition.go</path>
<type>file</type>
<content>1: package tracker
2: 
3: import (
4: 	"goltclib/internal/ltc"
5: 	"goltclib/internal/signal"
6: 	"math"
7: )
8: 
9: // BitEvent represents a decoded Manchester bit with timing metadata.
10: type BitEvent struct {
11: 	BitValue    int
12: 	SampleStart uint64
13: 	SampleEnd   uint64
14: 	Transitions int
15: 	Confidence  float64
16: }
17: 
18: // TransitionTracker accumulates transitions and emits bit events.
19: type TransitionTracker struct {
20: 	sampleRate   int
21: 	frameRate    float64
22: 	transitions  []signal.Transition
23: 	lastPosition uint64
24: 	state        TrackerState
25: 	clock        *BitClock
26: }
27: 
28: // TrackerState describes the bit tracking state.
29: type TrackerState int
30: 
31: const (
32: 	// StateSearching indicates the tracker is searching for sync.
33: 	StateSearching TrackerState = iota // Looking for initial sync
34: 	// StateTracking indicates transitions are being tracked.
35: 	StateTracking // Found transitions, accumulating
36: 	// StateLocked indicates a stable bit clock has been achieved.
37: 	StateLocked // Stable bit clock achieved
38: )
39: 
40: // Note: State machine defined but not actively used in current implementation.
41: // Reserved for future enhancements (e.g., signal quality metrics, adaptive thresholding).
42: 
43: // SpeedInfo reports the measured playback speed.
44: type SpeedInfo struct {
45: 	NominalSpeed float64
46: 	ActualSpeed  float64
47: 	IsValid      bool
48: }
49: 
50: // TransitionTrackerInterface defines transition tracking behavior.
51: type TransitionTrackerInterface interface {
52: 	AddTransition(signal.Transition)
53: 	GetBitEvents() []BitEvent
54: 	DetectFrameRate([]BitEvent) float64
55: 	GetSpeed() SpeedInfo
56: 	Reset()
57: }
58: 
59: // NewTransitionTracker constructs a TransitionTracker.
60: func NewTransitionTracker(sampleRate int, frameRate float64) *TransitionTracker {
61: 	return &TransitionTracker{
62: 		sampleRate:  sampleRate,
63: 		frameRate:   frameRate,
64: 		transitions: make([]signal.Transition, 0),
65: 		state:       StateSearching,
66: 		clock:       NewBitClock(sampleRate, frameRate),
67: 	}
68: }
69: 
70: // AddTransition appends a new transition for processing.
71: func (t *TransitionTracker) AddTransition(trans signal.Transition) {
72: 	t.transitions = append(t.transitions, trans)
73: 	t.lastPosition = trans.SamplePosition
74: }
75: 
76: // GetBitEvents returns decoded bit events from the current transitions.
77: func (t *TransitionTracker) GetBitEvents() []BitEvent {
78: 	bitEvents := t.clock.ProcessTransitions(t.transitions)
79: 	t.transitions = t.transitions[:0]
80: 	return bitEvents
81: }
82: 
83: // DetectFrameRate returns the current frame rate.
84: func (t *TransitionTracker) DetectFrameRate(bitEvents []BitEvent) float64 {
85: 	// Disable auto frame rate detection from bit timing - it's too unreliable
86: 	// Frame rate will be determined by the timecode parser based on frame numbers
87: 	return t.frameRate
88: }
89: 
90: func closestFrameRate(fps float64) float64 {
91: 	frameRates := []float64{ltc.FrameRate24, ltc.FrameRate25, ltc.FrameRate2997, ltc.FrameRate30}
92: 	closest := frameRates[0]
93: 	minDiff := math.Abs(fps - closest)
94: 
95: 	for _, fr := range frameRates {
96: 		diff := math.Abs(fps - fr)
97: 		if diff < minDiff {
98: 			minDiff = diff
99: 			closest = fr
100: 		}
101: 	}
102: 
103: 	return closest
104: }
105: 
106: func (t *TransitionTracker) GetSpeed() SpeedInfo {
107: 	if len(t.transitions) < 2 {
108: 		return SpeedInfo{IsValid: false}
109: 	}
110: 
111: 	firstPeriod := t.transitions[1].SamplePosition - t.transitions[0].SamplePosition
112: 	expectedPeriod := float64(t.sampleRate) / (80.0 * t.frameRate)
113: 
114: 	if firstPeriod == 0 {
115: 		return SpeedInfo{IsValid: false}
116: 	}
117: 
118: 	actualSpeed := expectedPeriod / float64(firstPeriod)
119: 
120: 	return SpeedInfo{
121: 		NominalSpeed: 1.0,
122: 		ActualSpeed:  actualSpeed,
123: 		IsValid:      true,
124: 	}
125: }
126: 
127: // Reset clears the tracker state.
128: func (t *TransitionTracker) Reset() {
129: 	t.transitions = t.transitions[:0]
130: 	t.lastPosition = 0
131: 	t.state = StateSearching
132: 	t.clock.Reset()
133: }
134: 
135: // State returns the current tracker state.
136: func (t *TransitionTracker) State() TrackerState {
137: 	return t.state
138: }
139: 
140: // SetFrameRate updates the tracker frame rate and clock.
141: func (t *TransitionTracker) SetFrameRate(fps float64) {
142: 	t.frameRate = fps
143: 	if t.clock != nil {
144: 		t.clock.SetFrameRate(fps)
145: 	}
146: }

(End of file - total 146 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/tracker/clock.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/tracker/clock.go</path>
<type>file</type>
<content>1: package tracker
2: 
3: import (
4: 	"goltclib/internal/signal"
5: 	"math"
6: )
7: 
8: // BitClock converts transitions into Manchester bit events.
9: type BitClock struct {
10: 	sampleRate   int
11: 	frameRate    float64
12: 	clockTarget  float64
13: 	lastPosition uint64
14: 	halfOne      bool
15: 	initialized  bool
16: 
17: 	bitCount int
18: }
19: 
20: // NewBitClock constructs a BitClock with the given sample and frame rates.
21: func NewBitClock(sampleRate int, frameRate float64) *BitClock {
22: 	clockTarget := float64(sampleRate) / (80.0 * frameRate)
23: 	return &BitClock{
24: 		sampleRate:  sampleRate,
25: 		frameRate:   frameRate,
26: 		clockTarget: clockTarget,
27: 		halfOne:     false,
28: 	}
29: }
30: 
31: // ProcessTransitions converts transitions into bit events.
32: func (bc *BitClock) ProcessTransitions(transitions []signal.Transition) []BitEvent {
33: 	if len(transitions) == 0 {
34: 		return nil
35: 	}
36: 
37: 	bitEvents := make([]BitEvent, 0)
38: 
39: 	for _, trans := range transitions {
40: 		if !bc.initialized {
41: 			bc.lastPosition = trans.SamplePosition
42: 			bc.initialized = true
43: 			continue
44: 		}
45: 
46: 		dt := float64(trans.SamplePosition - bc.lastPosition)
47: 
48: 		// Ignore noise/glitches (less than 1/3 of a cell)
49: 		if dt < bc.clockTarget*0.33 {
50: 			continue
51: 		}
52: 
53: 		bc.lastPosition = trans.SamplePosition
54: 
55: 		// A dropout or severe speed change - reset state
56: 		if dt > bc.clockTarget*1.75 {
57: 			bc.halfOne = false
58: 			continue
59: 		}
60: 
61: 		// Threshold for deciding between half and full clock is typically around 0.75 * clockTarget
62: 		isFullClock := dt > bc.clockTarget*0.75
63: 
64: 		if isFullClock {
65: 			if bc.halfOne {
66: 				// We missed a transition, reset halfOne
67: 				bc.halfOne = false
68: 			}
69: 
70: 			conf := 1.0 - math.Abs(dt-bc.clockTarget)/bc.clockTarget
71: 			if conf < 0 {
72: 				conf = 0
73: 			}
74: 
75: 			bitEvents = append(bitEvents, BitEvent{
76: 				BitValue:    0,
77: 				SampleStart: trans.SamplePosition - uint64(dt),
78: 				SampleEnd:   trans.SamplePosition,
79: 				Transitions: 1,
80: 				Confidence:  conf,
81: 			})
82: 			bc.bitCount++
83: 
84: 			// Smooth clock target
85: 			bc.clockTarget = (bc.clockTarget*7.0 + dt) / 8.0
86: 		} else {
87: 			if bc.halfOne {
88: 				// Second half of a '1'
89: 				bc.halfOne = false
90: 
91: 				conf := 1.0 - math.Abs(dt-(bc.clockTarget/2))/(bc.clockTarget/2)
92: 				if conf < 0 {
93: 					conf = 0
94: 				}
95: 
96: 				bitEvents = append(bitEvents, BitEvent{
97: 					BitValue:    1,
98: 					SampleStart: trans.SamplePosition - uint64(dt)*2,
99: 					SampleEnd:   trans.SamplePosition,
100: 					Transitions: 2,
101: 					Confidence:  conf,
102: 				})
103: 				bc.bitCount++
104: 
105: 				// Smooth clock target based on the full bit length (2 * dt)
106: 				bc.clockTarget = (bc.clockTarget*7.0 + dt*2.0) / 8.0
107: 			} else {
108: 				// First half of a '1'
109: 				bc.halfOne = true
110: 			}
111: 		}
112: 	}
113: 
114: 	return bitEvents
115: }
116: 
117: // SetFrameRate updates the clock target for a new frame rate.
118: func (bc *BitClock) SetFrameRate(fps float64) {
119: 	bc.frameRate = fps
120: 	bc.clockTarget = float64(bc.sampleRate) / (80.0 * fps)
121: }
122: 
123: // Reset clears the internal clock state.
124: func (bc *BitClock) Reset() {
125: 	bc.bitCount = 0
126: 	bc.lastPosition = 0
127: 	bc.halfOne = false
128: 	bc.initialized = false
129: 	bc.clockTarget = float64(bc.sampleRate) / (80.0 * bc.frameRate)
130: }
131: 
132: // BitPeriod returns the current bit period in samples.
133: func (bc *BitClock) BitPeriod() uint64 {
134: 	return uint64(bc.clockTarget)
135: }
136: 
137: // BitCount returns the number of bits produced since last reset.
138: func (bc *BitClock) BitCount() int {
139: 	return bc.bitCount
140: }

(End of file - total 140 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/tracker/framerate.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/tracker/framerate.go</path>
<type>file</type>
<content>1: package tracker
2: 
3: import (
4: 	"goltclib/internal/ltc"
5: 	"math"
6: )
7: 
8: // FrameRateDetector estimates frame rate from observed sample spacing.
9: type FrameRateDetector struct {
10: 	sampleRate int
11: 	frameRates []float64
12: 	history    []float64
13: 	windowSize int
14: }
15: 
16: // StandardFrameRates lists supported LTC frame rates.
17: var StandardFrameRates = []float64{ltc.FrameRate24, ltc.FrameRate25, ltc.FrameRate2997, ltc.FrameRate30}
18: 
19: // NewFrameRateDetector creates a detector for the given sample rate.
20: func NewFrameRateDetector(sampleRate int) *FrameRateDetector {
21: 	return &FrameRateDetector{
22: 		sampleRate: sampleRate,
23: 		frameRates: StandardFrameRates,
24: 		history:    make([]float64, 0),
25: 		windowSize: 5,
26: 	}
27: }
28: 
29: // AddSample records a samples-per-frame observation.
30: func (frd *FrameRateDetector) AddSample(samplesPerFrame float64) {
31: 	if samplesPerFrame <= 0 {
32: 		return
33: 	}
34: 
35: 	detectedFPS := float64(frd.sampleRate) / samplesPerFrame
36: 	frd.history = append(frd.history, detectedFPS)
37: 
38: 	if len(frd.history) > frd.windowSize {
39: 		frd.history = frd.history[1:]
40: 	}
41: }
42: 
43: // Detect returns the closest standard frame rate for the current history.
44: func (frd *FrameRateDetector) Detect() float64 {
45: 	if len(frd.history) == 0 {
46: 		return ltc.FrameRate30
47: 	}
48: 
49: 	var sum float64
50: 	for _, fps := range frd.history {
51: 		sum += fps
52: 	}
53: 	averageFPS := sum / float64(len(frd.history))
54: 
55: 	return findClosestFrameRate(averageFPS, frd.frameRates)
56: }
57: 
58: func findClosestFrameRate(fps float64, rates []float64) float64 {
59: 	closest := rates[0]
60: 	minDiff := math.Abs(fps - closest)
61: 
62: 	for _, r := range rates {
63: 		diff := math.Abs(fps - r)
64: 		if diff < minDiff {
65: 			minDiff = diff
66: 			closest = r
67: 		}
68: 	}
69: 
70: 	return closest
71: }
72: 
73: func (frd *FrameRateDetector) Reset() {
74: 	frd.history = frd.history[:0]
75: }
76: 
77: // SetWindowSize updates the moving average window size.
78: func (frd *FrameRateDetector) SetWindowSize(size int) {
79: 	if size > 0 {
80: 		frd.windowSize = size
81: 		if len(frd.history) > size {
82: 			frd.history = frd.history[len(frd.history)-size:]
83: 		}
84: 	}
85: }
86: 
87: // CalculateBitPeriod returns the nominal bit period in samples.
88: func CalculateBitPeriod(sampleRate int, frameRate float64) uint64 {
89: 	return uint64(float64(sampleRate) / (80.0 * frameRate))
90: }
91: 
92: // CalculateSamplesPerFrame returns samples per LTC frame.
93: func CalculateSamplesPerFrame(sampleRate int, frameRate float64) float64 {
94: 	return float64(sampleRate) / frameRate
95: }

(End of file - total 95 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/tracker/tracker_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/tracker/tracker_test.go</path>
<type>file</type>
<content>1: package tracker
2: 
3: import (
4: 	"math"
5: 	"testing"
6: 
7: 	"goltclib/internal/ltc"
8: 	"goltclib/internal/signal"
9: )
10: 
11: func TestBitClock_ProcessTransitions(t *testing.T) {
12: 	bc := NewBitClock(48000, ltc.FrameRate30) // clockTarget = 20
13: 
14: 	transitions := []signal.Transition{
15: 		{SamplePosition: 0, Direction: 1},
16: 		{SamplePosition: 10, Direction: -1}, // First half of 1
17: 		{SamplePosition: 20, Direction: 1},  // Second half of 1 -> outputs 1
18: 		{SamplePosition: 40, Direction: -1}, // Full clock -> outputs 0
19: 	}
20: 
21: 	events := bc.ProcessTransitions(transitions)
22: 
23: 	if len(events) != 2 {
24: 		t.Fatalf("expected 2 bit events, got %d", len(events))
25: 	}
26: 	if events[0].BitValue != 1 {
27: 		t.Errorf("expected first bit 1, got %d", events[0].BitValue)
28: 	}
29: 	if events[1].BitValue != 0 {
30: 		t.Errorf("expected second bit 0, got %d", events[1].BitValue)
31: 	}
32: }
33: 
34: func TestBitClock_BitPeriod(t *testing.T) {
35: 	bc := NewBitClock(48000, ltc.FrameRate30)
36: 	bitPeriod := bc.BitPeriod()
37: 
38: 	expected := uint64(48000 / (80 * 30))
39: 	if bitPeriod != expected {
40: 		t.Errorf("expected bit period %d, got %d", expected, bitPeriod)
41: 	}
42: }
43: 
44: func TestTransitionTracker_AddTransition(t *testing.T) {
45: 	tt := NewTransitionTracker(48000, ltc.FrameRate30)
46: 
47: 	tt.AddTransition(signal.Transition{SamplePosition: 100, Direction: 1})
48: 	tt.AddTransition(signal.Transition{SamplePosition: 200, Direction: -1})
49: 
50: 	if len(tt.transitions) != 2 {
51: 		t.Errorf("expected 2 transitions, got %d", len(tt.transitions))
52: 	}
53: }
54: 
55: func TestTransitionTracker_Reset(t *testing.T) {
56: 	tt := NewTransitionTracker(48000, ltc.FrameRate30)
57: 	tt.AddTransition(signal.Transition{SamplePosition: 100, Direction: 1})
58: 
59: 	tt.Reset()
60: 
61: 	if len(tt.transitions) != 0 {
62: 		t.Errorf("expected 0 transitions after reset, got %d", len(tt.transitions))
63: 	}
64: }
65: 
66: func TestTransitionTracker_SetFrameRate(t *testing.T) {
67: 	tt := NewTransitionTracker(48000, ltc.FrameRate30)
68: 	tt.SetFrameRate(ltc.FrameRate25)
69: 
70: 	if tt.frameRate != ltc.FrameRate25 {
71: 		t.Errorf("expected frame rate 25, got %f", tt.frameRate)
72: 	}
73: }
74: 
75: func TestSpeedInfo(t *testing.T) {
76: 	speed := SpeedInfo{
77: 		NominalSpeed: 1.0,
78: 		ActualSpeed:  1.0,
79: 		IsValid:      true,
80: 	}
81: 
82: 	if !speed.IsValid {
83: 		t.Error("expected IsValid to be true")
84: 	}
85: 	if speed.NominalSpeed != 1.0 {
86: 		t.Errorf("expected NominalSpeed 1.0, got %f", speed.NominalSpeed)
87: 	}
88: }
89: 
90: func TestClosestFrameRate(t *testing.T) {
91: 	tests := []struct {
92: 		input    float64
93: 		expected float64
94: 	}{
95: 		{ltc.FrameRate24, ltc.FrameRate24},
96: 		{24.9, ltc.FrameRate25},
97: 		{29.0, ltc.FrameRate2997},
98: 		{29.9, ltc.FrameRate2997},
99: 		{ltc.FrameRate30, ltc.FrameRate30},
100: 		{25.5, ltc.FrameRate25},
101: 	}
102: 
103: 	for _, tt := range tests {
104: 		result := closestFrameRate(tt.input)
105: 		if math.Abs(result-tt.expected) > 0.01 {
106: 			t.Errorf("expected %f for input %f, got %f", tt.expected, tt.input, result)
107: 		}
108: 	}
109: }
110: 
111: func TestCalculateBitPeriod(t *testing.T) {
112: 	tests := []struct {
113: 		sampleRate int
114: 		frameRate  float64
115: 		expected   uint64
116: 	}{
117: 		{48000, ltc.FrameRate24, 25},
118: 		{48000, ltc.FrameRate25, 24},
119: 		{48000, ltc.FrameRate2997, 20},
120: 		{48000, ltc.FrameRate30, 20},
121: 		{44100, ltc.FrameRate30, 18},
122: 	}
123: 
124: 	for _, tt := range tests {
125: 		result := CalculateBitPeriod(tt.sampleRate, tt.frameRate)
126: 		if result != tt.expected {
127: 			t.Errorf("expected %d for sampleRate=%d fps=%.2f, got %d",
128: 				tt.expected, tt.sampleRate, tt.frameRate, result)
129: 		}
130: 	}
131: }
132: 
133: func TestFrameRateDetector(t *testing.T) {
134: 	frd := NewFrameRateDetector(48000)
135: 
136: 	samplesPerFrame := 48000.0 / ltc.FrameRate30
137: 	frd.AddSample(samplesPerFrame)
138: 
139: 	detected := frd.Detect()
140: 	if math.Abs(detected-ltc.FrameRate30) > 0.01 {
141: 		t.Errorf("expected 30 fps, got %f", detected)
142: 	}
143: }
144: 
145: func TestFrameRateDetector_Reset(t *testing.T) {
146: 	frd := NewFrameRateDetector(48000)
147: 	frd.AddSample(1600)
148: 	frd.Reset()
149: 
150: 	if len(frd.history) != 0 {
151: 		t.Errorf("expected empty history after reset, got %d", len(frd.history))
152: 	}
153: }
154: 
155: func TestFrameRateDetector_MultipleSamples(t *testing.T) {
156: 	frd := NewFrameRateDetector(48000)
157: 	frd.SetWindowSize(3)
158: 
159: 	frd.AddSample(2000)
160: 	frd.AddSample(2000)
161: 	frd.AddSample(2000)
162: 
163: 	detected := frd.Detect()
164: 	if detected != ltc.FrameRate24 {
165: 		t.Errorf("expected 24 fps, got %f", detected)
166: 	}
167: }

(End of file - total 167 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/aligner/aligner.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/aligner/aligner.go</path>
<type>file</type>
<content>1: package aligner
2: 
3: const (
4: 	// SyncWord is the 16-bit LTC frame sync pattern.
5: 	SyncWord = 0x3FFD
6: 	// FrameBits is the total number of bits in an LTC frame.
7: 	FrameBits = 80
8: 
9: 	syncWordBits  = 16
10: 	payloadBits   = FrameBits - syncWordBits
11: 	maxBufferBits = 1024
12: 	minTailBits   = payloadBits + syncWordBits - 1
13: )
14: 
15: type FrameAligner struct {
16: 	syncWord   uint16
17: 	syncMask   uint16
18: 	bitBuffer  []int
19: 	maxBuffer  int
20: 	aligned    bool
21: 	frameStart int
22: }
23: 
24: // NewFrameAligner creates a FrameAligner with default settings.
25: func NewFrameAligner() *FrameAligner {
26: 	return &FrameAligner{
27: 		syncWord:   SyncWord,
28: 		syncMask:   0xFFFF,
29: 		bitBuffer:  make([]int, 0),
30: 		maxBuffer:  maxBufferBits,
31: 		aligned:    false,
32: 		frameStart: -1,
33: 	}
34: }
35: 
36: // AlignedFrame represents a recovered 80-bit frame and its direction.
37: type AlignedFrame struct {
38: 	Bits    []int
39: 	Reverse bool
40: }
41: 
42: var (
43: 	syncWordFirst8       = []int{0, 0, 1, 1, 1, 1, 1, 1}
44: 	syncWordLast8        = []int{1, 1, 1, 1, 1, 1, 0, 1}
45: 	reverseSyncWordFirst = []int{1, 0, 1, 1, 1, 1, 1, 1}
46: 	reverseSyncWordLast  = []int{1, 1, 1, 1, 1, 1, 0, 0}
47: )
48: 
49: func (f *FrameAligner) ProcessBits(bits []int) []AlignedFrame {
50: 	frames := make([]AlignedFrame, 0)
51: 
52: 	f.bitBuffer = append(f.bitBuffer, bits...)
53: 
54: 	for {
55: 		idx, forwardFound := f.FindSync(f.bitBuffer)
56: 		reverseIdx, reverseFound := f.FindReverseSync(f.bitBuffer)
57: 
58: 		if !forwardFound && !reverseFound {
59: 			break
60: 		}
61: 
62: 		if forwardFound && (!reverseFound || idx <= reverseIdx) {
63: 			// Forward frame
64: 			frameStart := idx - 64
65: 
66: 			if frameStart < 0 {
67: 				f.bitBuffer = f.bitBuffer[idx+16:]
68: 				continue
69: 			}
70: 
71: 			frameBits := make([]int, FrameBits)
72: 			copy(frameBits, f.bitBuffer[frameStart:frameStart+FrameBits])
73: 			frames = append(frames, AlignedFrame{Bits: frameBits, Reverse: false})
74: 
75: 			f.aligned = true
76: 			f.frameStart = frameStart
77: 			f.bitBuffer = f.bitBuffer[idx+16:]
78: 		} else if reverseFound {
79: 			// Reverse frame
80: 			// The sync word is at reverseIdx, and the 64 bits of payload follow it
81: 			// So the frame goes from reverseIdx to reverseIdx + 80
82: 			if reverseIdx+FrameBits > len(f.bitBuffer) {
83: 				// Not enough bits yet
84: 				break
85: 			}
86: 
87: 			frameBits := make([]int, FrameBits)
88: 			// Copy and reverse
89: 			for i := 0; i < FrameBits; i++ {
90: 				frameBits[i] = f.bitBuffer[reverseIdx+FrameBits-1-i]
91: 			}
92: 			frames = append(frames, AlignedFrame{Bits: frameBits, Reverse: true})
93: 
94: 			f.aligned = true
95: 			f.frameStart = reverseIdx
96: 			f.bitBuffer = f.bitBuffer[reverseIdx+FrameBits:]
97: 		}
98: 	}
99: 
100: 	if len(f.bitBuffer) > f.maxBuffer {
101: 		trimTo := minTailBits
102: 		if trimTo > f.maxBuffer {
103: 			trimTo = f.maxBuffer
104: 		}
105: 		if len(f.bitBuffer) > trimTo {
106: 			f.bitBuffer = f.bitBuffer[len(f.bitBuffer)-trimTo:]
107: 		}
108: 	}
109: 
110: 	return frames
111: }
112: 
113: // FindSync locates the forward sync word within a bit stream.
114: func (f *FrameAligner) FindSync(bits []int) (int, bool) {
115: 	if len(bits) < 16 {
116: 		return -1, false
117: 	}
118: 
119: 	for i := 0; i <= len(bits)-16; i++ {
120: 		if f.isSyncWordAt(bits, i) {
121: 			return i, true
122: 		}
123: 	}
124: 
125: 	return -1, false
126: }
127: 
128: func (f *FrameAligner) isSyncWordAt(bits []int, pos int) bool {
129: 	return matchesSyncWordAt(bits, pos, syncWordFirst8, syncWordLast8)
130: }
131: 
132: func (f *FrameAligner) FindReverseSync(bits []int) (int, bool) {
133: 	if len(bits) < 16 {
134: 		return -1, false
135: 	}
136: 
137: 	for i := 0; i <= len(bits)-16; i++ {
138: 		if f.isReverseSyncWordAt(bits, i) {
139: 			return i, true
140: 		}
141: 	}
142: 
143: 	return -1, false
144: }
145: 
146: func (f *FrameAligner) isReverseSyncWordAt(bits []int, pos int) bool {
147: 	return matchesSyncWordAt(bits, pos, reverseSyncWordFirst, reverseSyncWordLast)
148: }
149: 
150: func matchesSyncWordAt(bits []int, pos int, first8, last8 []int) bool {
151: 	for i := 0; i < 8; i++ {
152: 		if pos+i >= len(bits) || bits[pos+i] != first8[i] {
153: 			return false
154: 		}
155: 	}
156: 
157: 	for i := 0; i < 8; i++ {
158: 		if pos+8+i >= len(bits) || bits[pos+8+i] != last8[i] {
159: 			return false
160: 		}
161: 	}
162: 
163: 	return true
164: }
165: 
166: func (f *FrameAligner) IsAligned() bool {
167: 	return f.aligned
168: }
169: 
170: // GetAlignment returns the start index of the most recently aligned frame.
171: func (f *FrameAligner) GetAlignment() int {
172: 	return f.frameStart
173: }
174: 
175: // Reset clears the aligner state and buffer.
176: func (f *FrameAligner) Reset() {
177: 	f.bitBuffer = f.bitBuffer[:0]
178: 	f.aligned = false
179: 	f.frameStart = -1
180: }
181: 
182: // BufferLength returns the number of buffered bits retained.
183: func (f *FrameAligner) BufferLength() int {
184: 	return len(f.bitBuffer)
185: }

(End of file - total 185 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/aligner/sync.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/aligner/sync.go</path>
<type>file</type>
<content>1: package aligner
2: 
3: // SyncDetector provides confidence-based sync word detection.
4: // Note: Currently defined but not integrated into FrameAligner.
5: // FrameAligner uses direct pattern matching for better performance.
6: // Reserved for future use where confidence metrics are needed.
7: type SyncDetector struct {
8: 	confidence    float64
9: 	matches       int
10: 	consecutive   int
11: 	bestOffset    int
12: 	minConfidence float64
13: }
14: 
15: // NewSyncDetector creates a SyncDetector with default thresholds.
16: func NewSyncDetector() *SyncDetector {
17: 	return &SyncDetector{
18: 		confidence:    0.0,
19: 		matches:       0,
20: 		consecutive:   0,
21: 		bestOffset:    -1,
22: 		minConfidence: 0.8,
23: 	}
24: }
25: 
26: // FindSyncWithConfidence locates the best sync position and returns confidence.
27: func (s *SyncDetector) FindSyncWithConfidence(bits []int) (int, bool, float64) {
28: 	if len(bits) < 80 {
29: 		return -1, false, 0.0
30: 	}
31: 
32: 	s.reset()
33: 
34: 	for offset := 0; offset <= len(bits)-80; offset++ {
35: 		score := s.calculateSyncScore(bits, offset)
36: 
37: 		if score > s.confidence {
38: 			s.confidence = score
39: 			s.bestOffset = offset
40: 
41: 			if score >= s.minConfidence {
42: 				s.consecutive++
43: 			}
44: 		} else {
45: 			s.consecutive = 0
46: 		}
47: 	}
48: 
49: 	if s.bestOffset >= 0 && s.confidence >= s.minConfidence {
50: 		return s.bestOffset, true, s.confidence
51: 	}
52: 
53: 	return -1, false, s.confidence
54: }
55: 
56: func (s *SyncDetector) calculateSyncScore(bits []int, offset int) float64 {
57: 	matches := 0
58: 
59: 	syncPattern := []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1}
60: 
61: 	for i := 0; i < len(syncPattern); i++ {
62: 		if offset+i >= len(bits) {
63: 			break
64: 		}
65: 		if bits[offset+i] == syncPattern[i] {
66: 			matches++
67: 		}
68: 	}
69: 
70: 	return float64(matches) / float64(len(syncPattern))
71: }
72: 
73: func (s *SyncDetector) FindPartialSync(bits []int) []int {
74: 	if len(bits) < 80 {
75: 		return nil
76: 	}
77: 
78: 	bestScore := 0.0
79: 	bestOffset := 0
80: 
81: 	for offset := 0; offset < 80; offset++ {
82: 		score := s.calculateSyncScore(bits, offset)
83: 		if score > bestScore {
84: 			bestScore = score
85: 			bestOffset = offset
86: 		}
87: 	}
88: 
89: 	if bestScore > 0.5 {
90: 		if bestOffset+80 <= len(bits) {
91: 			return bits[bestOffset : bestOffset+80]
92: 		}
93: 	}
94: 
95: 	return nil
96: }
97: 
98: func (s *SyncDetector) reset() {
99: 	s.confidence = 0.0
100: 	s.matches = 0
101: 	s.consecutive = 0
102: 	s.bestOffset = -1
103: }
104: 
105: func (s *SyncDetector) Confidence() float64 {
106: 	return s.confidence
107: }
108: 
109: // IsLocked reports whether the detector has seen consecutive sync matches.
110: func (s *SyncDetector) IsLocked() bool {
111: 	return s.consecutive >= 3
112: }

(End of file - total 112 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/aligner/parity.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/aligner/parity.go</path>
<type>file</type>
<content>1: package aligner
2: 
3: // ParityValidator validates LTC frame parity and sync.
4: type ParityValidator struct {
5: 	checkEnabled bool
6: }
7: 
8: // NewParityValidator constructs a ParityValidator with parity checking enabled.
9: func NewParityValidator() *ParityValidator {
10: 	return &ParityValidator{
11: 		checkEnabled: true,
12: 	}
13: }
14: 
15: // ValidateParity verifies even parity across the frame bits.
16: func (p *ParityValidator) ValidateParity(frame []int) bool {
17: 	if len(frame) != 80 {
18: 		return false
19: 	}
20: 
21: 	zeroCount := 0
22: 	for _, b := range frame {
23: 		if b == 0 {
24: 			zeroCount++
25: 		}
26: 	}
27: 
28: 	return zeroCount%2 == 0
29: }
30: 
31: // CountZeros counts zero bits in the frame.
32: func (p *ParityValidator) CountZeros(frame []int) int {
33: 	count := 0
34: 	for _, b := range frame {
35: 		if b == 0 {
36: 			count++
37: 		}
38: 	}
39: 	return count
40: }
41: 
42: // CountOnes counts one bits in the frame.
43: func (p *ParityValidator) CountOnes(frame []int) int {
44: 	count := 0
45: 	for _, b := range frame {
46: 		if b == 1 {
47: 			count++
48: 		}
49: 	}
50: 	return count
51: }
52: 
53: // ValidateFrameLength verifies the frame length is 80 bits.
54: func (p *ParityValidator) ValidateFrameLength(frame []int) bool {
55: 	return len(frame) == FrameBits
56: }
57: 
58: // HasValidSync verifies the frame contains the forward sync word at the end.
59: func (p *ParityValidator) HasValidSync(frame []int) bool {
60: 	if len(frame) < 16 {
61: 		return false
62: 	}
63: 
64: 	syncStart := 64
65: 	expectedFirst8 := []int{0, 0, 1, 1, 1, 1, 1, 1}
66: 	expectedLast8 := []int{1, 1, 1, 1, 1, 1, 0, 1}
67: 
68: 	for i := 0; i < 8; i++ {
69: 		if frame[syncStart+i] != expectedFirst8[i] {
70: 			return false
71: 		}
72: 	}
73: 
74: 	for i := 0; i < 8; i++ {
75: 		if frame[syncStart+8+i] != expectedLast8[i] {
76: 			return false
77: 		}
78: 	}
79: 
80: 	return true
81: }
82: 
83: // ValidateFrame validates length, sync word, and parity.
84: func (p *ParityValidator) ValidateFrame(frame []int) bool {
85: 	if !p.ValidateFrameLength(frame) {
86: 		return false
87: 	}
88: 
89: 	if !p.HasValidSync(frame) {
90: 		return false
91: 	}
92: 
93: 	return p.ValidateParity(frame)
94: }
95: 
96: // SetCheckEnabled enables or disables parity checking.
97: func (p *ParityValidator) SetCheckEnabled(enabled bool) {
98: 	p.checkEnabled = enabled
99: }
100: 
101: // IsCheckEnabled reports whether parity checking is enabled.
102: func (p *ParityValidator) IsCheckEnabled() bool {
103: 	return p.checkEnabled
104: }

(End of file - total 104 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/aligner/aligner_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/aligner/aligner_test.go</path>
<type>file</type>
<content>1: package aligner
2: 
3: import (
4: 	"testing"
5: )
6: 
7: func TestFrameAligner_NewFrameAligner(t *testing.T) {
8: 	fa := NewFrameAligner()
9: 
10: 	if fa.IsAligned() {
11: 		t.Error("expected IsAligned to be false initially")
12: 	}
13: 	if fa.GetAlignment() != -1 {
14: 		t.Errorf("expected initial alignment -1, got %d", fa.GetAlignment())
15: 	}
16: }
17: 
18: func TestFrameAligner_FindSync(t *testing.T) {
19: 	fa := NewFrameAligner()
20: 
21: 	syncBits := []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1, 0, 0, 0, 0}
22: 
23: 	idx, found := fa.FindSync(syncBits)
24: 
25: 	if !found {
26: 		t.Error("expected to find sync word")
27: 	}
28: 	if idx != 0 {
29: 		t.Errorf("expected sync at position 0, got %d", idx)
30: 	}
31: }
32: 
33: func TestFrameAligner_FindSyncNotFound(t *testing.T) {
34: 	fa := NewFrameAligner()
35: 
36: 	bits := make([]int, 16)
37: 
38: 	idx, found := fa.FindSync(bits)
39: 
40: 	if found {
41: 		t.Error("expected sync word not to be found")
42: 	}
43: 	if idx != -1 {
44: 		t.Errorf("expected -1, got %d", idx)
45: 	}
46: }
47: 
48: func TestFrameAligner_ProcessBits(t *testing.T) {
49: 	fa := NewFrameAligner()
50: 
51: 	// Create a frame with sync word at the end
52: 	frame := make([]int, 80)
53: 
54: 	for i := 0; i < 64; i++ {
55: 		frame[i] = 0
56: 	}
57: 
58: 	// Last 16 bits are the sync word: 0011111111111101
59: 	frame[64] = 0
60: 	frame[65] = 0
61: 	frame[66] = 1
62: 	frame[67] = 1
63: 	frame[68] = 1
64: 	frame[69] = 1
65: 	frame[70] = 1
66: 	frame[71] = 1
67: 	frame[72] = 1
68: 	frame[73] = 1
69: 	frame[74] = 1
70: 	frame[75] = 1
71: 	frame[76] = 1
72: 	frame[77] = 1
73: 	frame[78] = 0
74: 	frame[79] = 1
75: 
76: 	// Test FindSync directly first
77: 	idx, found := fa.FindSync(frame)
78: 	t.Logf("FindSync result: idx=%d, found=%v", idx, found)
79: 
80: 	frames := fa.ProcessBits(frame)
81: 
82: 	t.Logf("Number of frames: %d", len(frames))
83: 	if len(frames) != 1 {
84: 		t.Errorf("expected 1 frame, got %d", len(frames))
85: 	}
86: 	if len(frames) > 0 && len(frames[0].Bits) != 80 {
87: 		t.Errorf("expected frame of 80 bits, got %d", len(frames[0].Bits))
88: 	}
89: }
90: 
91: func TestFrameAligner_Reset(t *testing.T) {
92: 	fa := NewFrameAligner()
93: 
94: 	fa.ProcessBits(make([]int, 80))
95: 	fa.Reset()
96: 
97: 	if fa.BufferLength() != 0 {
98: 		t.Errorf("expected buffer length 0 after reset, got %d", fa.BufferLength())
99: 	}
100: 	if fa.IsAligned() {
101: 		t.Error("expected IsAligned to be false after reset")
102: 	}
103: }
104: 
105: func TestParityValidator_ValidateParity(t *testing.T) {
106: 	pv := NewParityValidator()
107: 
108: 	frame := make([]int, 80)
109: 	for i := range frame {
110: 		frame[i] = 1
111: 	}
112: 
113: 	// All ones = 80 ones = even, should pass
114: 	if !pv.ValidateParity(frame) {
115: 		t.Error("expected even parity (80 ones) to pass")
116: 	}
117: 
118: 	frame[0] = 0
119: 
120: 	// 79 ones = odd, should fail
121: 	if pv.ValidateParity(frame) {
122: 		t.Error("expected odd parity (79 ones) to fail")
123: 	}
124: }
125: 
126: func TestParityValidator_ValidateFrameLength(t *testing.T) {
127: 	pv := NewParityValidator()
128: 
129: 	frame := make([]int, 80)
130: 	if !pv.ValidateFrameLength(frame) {
131: 		t.Error("expected 80-bit frame to pass")
132: 	}
133: 
134: 	shortFrame := make([]int, 40)
135: 	if pv.ValidateFrameLength(shortFrame) {
136: 		t.Error("expected 40-bit frame to fail")
137: 	}
138: }
139: 
140: func TestParityValidator_HasValidSync(t *testing.T) {
141: 	pv := NewParityValidator()
142: 
143: 	frame := make([]int, 80)
144: 	for i := 0; i < 64; i++ {
145: 		frame[i] = 0
146: 	}
147: 	frame[64] = 0
148: 	frame[65] = 0
149: 	frame[66] = 1
150: 	frame[67] = 1
151: 	frame[68] = 1
152: 	frame[69] = 1
153: 	frame[70] = 1
154: 	frame[71] = 1
155: 	frame[72] = 1
156: 	frame[73] = 1
157: 	frame[74] = 1
158: 	frame[75] = 1
159: 	frame[76] = 1
160: 	frame[77] = 1
161: 	frame[78] = 0
162: 	frame[79] = 1
163: 
164: 	if !pv.HasValidSync(frame) {
165: 		t.Error("expected valid sync to pass")
166: 	}
167: 
168: 	invalidFrame := make([]int, 80)
169: 	if pv.HasValidSync(invalidFrame) {
170: 		t.Error("expected invalid sync to fail")
171: 	}
172: }
173: 
174: func TestSyncDetector(t *testing.T) {
175: 	sd := NewSyncDetector()
176: 
177: 	bits := make([]int, 80)
178: 	// First 16 bits are the sync word: 0011111111111101
179: 	bits[0] = 0
180: 	bits[1] = 0
181: 	bits[2] = 1
182: 	bits[3] = 1
183: 	bits[4] = 1
184: 	bits[5] = 1
185: 	bits[6] = 1
186: 	bits[7] = 1
187: 	bits[8] = 1
188: 	bits[9] = 1
189: 	bits[10] = 1
190: 	bits[11] = 1
191: 	bits[12] = 1
192: 	bits[13] = 1
193: 	bits[14] = 0
194: 	bits[15] = 1
195: 
196: 	offset, found, confidence := sd.FindSyncWithConfidence(bits)
197: 
198: 	if !found {
199: 		t.Error("expected sync to be found")
200: 	}
201: 	if offset != 0 {
202: 		t.Errorf("expected offset 0, got %d", offset)
203: 	}
204: 	if confidence < 0.8 {
205: 		t.Errorf("expected confidence > 0.8, got %f", confidence)
206: 	}
207: }
208: 
209: func TestSyncDetector_FindPartialSync(t *testing.T) {
210: 	sd := NewSyncDetector()
211: 
212: 	bits := make([]int, 100)
213: 	for i := 0; i < 100; i++ {
214: 		bits[i] = 0
215: 	}
216: 
217: 	frame := sd.FindPartialSync(bits)
218: 
219: 	if frame != nil && len(frame) != 80 {
220: 		t.Errorf("expected 80-bit frame or nil, got %d", len(frame))
221: 	}
222: }
223: 
224: func TestFrameAligner_LargeBuffer(t *testing.T) {
225: 	fa := NewFrameAligner()
226: 
227: 	// Fill buffer past maxBufferBits
228: 	largeBits := make([]int, 2000)
229: 	fa.ProcessBits(largeBits)
230: 
231: 	if fa.BufferLength() > maxBufferBits {
232: 		t.Errorf("expected buffer to be truncated, got %d which is > %d", fa.BufferLength(), maxBufferBits)
233: 	}
234: 	if fa.BufferLength() != minTailBits {
235: 		t.Errorf("expected buffer length %d, got %d", minTailBits, fa.BufferLength())
236: 	}
237: }

(End of file - total 237 lines)
</content>
```

---

## Assistant (Plan · claude-opus-4-6 · 6.0s)

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/decoder/decoder.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/decoder/decoder.go</path>
<type>file</type>
<content>1: package decoder
2: 
3: import (
4: 	"errors"
5: 	"goltclib/internal/aligner"
6: 	"goltclib/internal/ltc"
7: 	"goltclib/internal/parser"
8: 	"goltclib/internal/signal"
9: 	"goltclib/internal/tracker"
10: 	"sync"
11: )
12: 
13: // ErrNoSync indicates a frame sync could not be found.
14: var ErrNoSync = errors.New("no sync word found")
15: 
16: // DecoderConfig configures the LTC decoder.
17: type DecoderConfig struct {
18: 	SampleRate int
19: 	OnTimecode func(ltc.Timecode)
20: }
21: 
22: // Decoder performs real-time LTC decoding on audio samples.
23: type Decoder struct {
24: 	processMu  sync.Mutex
25: 	stateMu    sync.RWMutex
26: 	sampleRate int
27: 
28: 	sigProcessor *signal.SignalProcessor
29: 	trk          *tracker.TransitionTracker
30: 	align        *aligner.FrameAligner
31: 	frameParser  *parser.FrameParser
32: 
33: 	onTimecode func(ltc.Timecode)
34: 	timecode   ltc.Timecode
35: 
36: 	totalSamples uint64
37: 
38: 	lastDBFS       float64
39: 	lastLevel      string
40: 	lastConfidence float64
41: }
42: 
43: // NewDecoder constructs a Decoder with default settings.
44: func NewDecoder(cfg DecoderConfig) *Decoder {
45: 	fps := ltc.FrameRate30 // Default, will be auto-detected
46: 	return &Decoder{
47: 		sampleRate:   cfg.SampleRate,
48: 		sigProcessor: signal.NewSignalProcessor(cfg.SampleRate),
49: 		trk:          tracker.NewTransitionTracker(cfg.SampleRate, fps),
50: 		align:        aligner.NewFrameAligner(),
51: 		frameParser:  parser.NewFrameParser(),
52: 		onTimecode:   cfg.OnTimecode,
53: 		totalSamples: 0,
54: 	}
55: }
56: 
57: // ProcessSamples processes audio samples and emits decoded timecodes.
58: func (d *Decoder) ProcessSamples(samples []float32) {
59: 	d.processMu.Lock()
60: 	defer d.processMu.Unlock()
61: 
62: 	// Auto-adjust thresholds based on signal amplitude
63: 	d.sigProcessor.AutoAdjustThresholds(samples)
64: 
65: 	// 1. Signal Processing (Samples -> Transitions)
66: 	quality := signal.AnalyzeSignalQuality(samples)
67: 	d.lastDBFS = float64(quality.DBFS)
68: 	d.lastLevel = quality.String()
69: 
70: 	transitions := d.sigProcessor.Process(samples, d.totalSamples)
71: 	d.totalSamples += uint64(len(samples))
72: 
73: 	// 2. Transition Tracking (Transitions -> BitEvents)
74: 	for _, trans := range transitions {
75: 		d.trk.AddTransition(trans)
76: 	}
77: 
78: 	bitEvents := d.trk.GetBitEvents()
79: 
80: 	// Auto-detect frame rate periodically based on bits
81: 	if len(bitEvents) > 0 {
82: 		d.trk.DetectFrameRate(bitEvents)
83: 	}
84: 
85: 	// 3. Manchester Decoding (BitEvents -> bits)
86: 	// (tracker already computes the BitValue using Manchester rules)
87: 	bits := make([]int, len(bitEvents))
88: 	var totalConf float64
89: 	for i, be := range bitEvents {
90: 		bits[i] = be.BitValue
91: 		totalConf += be.Confidence
92: 	}
93: 	if len(bitEvents) > 0 {
94: 		d.lastConfidence = totalConf / float64(len(bitEvents))
95: 	}
96: 
97: 	// 4. Frame Alignment (bits -> 80-bit frames)
98: 	frames := d.align.ProcessBits(bits)
99: 
100: 	// 5. Frame Parsing (80-bit frames -> Timecode)
101: 	for _, frame := range frames {
102: 		tc := d.frameParser.Parse(frame.Bits)
103: 		if tc.Valid {
104: 			tc.Reverse = frame.Reverse
105: 			tc.DBFS = d.lastDBFS
106: 			tc.SignalLevel = d.lastLevel
107: 			tc.BitConfidence = d.lastConfidence
108: 
109: 			d.trk.SetFrameRate(tc.FrameRate)
110: 
111: 			d.stateMu.Lock()
112: 			d.timecode = tc
113: 			d.stateMu.Unlock()
114: 			if d.onTimecode != nil {
115: 				d.onTimecode(tc)
116: 			}
117: 		}
118: 	}
119: }
120: 
121: // GetTimecode returns the last decoded timecode.
122: func (d *Decoder) GetTimecode() ltc.Timecode {
123: 	d.stateMu.RLock()
124: 	defer d.stateMu.RUnlock()
125: 	return d.timecode
126: }

(End of file - total 126 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/decoder/confidence.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/decoder/confidence.go</path>
<type>file</type>
<content>1: package decoder
2: 
3: // ConfidenceMetrics aggregates decoding confidence measurements.
4: type ConfidenceMetrics struct {
5: 	TimingScore     float64
6: 	SyncWordScore   float64
7: 	TransitionScore float64
8: 	OverallScore    float64
9: 	IsValid         bool
10: }
11: 
12: const (
13: 	// MinConfidenceThreshold is the minimum acceptable confidence.
14: 	MinConfidenceThreshold float64 = 0.5
15: 	// GoodConfidenceThreshold is the threshold for good confidence.
16: 	GoodConfidenceThreshold float64 = 0.8
17: )
18: 
19: // CalculateConfidence computes confidence metrics for a decoded bitstream.
20: func CalculateConfidence(bits []int, sampleRate int, frameRate float64) ConfidenceMetrics {
21: 	metrics := ConfidenceMetrics{
22: 		IsValid: len(bits) >= 80,
23: 	}
24: 
25: 	if !metrics.IsValid {
26: 		return metrics
27: 	}
28: 
29: 	metrics.TimingScore = calculateTimingScore(bits, sampleRate, frameRate)
30: 	metrics.SyncWordScore = calculateSyncWordScore(bits)
31: 	metrics.TransitionScore = calculateTransitionScore(bits)
32: 
33: 	metrics.OverallScore = (metrics.TimingScore*0.4 + metrics.SyncWordScore*0.4 + metrics.TransitionScore*0.2)
34: 
35: 	return metrics
36: }
37: 
38: func calculateTimingScore(bits []int, sampleRate int, frameRate float64) float64 {
39: 	transitions := countTransitions(bits)
40: 	expectedTransitions := 80
41: 
42: 	if expectedTransitions == 0 {
43: 		return 0
44: 	}
45: 
46: 	ratio := float64(transitions) / float64(expectedTransitions)
47: 
48: 	if ratio > 1.0 {
49: 		ratio = 1.0 / ratio
50: 	}
51: 
52: 	return ratio
53: }
54: 
55: func countTransitions(bits []int) int {
56: 	count := 0
57: 	for i := 1; i < len(bits); i++ {
58: 		if bits[i] != bits[i-1] {
59: 			count++
60: 		}
61: 	}
62: 	return count
63: }
64: 
65: func calculateSyncWordScore(bits []int) float64 {
66: 	if len(bits) < 16 {
67: 		return 0
68: 	}
69: 
70: 	// LTC sync word: 0011111111111101 (16 bits, 0x3FFD)
71: 	syncPattern := []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1}
72: 
73: 	matches := 0
74: 	for i := 0; i < len(syncPattern); i++ {
75: 		if bits[i] == syncPattern[i] {
76: 			matches++
77: 		}
78: 	}
79: 
80: 	return float64(matches) / float64(len(syncPattern))
81: }
82: 
83: func calculateTransitionScore(bits []int) float64 {
84: 	if len(bits) < 80 {
85: 		return 0
86: 	}
87: 
88: 	var validBits int
89: 	for i := 0; i < 80; i++ {
90: 		if bits[i] == 0 || bits[i] == 1 {
91: 			validBits++
92: 		}
93: 	}
94: 
95: 	return float64(validBits) / 80.0
96: }
97: 
98: // IsGood reports whether the confidence meets the good threshold.
99: func (m ConfidenceMetrics) IsGood() bool {
100: 	return m.OverallScore >= GoodConfidenceThreshold
101: }
102: 
103: // IsUsable reports whether the confidence meets the minimum threshold.
104: func (m ConfidenceMetrics) IsUsable() bool {
105: 	return m.OverallScore >= MinConfidenceThreshold
106: }

(End of file - total 106 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/decoder/decoder_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/decoder/decoder_test.go</path>
<type>file</type>
<content>1: package decoder
2: 
3: import (
4: 	"goltclib/internal/ltc"
5: 	"testing"
6: )
7: 
8: func TestDecoderInitialState(t *testing.T) {
9: 	d := NewDecoder(DecoderConfig{
10: 		SampleRate: 48000,
11: 	})
12: 
13: 	tc := d.GetTimecode()
14: 	if tc.Valid {
15: 		t.Error("Expected initial timecode to be invalid")
16: 	}
17: 
18: 	if tc.Hours != 0 || tc.Minutes != 0 || tc.Seconds != 0 || tc.Frames != 0 {
19: 		t.Error("Expected initial timecode to be zero")
20: 	}
21: }
22: 
23: func TestDecoderProcessSamples(t *testing.T) {
24: 	d := NewDecoder(DecoderConfig{
25: 		SampleRate: 48000,
26: 		OnTimecode: func(tc ltc.Timecode) {
27: 			_ = tc
28: 		},
29: 	})
30: 
31: 	samples := make([]float32, 1000)
32: 	for i := range samples {
33: 		samples[i] = float32(i % 2)
34: 	}
35: 
36: 	d.ProcessSamples(samples)
37: }

(End of file - total 37 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/decoder/integration_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/decoder/integration_test.go</path>
<type>file</type>
<content>1: package decoder
2: 
3: import (
4: 	"goltclib/internal/ltc"
5: 	"goltclib/internal/parser"
6: 	"testing"
7: )
8: 
9: // GenerateLTCFrameBits creates an 80-bit frame from a given timecode
10: func GenerateLTCFrameBits(tc ltc.Timecode) []int {
11: 	frame := make([]int, 80)
12: 
13: 	// Frames
14: 	copy(frame[0:4], parser.EncodeBCD(tc.Frames)[0:4])
15: 	copy(frame[8:10], parser.EncodeBCD(tc.Frames)[4:6])
16: 
17: 	if tc.DropFrame {
18: 		frame[10] = 1
19: 	}
20: 	if tc.ColorFrame {
21: 		frame[11] = 1
22: 	}
23: 
24: 	// Seconds
25: 	copy(frame[16:20], parser.EncodeBCD(tc.Seconds)[0:4])
26: 	copy(frame[24:27], parser.EncodeBCD(tc.Seconds)[4:7])
27: 
28: 	// Minutes
29: 	copy(frame[32:36], parser.EncodeBCD(tc.Minutes)[0:4])
30: 	copy(frame[40:43], parser.EncodeBCD(tc.Minutes)[4:7])
31: 
32: 	// Hours
33: 	copy(frame[48:52], parser.EncodeBCD(tc.Hours)[0:4])
34: 	copy(frame[56:58], parser.EncodeBCD(tc.Hours)[4:6])
35: 
36: 	// User bits
37: 	userBitsEncoded := parser.EncodeUserBits(tc.UserBits)
38: 	copy(frame[4:8], userBitsEncoded[0:4])
39: 	copy(frame[12:16], userBitsEncoded[4:8])
40: 	copy(frame[20:24], userBitsEncoded[8:12])
41: 	copy(frame[28:32], userBitsEncoded[12:16])
42: 	copy(frame[36:40], userBitsEncoded[16:20])
43: 	copy(frame[44:48], userBitsEncoded[20:24])
44: 	copy(frame[52:56], userBitsEncoded[24:28])
45: 	copy(frame[60:64], userBitsEncoded[28:32])
46: 
47: 	// Sync word: 0011 1111 1111 1101 -> 16 bits
48: 	syncBits := []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1}
49: 	copy(frame[64:80], syncBits)
50: 
51: 	return frame
52: }
53: 
54: func GenerateLTCAudio(bits []int, sampleRate int, frameRate float64) []float32 {
55: 	samplesPerBit := float64(sampleRate) / (80.0 * frameRate)
56: 
57: 	samples := make([]float32, 0)
58: 	currentLevel := float32(0.8) // start high
59: 
60: 	var currentSample float64
61: 
62: 	for _, b := range bits {
63: 		// Transition at the start of bit
64: 		currentLevel = -currentLevel
65: 
66: 		bitSamples := int(currentSample+samplesPerBit) - int(currentSample)
67: 
68: 		if b == 0 {
69: 			for i := 0; i < bitSamples; i++ {
70: 				samples = append(samples, currentLevel)
71: 			}
72: 		} else { // b == 1
73: 			halfSamples := bitSamples / 2
74: 			for i := 0; i < halfSamples; i++ {
75: 				samples = append(samples, currentLevel)
76: 			}
77: 
78: 			// Transition in the middle
79: 			currentLevel = -currentLevel
80: 
81: 			for i := halfSamples; i < bitSamples; i++ {
82: 				samples = append(samples, currentLevel)
83: 			}
84: 		}
85: 
86: 		currentSample += samplesPerBit
87: 	}
88: 
89: 	// add a final few samples so the last transition is caught
90: 	for i := 0; i < 10; i++ {
91: 		samples = append(samples, currentLevel)
92: 	}
93: 
94: 	return samples
95: }
96: 
97: func TestIntegration_DecodeStandardFrameRates(t *testing.T) {
98: 	sampleRate := 48000
99: 
100: 	rates := []float64{ltc.FrameRate24, ltc.FrameRate25, ltc.FrameRate2997, ltc.FrameRate30}
101: 
102: 	for _, rate := range rates {
103: 		t.Run(string(rune(rate)), func(t *testing.T) {
104: 			expectedTC := ltc.Timecode{
105: 				Hours:     10,
106: 				Minutes:   30,
107: 				Seconds:   45,
108: 				Frames:    12,
109: 				FrameRate: rate,
110: 				DropFrame: rate == ltc.FrameRate2997,
111: 				UserBits:  [8]byte{0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8},
112: 			}
113: 
114: 			bits := GenerateLTCFrameBits(expectedTC)
115: 
116: 			// Duplicate frame multiple times to allow clock sync
117: 			allBits := make([]int, 0)
118: 			for i := 0; i < 5; i++ {
119: 				allBits = append(allBits, bits...)
120: 			}
121: 
122: 			audio := GenerateLTCAudio(allBits, sampleRate, rate)
123: 
124: 			var decodedTC ltc.Timecode
125: 			decoded := false
126: 
127: 			d := NewDecoder(DecoderConfig{
128: 				SampleRate: sampleRate,
129: 				OnTimecode: func(tc ltc.Timecode) {
130: 					decodedTC = tc
131: 					decoded = true
132: 				},
133: 			})
134: 
135: 			// Process in chunks to simulate real-time
136: 			chunkSize := 1024
137: 			for i := 0; i < len(audio); i += chunkSize {
138: 				end := i + chunkSize
139: 				if end > len(audio) {
140: 					end = len(audio)
141: 				}
142: 				d.ProcessSamples(audio[i:end])
143: 			}
144: 
145: 			if !decoded {
146: 				t.Logf("Total bits extracted: %d", d.align.BufferLength())
147: 				t.Fatalf("Failed to decode timecode at %.2f fps", rate)
148: 			}
149: 
150: 			if decodedTC.Hours != expectedTC.Hours ||
151: 				decodedTC.Minutes != expectedTC.Minutes ||
152: 				decodedTC.Seconds != expectedTC.Seconds ||
153: 				decodedTC.Frames != expectedTC.Frames {
154: 				t.Errorf("Expected TC %02d:%02d:%02d:%02d, got %02d:%02d:%02d:%02d",
155: 					expectedTC.Hours, expectedTC.Minutes, expectedTC.Seconds, expectedTC.Frames,
156: 					decodedTC.Hours, decodedTC.Minutes, decodedTC.Seconds, decodedTC.Frames)
157: 			}
158: 
159: 			if decodedTC.DropFrame != expectedTC.DropFrame {
160: 				t.Errorf("Expected DropFrame=%v, got %v", expectedTC.DropFrame, decodedTC.DropFrame)
161: 			}
162: 
163: 			for i := 0; i < 8; i++ {
164: 				if decodedTC.UserBits[i] != expectedTC.UserBits[i] {
165: 					t.Errorf("UserBit[%d] mismatch. Expected %x, got %x", i, expectedTC.UserBits[i], decodedTC.UserBits[i])
166: 				}
167: 			}
168: 		})
169: 	}
170: }

(End of file - total 170 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/decoder/decoder_bench_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/decoder/decoder_bench_test.go</path>
<type>file</type>
<content>1: package decoder
2: 
3: import (
4: 	"fmt"
5: 	"goltclib/internal/ltc"
6: 	"testing"
7: )
8: 
9: func BenchmarkDecoder_ProcessSamples(b *testing.B) {
10: 	sampleRate := 48000
11: 	rate := ltc.FrameRate30
12: 
13: 	expectedTC := ltc.Timecode{
14: 		Hours:     10,
15: 		Minutes:   30,
16: 		Seconds:   45,
17: 		Frames:    12,
18: 		FrameRate: rate,
19: 		DropFrame: false,
20: 	}
21: 
22: 	bits := GenerateLTCFrameBits(expectedTC)
23: 
24: 	// Duplicate to create a 1-second buffer
25: 	allBits := make([]int, 0)
26: 	for i := 0; i < int(rate); i++ {
27: 		allBits = append(allBits, bits...)
28: 	}
29: 
30: 	audio := GenerateLTCAudio(allBits, sampleRate, rate)
31: 
32: 	d := NewDecoder(DecoderConfig{
33: 		SampleRate: sampleRate,
34: 		OnTimecode: func(tc ltc.Timecode) {},
35: 	})
36: 
37: 	b.ResetTimer()
38: 	b.ReportAllocs()
39: 
40: 	for i := 0; i < b.N; i++ {
41: 		d.ProcessSamples(audio)
42: 	}
43: }
44: 
45: func BenchmarkDecoder_ChunkSizes(b *testing.B) {
46: 	sampleRate := 48000
47: 	rate := ltc.FrameRate30
48: 
49: 	expectedTC := ltc.Timecode{
50: 		Hours:     10,
51: 		Minutes:   30,
52: 		Seconds:   45,
53: 		Frames:    12,
54: 		FrameRate: rate,
55: 	}
56: 
57: 	bits := GenerateLTCFrameBits(expectedTC)
58: 	allBits := make([]int, 0)
59: 	for i := 0; i < int(rate); i++ {
60: 		allBits = append(allBits, bits...)
61: 	}
62: 
63: 	audio := GenerateLTCAudio(allBits, sampleRate, rate)
64: 
65: 	chunkSizes := []int{256, 512, 1024, 2048, 4096}
66: 
67: 	for _, chunkSize := range chunkSizes {
68: 		b.Run(fmt.Sprintf("ChunkSize_%d", chunkSize), func(b *testing.B) {
69: 			d := NewDecoder(DecoderConfig{
70: 				SampleRate: sampleRate,
71: 				OnTimecode: func(tc ltc.Timecode) {},
72: 			})
73: 			b.ResetTimer()
74: 			b.ReportAllocs()
75: 
76: 			for i := 0; i < b.N; i++ {
77: 				for j := 0; j < len(audio); j += chunkSize {
78: 					end := j + chunkSize
79: 					if end > len(audio) {
80: 						end = len(audio)
81: 					}
82: 					d.ProcessSamples(audio[j:end])
83: 				}
84: 			}
85: 		})
86: 	}
87: }

(End of file - total 87 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/decoder/decoder_concurrent_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/decoder/decoder_concurrent_test.go</path>
<type>file</type>
<content>1: package decoder
2: 
3: import (
4: 	"sync"
5: 	"testing"
6: 	"time"
7: )
8: 
9: func TestDecoderConcurrentAccess(t *testing.T) {
10: 	d := NewDecoder(DecoderConfig{
11: 		SampleRate: 48000,
12: 	})
13: 
14: 	var wg sync.WaitGroup
15: 
16: 	// Simulate audio thread writing samples
17: 	wg.Add(1)
18: 	go func() {
19: 		defer wg.Done()
20: 		samples := make([]float32, 1024)
21: 		for i := 0; i < 1000; i++ {
22: 			d.ProcessSamples(samples)
23: 			time.Sleep(1 * time.Millisecond)
24: 		}
25: 	}()
26: 
27: 	// Simulate UI thread reading timecode
28: 	wg.Add(1)
29: 	go func() {
30: 		defer wg.Done()
31: 		for i := 0; i < 5000; i++ {
32: 			_ = d.GetTimecode()
33: 			time.Sleep(200 * time.Microsecond)
34: 		}
35: 	}()
36: 
37: 	wg.Wait()
38: }

(End of file - total 38 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/parser/parser.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/parser/parser.go</path>
<type>file</type>
<content>1: package parser
2: 
3: import "goltclib/internal/ltc"
4: 
5: // FrameParser parses LTC frames into timecode values.
6: type FrameParser struct {
7: 	standard          TVStandard
8: 	maxFramesObserved int
9: 	frameCount        int
10: }
11: 
12: // TVStandard identifies broadcast standards affecting flag locations.
13: type TVStandard int
14: 
15: const (
16: 	// TV525_60 represents 525/60 (NTSC).
17: 	TV525_60 TVStandard = iota
18: 	// TV625_50 represents 625/50 (PAL).
19: 	TV625_50
20: 	// TV1125_60 represents 1125/60 (HD).
21: 	TV1125_60
22: 	// TVFILM_24 represents 24 fps film.
23: 	TVFILM_24
24: )
25: 
26: // NewFrameParser constructs a FrameParser with default settings.
27: func NewFrameParser() *FrameParser {
28: 	return &FrameParser{
29: 		standard:          TV525_60,
30: 		maxFramesObserved: -1,
31: 		frameCount:        0,
32: 	}
33: }
34: 
35: // Parse converts an 80-bit frame into a Timecode.
36: func (p *FrameParser) Parse(frame []int) ltc.Timecode {
37: 	tc := ltc.Timecode{}
38: 
39: 	if len(frame) < 80 {
40: 		tc.Valid = false
41: 		return tc
42: 	}
43: 
44: 	var fOk, sOk, mOk, hOk bool
45: 	tc.Frames, fOk = DecodeBCD(frame[0:4], frame[8:10])
46: 	tc.DropFrame = frame[10] == 1
47: 	tc.ColorFrame = frame[11] == 1
48: 	tc.Seconds, sOk = DecodeBCD(frame[16:20], frame[24:27])
49: 	tc.Minutes, mOk = DecodeBCD(frame[32:36], frame[40:43])
50: 	tc.Hours, hOk = DecodeBCD(frame[48:52], frame[56:58])
51: 
52: 	if !fOk || !sOk || !mOk || !hOk {
53: 		tc.Valid = false
54: 		return tc
55: 	}
56: 
57: 	tc.UserBits = extractUserBits(frame)
58: 
59: 	// Update frame statistics for rate detection
60: 	p.frameCount++
61: 	if tc.Frames > p.maxFramesObserved {
62: 		p.maxFramesObserved = tc.Frames
63: 	}
64: 
65: 	// Frame rate detection
66: 	if tc.DropFrame {
67: 		// Drop frame flag indicates 29.97 fps (NTSC)
68: 		tc.FrameRate = ltc.FrameRate2997
69: 	} else if p.maxFramesObserved >= 25 {
70: 		// If we've seen frames 25 or higher, it must be 30 fps
71: 		tc.FrameRate = ltc.FrameRate30
72: 	} else if p.maxFramesObserved == 24 && p.frameCount >= 25 {
73: 		// If max frame is 24 and we've processed enough frames, it's likely 25fps
74: 		// 24fps would only show frames 0-23, so frame 24 appearing means 25fps
75: 		tc.FrameRate = ltc.FrameRate25
76: 	} else if tc.Frames < 24 {
77: 		// Frames 0-23 could be 24, 25, or 30 fps - default to 24 for now
78: 		tc.FrameRate = ltc.FrameRate24
79: 	} else {
80: 		// Frame 24 observed but not enough history - conservative default
81: 		tc.FrameRate = ltc.FrameRate25
82: 	}
83: 
84: 	if !IsValidTimecode(tc) {
85: 		tc.Valid = false
86: 		return tc
87: 	}
88: 
89: 	tc.Valid = true
90: 
91: 	return tc
92: }
93: 
94: // SetStandard sets the parser TV standard.
95: func (p *FrameParser) SetStandard(standard TVStandard) {
96: 	p.standard = standard
97: }
98: 
99: // GetStandard returns the current TV standard.
100: func (p *FrameParser) GetStandard() TVStandard {
101: 	return p.standard
102: }
103: 
104: // Reset clears frame rate detection history.
105: func (p *FrameParser) Reset() {
106: 	p.maxFramesObserved = -1
107: 	p.frameCount = 0
108: }
109: 
110: // Validate checks whether a frame parses into a valid timecode.
111: func (p *FrameParser) Validate(frame []int) error {
112: 	if len(frame) < 80 {
113: 		return ErrInvalidFrameLength
114: 	}
115: 
116: 	tc := p.Parse(frame)
117: 
118: 	if tc.Frames > 29 {
119: 		return ErrInvalidFrame
120: 	}
121: 	if tc.Seconds > 59 {
122: 		return ErrInvalidSeconds
123: 	}
124: 	if tc.Minutes > 59 {
125: 		return ErrInvalidMinutes
126: 	}
127: 	if tc.Hours > 23 {
128: 		return ErrInvalidHours
129: 	}
130: 	if !ValidateDropFrame(tc) {
131: 		return ErrInvalidDropFrame
132: 	}
133: 
134: 	return nil
135: }
136: 
137: var (
138: 	// ErrInvalidFrameLength indicates an invalid frame length.
139: 	ErrInvalidFrameLength = &ParseError{"invalid frame length"}
140: 	// ErrInvalidFrame indicates an invalid frame number.
141: 	ErrInvalidFrame = &ParseError{"invalid frame number"}
142: 	// ErrInvalidSeconds indicates an invalid seconds value.
143: 	ErrInvalidSeconds = &ParseError{"invalid seconds"}
144: 	// ErrInvalidMinutes indicates an invalid minutes value.
145: 	ErrInvalidMinutes = &ParseError{"invalid minutes"}
146: 	// ErrInvalidHours indicates an invalid hours value.
147: 	ErrInvalidHours = &ParseError{"invalid hours"}
148: 	// ErrInvalidDropFrame indicates an invalid drop-frame timecode.
149: 	ErrInvalidDropFrame = &ParseError{"invalid drop frame"}
150: )
151: 
152: // ParseError describes a timecode parse failure.
153: type ParseError struct {
154: 	message string
155: }
156: 
157: // Error returns the parse error message.
158: func (e *ParseError) Error() string {
159: 	return e.message
160: }

(End of file - total 160 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/parser/bcd.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/parser/bcd.go</path>
<type>file</type>
<content>1: package parser
2: 
3: // DecodeBCD decodes BCD from separate units and tens bit slices.
4: // Returns the decoded value and a boolean indicating if the BCD was valid.
5: func DecodeBCD(units []int, tens []int) (int, bool) {
6: 	if len(units) < 4 {
7: 		return 0, false
8: 	}
9: 
10: 	u := units[0]*1 + units[1]*2 + units[2]*4 + units[3]*8
11: 
12: 	t := 0
13: 	for i := 0; i < len(tens); i++ {
14: 		t += tens[i] * (1 << i)
15: 	}
16: 
17: 	// Validate BCD bounds
18: 	if u > 9 {
19: 		return t*10 + u, false
20: 	}
21: 
22: 	return t*10 + u, true
23: }
24: 
25: // EncodeBCD encodes a value into BCD bit fields.
26: func EncodeBCD(value int) []int {
27: 	if value < 0 || value > 99 {
28: 		return []int{0, 0, 0, 0, 0, 0, 0, 0}
29: 	}
30: 
31: 	units := value % 10
32: 	tens := value / 10
33: 
34: 	bits := make([]int, 8)
35: 	bits[0] = units & 1
36: 	bits[1] = (units >> 1) & 1
37: 	bits[2] = (units >> 2) & 1
38: 	bits[3] = (units >> 3) & 1
39: 	bits[4] = tens & 1
40: 	bits[5] = (tens >> 1) & 1
41: 	bits[6] = (tens >> 2) & 1
42: 	bits[7] = (tens >> 3) & 1
43: 
44: 	return bits
45: }
46: 
47: // ValidateBCD validates BCD bits using DecodeBCD.
48: func ValidateBCD(bits []int) bool {
49: 	if len(bits) < 8 {
50: 		return false
51: 	}
52: 	_, valid := DecodeBCD(bits[0:4], bits[4:8])
53: 	return valid
54: }

(End of file - total 54 lines)
</content>
```

---

## Assistant (Plan · claude-opus-4-6 · 5.8s)

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/parser/flags.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/parser/flags.go</path>
<type>file</type>
<content>1: package parser
2: 
3: import "goltclib/internal/ltc"
4: 
5: // BGFFlags contains the three Binary Group Flag bits.
6: type BGFFlags struct {
7: 	BGF0 int
8: 	BGF1 int
9: 	BGF2 int
10: }
11: 
12: func (p *FrameParser) parseBGFFlags(frame []int) BGFFlags {
13: 	if p.standard == TV625_50 {
14: 		return BGFFlags{
15: 			BGF0: frame[43],
16: 			BGF1: frame[58],
17: 			BGF2: frame[43],
18: 		}
19: 	}
20: 	return BGFFlags{
21: 		BGF0: frame[27],
22: 		BGF1: frame[58],
23: 		BGF2: frame[59],
24: 	}
25: }
26: 
27: // IsDropFrame reports whether the frame drop-frame flag is set.
28: func (p *FrameParser) IsDropFrame(frame []int) bool {
29: 	if len(frame) < 80 {
30: 		return false
31: 	}
32: 	return frame[10] == 1
33: }
34: 
35: // IsColorFrame reports whether the frame color-frame flag is set.
36: func (p *FrameParser) IsColorFrame(frame []int) bool {
37: 	if len(frame) < 80 {
38: 		return false
39: 	}
40: 	return frame[11] == 1
41: }
42: 
43: // IsDropFrameCompatible reports whether the timecode can use drop-frame.
44: func IsDropFrameCompatible(tc ltc.Timecode) bool {
45: 	if tc.FrameRate != ltc.FrameRate30 && tc.FrameRate != ltc.FrameRate2997 {
46: 		return false
47: 	}
48: 	if tc.Frames > 29 {
49: 		return false
50: 	}
51: 	return true
52: }
53: 
54: // ValidateDropFrame validates drop-frame numbering rules.
55: func ValidateDropFrame(tc ltc.Timecode) bool {
56: 	if !tc.DropFrame {
57: 		return true
58: 	}
59: 
60: 	// In NTSC drop-frame (29.97 fps), frames 0 and 1 are skipped
61: 	// at the start of every minute EXCEPT when the minute is divisible by 10
62: 	if tc.Frames == 0 || tc.Frames == 1 {
63: 		if tc.Seconds == 0 && tc.Minutes%10 != 0 {
64: 			return false
65: 		}
66: 	}
67: 
68: 	return true
69: }
70: 
71: // IsValidTimecode validates timecode bounds and drop-frame rules.
72: func IsValidTimecode(tc ltc.Timecode) bool {
73: 	if tc.Hours < 0 || tc.Hours > 23 {
74: 		return false
75: 	}
76: 	if tc.Minutes < 0 || tc.Minutes > 59 {
77: 		return false
78: 	}
79: 	if tc.Seconds < 0 || tc.Seconds > 59 {
80: 		return false
81: 	}
82: 	if tc.Frames < 0 || tc.Frames > 29 {
83: 		return false
84: 	}
85: 	if !ValidateDropFrame(tc) {
86: 		return false
87: 	}
88: 	return true
89: }

(End of file - total 89 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/parser/userbits.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/parser/userbits.go</path>
<type>file</type>
<content>1: package parser
2: 
3: func extractUserBits(frame []int) [8]byte {
4: 	var userBits [8]byte
5: 
6: 	userBitFields := []struct{ start, end int }{
7: 		{4, 8},
8: 		{12, 16},
9: 		{20, 24},
10: 		{28, 32},
11: 		{36, 40},
12: 		{44, 48},
13: 		{52, 56},
14: 		{60, 64},
15: 	}
16: 
17: 	for i, field := range userBitFields {
18: 		if field.end <= len(frame) {
19: 			bits := frame[field.start:field.end]
20: 			val := bits[0]*1 + bits[1]*2 + bits[2]*4 + bits[3]*8
21: 			userBits[i] = byte(val)
22: 		}
23: 	}
24: 
25: 	return userBits
26: }
27: 
28: // EncodeUserBits converts 8 bytes into 32 user-bit values.
29: func EncodeUserBits(bits [8]byte) []int {
30: 	result := make([]int, 0, 32)
31: 
32: 	for _, b := range bits {
33: 		result = append(result, int(b&1), int((b>>1)&1), int((b>>2)&1), int((b>>3)&1))
34: 	}
35: 
36: 	return result
37: }

(End of file - total 37 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/parser/parser_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/parser/parser_test.go</path>
<type>file</type>
<content>1: package parser
2: 
3: import (
4: 	"goltclib/internal/ltc"
5: 	"testing"
6: )
7: 
8: func TestDecodeBCD(t *testing.T) {
9: 	tests := []struct {
10: 		bits []int
11: 		want int
12: 	}{
13: 		{[]int{0, 0, 0, 0, 0, 0, 0, 0}, 0},
14: 		{[]int{1, 0, 0, 0, 0, 0, 0, 0}, 1},
15: 		{[]int{0, 1, 0, 0, 0, 0, 0, 0}, 2},
16: 		{[]int{1, 1, 0, 0, 0, 0, 0, 0}, 3},
17: 		{[]int{0, 0, 1, 0, 0, 0, 0, 0}, 4},
18: 		{[]int{0, 0, 0, 0, 1, 0, 0, 0}, 10},
19: 		{[]int{0, 0, 0, 0, 0, 1, 0, 0}, 20},
20: 		{[]int{0, 0, 0, 0, 0, 0, 1, 0}, 40},
21: 		{[]int{0, 0, 0, 0, 0, 0, 0, 1}, 80},
22: 		{[]int{1, 0, 0, 1, 1, 0, 0, 1}, 99},
23: 	}
24: 
25: 	for _, tt := range tests {
26: 		got, ok := DecodeBCD(tt.bits[0:4], tt.bits[4:8])
27: 		if !ok {
28: 			t.Fatalf("DecodeBCD(%v) returned invalid BCD", tt.bits)
29: 		}
30: 		if got != tt.want {
31: 			t.Errorf("DecodeBCD(%v) = %d, want %d", tt.bits, got, tt.want)
32: 		}
33: 	}
34: }
35: 
36: func TestEncodeBCD(t *testing.T) {
37: 	tests := []int{0, 1, 10, 25, 59, 99}
38: 
39: 	for _, v := range tests {
40: 		bits := EncodeBCD(v)
41: 		got, ok := DecodeBCD(bits[0:4], bits[4:8])
42: 		if !ok {
43: 			t.Fatalf("DecodeBCD(%v) returned invalid BCD", bits)
44: 		}
45: 		if got != v {
46: 			t.Errorf("EncodeBCD(%d) = %v, decode gives %d", v, bits, got)
47: 		}
48: 	}
49: }
50: 
51: func TestFrameParser_Parse(t *testing.T) {
52: 	p := NewFrameParser()
53: 
54: 	frame := make([]int, 80)
55: 
56: 	frame[0] = 1
57: 	frame[1] = 0
58: 	frame[2] = 0
59: 	frame[3] = 0
60: 	frame[4] = 0
61: 	frame[5] = 0
62: 	frame[6] = 0
63: 	frame[7] = 0
64: 
65: 	frame[8] = 0
66: 	frame[9] = 0
67: 	frame[10] = 0
68: 	frame[11] = 0
69: 
70: 	frame[16] = 1
71: 	frame[17] = 0
72: 	frame[18] = 0
73: 	frame[19] = 0
74: 	frame[20] = 0
75: 	frame[21] = 0
76: 	frame[22] = 0
77: 	frame[23] = 0
78: 
79: 	frame[32] = 1
80: 	frame[33] = 0
81: 	frame[34] = 0
82: 	frame[35] = 0
83: 	frame[36] = 0
84: 	frame[37] = 0
85: 	frame[38] = 0
86: 	frame[39] = 0
87: 
88: 	frame[48] = 1
89: 	frame[49] = 0
90: 	frame[50] = 0
91: 	frame[51] = 0
92: 	frame[52] = 0
93: 	frame[53] = 0
94: 	frame[54] = 0
95: 	frame[55] = 0
96: 
97: 	tc := p.Parse(frame)
98: 
99: 	if tc.Frames != 1 {
100: 		t.Errorf("expected Frames=1, got %d", tc.Frames)
101: 	}
102: 	if tc.Seconds != 1 {
103: 		t.Errorf("expected Seconds=1, got %d", tc.Seconds)
104: 	}
105: 	if tc.Minutes != 1 {
106: 		t.Errorf("expected Minutes=1, got %d", tc.Minutes)
107: 	}
108: 	if tc.Hours != 1 {
109: 		t.Errorf("expected Hours=1, got %d", tc.Hours)
110: 	}
111: 	if !tc.Valid {
112: 		t.Error("expected Valid=true")
113: 	}
114: }
115: 
116: func TestFrameParser_SetStandard(t *testing.T) {
117: 	p := NewFrameParser()
118: 
119: 	p.SetStandard(TV625_50)
120: 	if p.GetStandard() != TV625_50 {
121: 		t.Errorf("expected TV625_50")
122: 	}
123: 
124: 	p.SetStandard(TVFILM_24)
125: 	if p.GetStandard() != TVFILM_24 {
126: 		t.Errorf("expected TVFILM_24")
127: 	}
128: }
129: 
130: func TestTimecode_IsValid(t *testing.T) {
131: 	tc := ltc.Timecode{
132: 		Hours:   12,
133: 		Minutes: 30,
134: 		Seconds: 45,
135: 		Frames:  10,
136: 	}
137: 
138: 	if !IsValidTimecode(tc) {
139: 		t.Error("expected valid timecode")
140: 	}
141: 
142: 	tc.Hours = 24
143: 	if IsValidTimecode(tc) {
144: 		t.Error("expected invalid (hours=24)")
145: 	}
146: }
147: 
148: func TestTimecode_IsDropFrameCompatible(t *testing.T) {
149: 	tc := ltc.Timecode{
150: 		FrameRate: ltc.FrameRate30,
151: 		Frames:    10,
152: 	}
153: 
154: 	if !IsDropFrameCompatible(tc) {
155: 		t.Error("expected drop-frame compatible")
156: 	}
157: 
158: 	tc.FrameRate = ltc.FrameRate25
159: 	if IsDropFrameCompatible(tc) {
160: 		t.Error("expected not drop-frame compatible at 25fps")
161: 	}
162: }
163: 
164: func TestExtractUserBits(t *testing.T) {
165: 	frame := make([]int, 80)
166: 
167: 	frame[4] = 1
168: 	frame[5] = 0
169: 	frame[6] = 0
170: 	frame[7] = 0
171: 	frame[0] = 0
172: 	frame[1] = 0
173: 	frame[2] = 0
174: 	frame[3] = 0
175: 
176: 	frame[12] = 1
177: 	frame[13] = 0
178: 	frame[14] = 0
179: 	frame[15] = 0
180: 	frame[8] = 0
181: 	frame[9] = 0
182: 	frame[10] = 0
183: 	frame[11] = 0
184: 
185: 	userBits := extractUserBits(frame)
186: 
187: 	if userBits[0] != 1 {
188: 		t.Errorf("expected userBits[0]=1, got %d", userBits[0])
189: 	}
190: 	if userBits[1] != 1 {
191: 		t.Errorf("expected userBits[1]=1, got %d", userBits[1])
192: 	}
193: }
194: 
195: func TestFrameParser_Validate(t *testing.T) {
196: 	p := NewFrameParser()
197: 
198: 	shortFrame := make([]int, 40)
199: 	err := p.Validate(shortFrame)
200: 	if err == nil {
201: 		t.Error("expected error for short frame")
202: 	}
203: 
204: 	validFrame := make([]int, 80)
205: 	err = p.Validate(validFrame)
206: 	if err != nil {
207: 		t.Errorf("unexpected error: %v", err)
208: 	}
209: }

(End of file - total 209 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/output/types.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/output/types.go</path>
<type>file</type>
<content>1: package output
2: 
3: import "goltclib/internal/ltc"
4: 
5: // Output writes timecode to a target output.
6: type Output interface {
7: 	Write(tc ltc.Timecode) error
8: 	Close() error
9: }

(End of file - total 9 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/output/terminal.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/output/terminal.go</path>
<type>file</type>
<content>1: package output
2: 
3: import (
4: 	"fmt"
5: 	"goltclib/internal/ltc"
6: 	"time"
7: )
8: 
9: // ANSI escape codes used for terminal output.
10: const (
11: 	ANSIClear     = "\033[2J"
12: 	ANSIHome      = "\033[H"
13: 	ANSIGreen     = "\033[32m"
14: 	ANSIYellow    = "\033[33m"
15: 	ANSIWhite     = "\033[37m"
16: 	ANSIBold      = "\033[1m"
17: 	ANSINormal    = "\033[0m"
18: 	ANSICursorOff = "\033[?25l"
19: 	ANSICursorOn  = "\033[?25h"
20: )
21: 
22: // TerminalOutput renders timecode updates to the terminal.
23: type TerminalOutput struct {
24: 	updateInterval time.Duration
25: 	useANSI        bool
26: 	lastUpdate     time.Time
27: 	frameCount     int
28: 	fps            float64
29: }
30: 
31: // NewTerminalOutput creates a TerminalOutput with ANSI rendering.
32: func NewTerminalOutput() *TerminalOutput {
33: 	return &TerminalOutput{
34: 		useANSI: true,
35: 	}
36: }
37: 
38: // Write renders a timecode update.
39: func (t *TerminalOutput) Write(tc ltc.Timecode) error {
40: 	if t.useANSI {
41: 		t.renderANSI(tc)
42: 	} else {
43: 		t.renderPlain(tc)
44: 	}
45: 	return nil
46: }
47: 
48: func (t *TerminalOutput) renderANSI(tc ltc.Timecode) {
49: 	t.updateFPS()
50: 
51: 	clearScreen()
52: 	moveCursor(1, 1)
53: 
54: 	fmt.Printf("%sSMPTE LTC Decoder%s\n\n", ANSIBold+ANSIGreen, ANSINormal)
55: 
56: 	if tc.Valid {
57: 		fmt.Printf("%s%s%s%s\n\n",
58: 			ANSIBold+ANSIGreen,
59: 			"Timecode:  ",
60: 			tc.String(),
61: 			ANSINormal)
62: 
63: 		fr := fmt.Sprintf("%.2f fps", tc.FrameRate)
64: 		fmt.Printf("Frame Rate: %s\n", fr)
65: 		fmt.Printf("FPS: %.1f\n", t.fps)
66: 
67: 		mode := "Non-Drop"
68: 		if tc.DropFrame {
69: 			mode = fmt.Sprintf("%sDrop Frame: ON%s", ANSIYellow, ANSINormal)
70: 		}
71: 		if tc.Reverse {
72: 			mode += fmt.Sprintf(" %s(REVERSE PLAYBACK)%s", ANSIYellow, ANSINormal)
73: 		}
74: 		fmt.Printf("Mode:      %s\n", mode)
75: 
76: 		fmt.Printf("Signal:    %s (%.1f dBFS)\n", tc.SignalLevel, tc.DBFS)
77: 		fmt.Printf("Quality:   %.1f%%\n", tc.BitConfidence*100.0)
78: 
79: 		if len(tc.UserBits) > 0 {
80: 			fmt.Printf("\nUser Bits: ")
81: 			for i, b := range tc.UserBits {
82: 				if i > 0 {
83: 					fmt.Print(" ")
84: 				}
85: 				fmt.Printf("%02X", b)
86: 			}
87: 			fmt.Println()
88: 		}
89: 	} else {
90: 		fmt.Printf("%sNO SYNC%s\n", ANSIYellow, ANSINormal)
91: 	}
92: 
93: 	moveCursor(20, 1)
94: 	fmt.Println("Press Ctrl+C to exit")
95: }
96: 
97: func (t *TerminalOutput) renderPlain(tc ltc.Timecode) {
98: 	if tc.Valid {
99: 		fmt.Println(tc.String())
100: 	} else {
101: 		fmt.Println("--:--:--:--")
102: 	}
103: }
104: 
105: func (t *TerminalOutput) updateFPS() {
106: 	t.frameCount++
107: 	now := time.Now()
108: 	if t.lastUpdate.IsZero() {
109: 		t.lastUpdate = now
110: 		return
111: 	}
112: 	elapsed := now.Sub(t.lastUpdate)
113: 	if elapsed >= time.Second {
114: 		t.fps = float64(t.frameCount) / elapsed.Seconds()
115: 		t.frameCount = 0
116: 		t.lastUpdate = now
117: 	}
118: }
119: 
120: // Close finalizes terminal output and restores cursor state.
121: func (t *TerminalOutput) Close() error {
122: 	if t.useANSI {
123: 		fmt.Print(ANSICursorOn)
124: 	}
125: 	return nil
126: }
127: 
128: func clearScreen() {
129: 	fmt.Print(ANSIClear)
130: }
131: 
132: func moveCursor(row, col int) {
133: 	fmt.Printf("\033[%d;%dH", row, col)
134: }

(End of file - total 134 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/output/status.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/output/status.go</path>
<type>file</type>
<content>1: package output
2: 
3: import (
4: 	"goltclib/internal/ltc"
5: 	"goltclib/internal/signal"
6: )
7: 
8: // SignalIndicator summarizes signal strength for display.
9: type SignalIndicator struct {
10: 	Level  float32
11: 	Status signal.SignalLevel
12: }
13: 
14: // Bar returns a text bar for the signal level.
15: func (s *SignalIndicator) Bar() string {
16: 	return signal.LevelBar(s.Status)
17: }
18: 
19: // String returns a short label for the signal level.
20: func (s SignalIndicator) String() string {
21: 	return signal.LevelShortString(s.Status)
22: }
23: 
24: // OutputState tracks current and last-valid timecode state.
25: type OutputState struct {
26: 	Current     ltc.Timecode
27: 	LastValid   ltc.Timecode
28: 	HasSignal   bool
29: 	SignalValid bool
30: }
31: 
32: // Display returns the display string for the output state.
33: func (o *OutputState) Display() string {
34: 	if !o.SignalValid {
35: 		return "--:--:--:--"
36: 	}
37: 	return o.LastValid.String()
38: }
39: 
40: // NewOutputState constructs a new OutputState.
41: func NewOutputState() *OutputState {
42: 	return &OutputState{}
43: }

(End of file - total 43 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/output/json.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/output/json.go</path>
<type>file</type>
<content>1: package output
2: 
3: import (
4: 	"encoding/json"
5: 	"fmt"
6: 	"goltclib/internal/ltc"
7: 	"io"
8: 	"time"
9: )
10: 
11: // JSONOutput writes timecode updates as JSON.
12: type JSONOutput struct {
13: 	Writer io.Writer
14: }
15: 
16: // NewJSONOutput creates a JSONOutput that writes to the provided writer.
17: func NewJSONOutput(w io.Writer) *JSONOutput {
18: 	return &JSONOutput{Writer: w}
19: }
20: 
21: type jsonTimecode struct {
22: 	Timecode   string  `json:"timecode"`
23: 	Hours      int     `json:"hours"`
24: 	Minutes    int     `json:"minutes"`
25: 	Seconds    int     `json:"seconds"`
26: 	Frames     int     `json:"frames"`
27: 	DropFrame  bool    `json:"dropFrame"`
28: 	ColorFrame bool    `json:"colorFrame"`
29: 	FrameRate  float64 `json:"frameRate"`
30: 	UserBits   string  `json:"userBits"`
31: 	Timestamp  string  `json:"timestamp"`
32: }
33: 
34: // Write serializes the timecode to JSON and writes it.
35: func (j *JSONOutput) Write(tc ltc.Timecode) error {
36: 	if j.Writer == nil {
37: 		return fmt.Errorf("JSON output writer is nil")
38: 	}
39: 	jt := jsonTimecode{
40: 		Timecode:   tc.String(),
41: 		Hours:      tc.Hours,
42: 		Minutes:    tc.Minutes,
43: 		Seconds:    tc.Seconds,
44: 		Frames:     tc.Frames,
45: 		DropFrame:  tc.DropFrame,
46: 		ColorFrame: tc.ColorFrame,
47: 		FrameRate:  tc.FrameRate,
48: 		Timestamp:  time.Now().UTC().Format(time.RFC3339),
49: 	}
50: 
51: 	if len(tc.UserBits) > 0 {
52: 		jt.UserBits = fmt.Sprintf("%02X%02X%02X%02X%02X%02X%02X%02X",
53: 			tc.UserBits[0], tc.UserBits[1], tc.UserBits[2], tc.UserBits[3],
54: 			tc.UserBits[4], tc.UserBits[5], tc.UserBits[6], tc.UserBits[7])
55: 	}
56: 
57: 	data, err := json.Marshal(jt)
58: 	if err != nil {
59: 		return fmt.Errorf("failed to marshal JSON output: %w", err)
60: 	}
61: 
62: 	if _, err := j.Writer.Write(data); err != nil {
63: 		return fmt.Errorf("failed to write JSON output: %w", err)
64: 	}
65: 	if _, err := j.Writer.Write([]byte("\n")); err != nil {
66: 		return fmt.Errorf("failed to write JSON output newline: %w", err)
67: 	}
68: 	return nil
69: }
70: 
71: // Close is a no-op for JSONOutput.
72: func (j *JSONOutput) Close() error {
73: 	return nil
74: }

(End of file - total 74 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/output/udp.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/output/udp.go</path>
<type>file</type>
<content>1: package output
2: 
3: import (
4: 	"fmt"
5: 	"goltclib/internal/ltc"
6: 	"net"
7: )
8: 
9: // UDPConfig configures UDP output.
10: type UDPConfig struct {
11: 	Address string
12: 	Format  string
13: }
14: 
15: // UDPOutput sends timecode updates over UDP.
16: type UDPOutput struct {
17: 	conn   *net.UDPConn
18: 	config UDPConfig
19: }
20: 
21: // NewUDPOutput creates a new UDPOutput instance.
22: func NewUDPOutput(config UDPConfig) (*UDPOutput, error) {
23: 	addr, err := net.ResolveUDPAddr("udp", config.Address)
24: 	if err != nil {
25: 		return nil, fmt.Errorf("failed to resolve UDP address: %w", err)
26: 	}
27: 
28: 	conn, err := net.DialUDP("udp", nil, addr)
29: 	if err != nil {
30: 		return nil, fmt.Errorf("failed to dial UDP: %w", err)
31: 	}
32: 
33: 	return &UDPOutput{
34: 		conn:   conn,
35: 		config: config,
36: 	}, nil
37: }
38: 
39: // Write sends a timecode update in the configured format.
40: func (u *UDPOutput) Write(tc ltc.Timecode) error {
41: 	if u.conn == nil {
42: 		return fmt.Errorf("UDP output is not initialized")
43: 	}
44: 	if u.config.Format == "binary" {
45: 		return u.writeBinary(tc)
46: 	}
47: 	return u.writeJSON(tc)
48: }
49: 
50: func (u *UDPOutput) writeBinary(tc ltc.Timecode) error {
51: 	buf := make([]byte, 8)
52: 
53: 	buf[0] = byte(tc.Hours)
54: 	buf[1] = byte(tc.Minutes)
55: 	buf[2] = byte(tc.Seconds)
56: 	buf[3] = byte(tc.Frames)
57: 
58: 	flags := byte(0)
59: 	if tc.DropFrame {
60: 		flags |= 0x01
61: 	}
62: 	if tc.ColorFrame {
63: 		flags |= 0x02
64: 	}
65: 	buf[4] = flags
66: 
67: 	buf[5] = byte(tc.FrameRate)
68: 
69: 	if _, err := u.conn.Write(buf); err != nil {
70: 		return fmt.Errorf("failed to write UDP binary payload: %w", err)
71: 	}
72: 	return nil
73: }
74: 
75: func (u *UDPOutput) writeJSON(tc ltc.Timecode) error {
76: 	data := []byte(tc.String() + "\n")
77: 	if _, err := u.conn.Write(data); err != nil {
78: 		return fmt.Errorf("failed to write UDP JSON payload: %w", err)
79: 	}
80: 	return nil
81: }
82: 
83: // Close closes the UDP output connection.
84: func (u *UDPOutput) Close() error {
85: 	if u.conn != nil {
86: 		return u.conn.Close()
87: 	}
88: 	return nil
89: }

(End of file - total 89 lines)
</content>
```

---

## Assistant (Plan · claude-opus-4-6 · 4.3s)

Now let me read the remaining files and run the tests:

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/output/osc.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/output/osc.go</path>
<type>file</type>
<content>1: package output
2: 
3: import (
4: 	"fmt"
5: 	"goltclib/internal/ltc"
6: 	"net"
7: )
8: 
9: // OSCConfig configures OSC output.
10: type OSCConfig struct {
11: 	Address string
12: 	Host    string
13: 	Port    int
14: }
15: 
16: // OSCOutput sends timecode updates via OSC over UDP.
17: type OSCOutput struct {
18: 	conn   *net.UDPConn
19: 	config OSCConfig
20: }
21: 
22: // NewOSCOutput creates a new OSCOutput instance.
23: func NewOSCOutput(config OSCConfig) (*OSCOutput, error) {
24: 	addrStr := fmt.Sprintf("%s:%d", config.Host, config.Port)
25: 	addr, err := net.ResolveUDPAddr("udp", addrStr)
26: 	if err != nil {
27: 		return nil, fmt.Errorf("failed to resolve OSC address: %w", err)
28: 	}
29: 
30: 	conn, err := net.DialUDP("udp", nil, addr)
31: 	if err != nil {
32: 		return nil, fmt.Errorf("failed to dial OSC: %w", err)
33: 	}
34: 
35: 	return &OSCOutput{
36: 		conn:   conn,
37: 		config: config,
38: 	}, nil
39: }
40: 
41: // Write sends a timecode update as an OSC message.
42: func (o *OSCOutput) Write(tc ltc.Timecode) error {
43: 	if o.conn == nil {
44: 		return fmt.Errorf("OSC output is not initialized")
45: 	}
46: 	oscAddr := o.config.Address
47: 	if oscAddr == "" {
48: 		oscAddr = "/timecode"
49: 	}
50: 
51: 	dropFrame := 0
52: 	if tc.DropFrame {
53: 		dropFrame = 1
54: 	}
55: 
56: 	oscMessage := fmt.Sprintf("%s %d %d %d %d %d %.2f",
57: 		oscAddr,
58: 		tc.Hours,
59: 		tc.Minutes,
60: 		tc.Seconds,
61: 		tc.Frames,
62: 		dropFrame,
63: 		float64(tc.FrameRate),
64: 	)
65: 
66: 	if _, err := o.conn.Write([]byte(oscMessage)); err != nil {
67: 		return fmt.Errorf("failed to write OSC message: %w", err)
68: 	}
69: 	return nil
70: }
71: 
72: // Close closes the OSC output connection.
73: func (o *OSCOutput) Close() error {
74: 	if o.conn != nil {
75: 		return o.conn.Close()
76: 	}
77: 	return nil
78: }

(End of file - total 78 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/output/output_test.go"
}
```

**Output:**
```
<path>/home/steve/goltclib/internal/output/output_test.go</path>
<type>file</type>
<content>1: package output
2: 
3: import (
4: 	"bytes"
5: 	"encoding/json"
6: 	"goltclib/internal/ltc"
7: 	"goltclib/internal/signal"
8: 	"testing"
9: )
10: 
11: func TestJSONOutput_Write(t *testing.T) {
12: 	buf := &bytes.Buffer{}
13: 	j := NewJSONOutput(buf)
14: 
15: 	tc := ltc.Timecode{
16: 		Hours:     12,
17: 		Minutes:   30,
18: 		Seconds:   45,
19: 		Frames:    24,
20: 		DropFrame: false,
21: 		FrameRate: ltc.FrameRate30,
22: 		Valid:     true,
23: 		UserBits:  [8]byte{0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48},
24: 	}
25: 
26: 	if err := j.Write(tc); err != nil {
27: 		t.Fatalf("unexpected write error: %v", err)
28: 	}
29: 
30: 	var result map[string]interface{}
31: 	err := json.Unmarshal(buf.Bytes(), &result)
32: 	if err != nil {
33: 		t.Fatalf("failed to unmarshal JSON: %v", err)
34: 	}
35: 
36: 	if result["hours"].(float64) != 12 {
37: 		t.Errorf("expected hours=12, got %v", result["hours"])
38: 	}
39: 	if result["timecode"] != "12:30:45:24" {
40: 		t.Errorf("expected timecode=12:30:45:24, got %v", result["timecode"])
41: 	}
42: }
43: 
44: func TestSignalIndicator_Bar(t *testing.T) {
45: 	tests := []struct {
46: 		status signal.SignalLevel
47: 		want   string
48: 	}{
49: 		{signal.SignalLevelNone, "░░░░░░░░░░"},
50: 		{signal.SignalLevelWeak, "███░░░░░░░"},
51: 		{signal.SignalLevelGood, "███████░░░"},
52: 		{signal.SignalLevelClipping, "██████████"},
53: 	}
54: 
55: 	for _, tt := range tests {
56: 		si := &SignalIndicator{Status: tt.status}
57: 		got := si.Bar()
58: 		if got != tt.want {
59: 			t.Errorf("SignalIndicator{status=%d}.Bar() = %q, want %q", tt.status, got, tt.want)
60: 		}
61: 	}
62: }
63: 
64: func TestSignalIndicatorString(t *testing.T) {
65: 	tests := []struct {
66: 		status signal.SignalLevel
67: 		want   string
68: 	}{
69: 		{signal.SignalLevelNone, "No signal"},
70: 		{signal.SignalLevelWeak, "Weak"},
71: 		{signal.SignalLevelGood, "Good"},
72: 		{signal.SignalLevelClipping, "Clipping"},
73: 	}
74: 
75: 	for _, tt := range tests {
76: 		si := SignalIndicator{Status: tt.status}
77: 		got := si.String()
78: 		if got != tt.want {
79: 			t.Errorf("SignalIndicator{status=%d}.String() = %q, want %q", tt.status, got, tt.want)
80: 		}
81: 	}
82: }
83: 
84: func TestOutputState_Display(t *testing.T) {
85: 	state := NewOutputState()
86: 
87: 	state.SignalValid = false
88: 	if state.Display() != "--:--:--:--" {
89: 		t.Error("expected --:--:--:-- when SignalValid=false")
90: 	}
91: 
92: 	state.SignalValid = true
93: 	state.LastValid = ltc.Timecode{Hours: 12, Minutes: 30, Seconds: 45, Frames: 24, Valid: true}
94: 	if state.Display() != "12:30:45:24" {
95: 		t.Errorf("expected 12:30:45:24, got %s", state.Display())
96: 	}
97: }

(End of file - total 97 lines)
</content>
```

**Tool: read**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/plan-fixes.md"
}
```

**Output:**
```
<path>/home/steve/goltclib/plan-fixes.md</path>
<type>file</type>
<content>1: # LTC Decoder Implementation Plan
2: 
3: This document outlines the plan to fix identified issues and implement recommendations for the goltclib LTC audio decoder.
4: 
5: ## Phase 1: Safety & Error Handling (Critical)
6: 
7: **Priority: HIGH | Target: Week 1-2**
8: 
9: ### 1. Replace unsafe.Pointer in audio.go
10: - [ ] Replace unsafe casting in `float32FromBytes()` with `binary.LittleEndian.Uint32`
11: - [ ] Add validation for buffer length before conversion
12: - [ ] Add unit tests for byte-to-float conversion
13: - **Files**: `internal/audio/audio.go:84-86`
14: - **Impact**: Eliminates undefined behavior, improves portability
15: 
16: ### 2. Add Error Channels to Audio Callback
17: - [ ] Create `AudioError` type with context (error type, sample position, details)
18: - [ ] Add error channel to `AudioDevice` struct
19: - [ ] Propagate conversion errors from `onDeviceData()`
20: - [ ] Handle errors in main loop
21: - **Files**: `internal/audio/audio.go:67-81`
22: - **Impact**: Proper error handling for audio processing failures
23: 
24: ### 3. Fix Thread Safety in Decoder
25: - [ ] Implement finer-grained locking (separate locks for different stages)
26: - [ ] Profile lock contention under high load
27: - [ ] Consider channel-based processing pipeline as alternative
28: - [ ] Add concurrent access tests
29: - **Files**: `internal/decoder/decoder.go:48-86`
30: - **Impact**: Better performance under load, reduced latency
31: 
32: ## Phase 2: Core Algorithm Fixes (Critical)
33: 
34: **Priority: HIGH | Target: Week 3-4**
35: 
36: ### 4. Implement Proper Manchester Decoding
37: - [ ] Create state machine for Manchester-biphase decoding
38:   - Track transition timing per bit period
39:   - Handle single transition = 0, double transition = 1
40: - [ ] Handle edge cases:
41:   - Reverse playback detection
42:   - Variable speed tracking
43:   - Phase inversion
44: - [ ] Reference SMPTE 12M specification
45: - **Files**: `internal/tracker/clock.go:66-71`, `internal/decoder/manchester.go`
46: - **Impact**: Correct bit decoding, fixes fundamental algorithm issue
47: 
48: ### 5. Improve Frame Rate Detection
49: - [ ] Use sync word period analysis instead of transition counting
50: - [ ] Implement hysteresis for 29.97 vs 30 fps distinction
51: - [ ] Add confidence score for detected frame rate
52: - [ ] Smooth frame rate changes over time
53: - **Files**: `internal/tracker/transition.go:75-104`
54: - **Impact**: Accurate auto-detection of all standard rates
55: 
56: ### 6. Fix BCD Decoding Order
57: - [ ] Verify bit order matches SMPTE spec (LSB-first per nibble)
58: - [ ] Add bounds checking for BCD values (0-9 for units, 0-5/0-2 for tens)
59: - [ ] Add validation that decoded values are valid BCD
60: - **Files**: `internal/parser/bcd.go`
61: - **Impact**: Correct timecode values
62: 
63: ## Phase 3: Testing & Validation (High)
64: 
65: **Priority: MEDIUM | Target: Week 5-6**
66: 
67: ### 7. Add Integration Tests
68: - [ ] Generate synthetic LTC audio samples programmatically
69: - [ ] Test all frame rates: 24, 25, 29.97, 30 fps
70: - [ ] Test drop-frame timecode handling
71: - [ ] Test user bits extraction
72: - [ ] Create test fixtures for known-good LTC signals
73: - **Files**: New test files in `internal/decoder/`, `internal/parser/`
74: - **Impact**: Confidence in end-to-end decoding
75: 
76: ### 8. Add Signal Quality Tests
77: - [ ] Test with varying signal levels (-36dB, -18dB, -3dB)
78: - [ ] Test noise rejection (add white noise to signal)
79: - [ ] Test phase inversion detection
80: - [ ] Test signal dropout recovery
81: - **Files**: `internal/signal/signal_test.go`
82: - **Impact**: Robustness under real-world conditions
83: 
84: ### 9. Performance Testing
85: - [ ] Benchmark decoder at 48kHz sample rate
86: - [ ] Measure end-to-end latency
87: - [ ] Profile memory allocations
88: - [ ] Test with various buffer sizes
89: - **Files**: New benchmark tests
90: - **Impact**: Ensure real-time performance requirements
91: 
92: ## Phase 4: Enhancements (Medium)
93: 
94: **Priority: LOW | Target: Week 7-8**
95: 
96: ### 10. Add Signal Quality Metrics
97: - [ ] Implement confidence scoring per bit
98: - [ ] Track signal strength in dBFS
99: - [ ] Add quality indicator to output
100: - [ ] Expose metrics via callback
101: - **Files**: `internal/signal/quality.go`, output modules
102: - **Impact**: Better diagnostics for users
103: 
104: ### 11. Implement Reverse Playback Support
105: - [ ] Detect playback direction from transition patterns
106: - [ ] Handle timecode decrementing
107: - [ ] Update frame rate tracking for reverse
108: - **Files**: `internal/tracker/transition.go`
109: - **Impact**: Support shuttle/reverse playback modes
110: 
111: ### 12. Add Drop-Frame Validation
112: - [ ] Verify DF flag consistency with frame numbers
113: - [ ] Implement drop-frame calculation rules
114: - [ ] Skip frames 0 and 1 at appropriate minutes
115: - **Files**: `internal/parser/flags.go`
116: - **Impact**: Correct NTSC drop-frame handling
117: 
118: ## Success Metrics
119: 
120: - [ ] All existing tests pass
121: - [ ] New tests achieve >80% coverage
122: - [ ] No unsafe.Pointer usage
123: - [ ] Zero data races in race detector
124: - [ ] Manchester decoding validated against reference signals
125: - [ ] Latency <100ms end-to-end
126: - [ ] Handles all standard frame rates (24/25/29.97/30 fps)
127: 
128: ## Tradeoff Decisions
129: 
130: ### Decision 1: Manchester Decoder Complexity
131: **Option A**: Keep simple decoder, add complexity later
132: - Pros: Faster implementation
133: - Cons: May decode incorrectly in edge cases
134: 
135: **Option B**: Implement full state machine now
136: - Pros: Correct decoding from start
137: - Cons: More complex, longer implementation
138: 
139: **Recommendation**: Option B - Core algorithm must be correct
140: 
141: ### Decision 2: Thread Safety Approach
142: **Option A**: Keep mutex, optimize locking
143: - Pros: Simpler, less refactoring
144: - Cons: Still has contention
145: 
146: **Option B**: Channel-based pipeline
147: - Pros: Better concurrency, no locks
148: - Cons: More complex, harder to debug
149: 
150: **Recommendation**: Option A for Phase 1, consider Option B in Phase 4
151: 
152: ### Decision 3: Audio Format Support
153: **Option A**: Support only F32 (current)
154: - Pros: Simple, fast
155: - Cons: Limited device compatibility
156: 
157: **Option B**: Support all formats (S16, S24, S32, U8)
158: - Pros: Better compatibility
159: - Cons: More conversion code
160: 
161: **Recommendation**: Option A for now, add formats based on user feedback
162: 
163: ## Implementation Order
164: 
165: 1. Fix unsafe.Pointer (safety)
166: 2. Add error channels (safety)
167: 3. Fix thread safety (performance)
168: 4. Implement proper Manchester (correctness)
169: 5. Fix frame rate detection (correctness)
170: 6. Add integration tests (confidence)
171: 7. Add signal quality metrics (usability)
172: 8. Add enhancements (features)
173: 
174: ## References
175: 
176: - SMPTE 12M: Time and Control Code
177: - EBU Tech 3097: Time-And-Control Code
178: - libltc implementation: https://x42.github.io/libltc/
179: - Manchester encoding: https://en.wikipedia.org/wiki/Manchester_code

(End of file - total 179 lines)
</content>
```

---

## Assistant (Plan · claude-opus-4-6 · 4.3s)

Now let me run the tests to understand the current state:

**Tool: bash**

**Input:**
```json
{
  "command": "go test ./... 2>&1",
  "description": "Run all tests in the codebase"
}
```

**Output:**
```
ok  	goltclib	(cached)
ok  	goltclib/cmd/goltclib	(cached)
ok  	goltclib/internal/aligner	(cached)
ok  	goltclib/internal/audio	(cached)
ok  	goltclib/internal/decoder	(cached)
ok  	goltclib/internal/ltc	(cached)
ok  	goltclib/internal/output	(cached)
ok  	goltclib/internal/parser	(cached)
ok  	goltclib/internal/signal	(cached)
ok  	goltclib/internal/tracker	(cached)

```

**Tool: bash**

**Input:**
```json
{
  "command": "go vet ./... 2>&1",
  "description": "Run go vet on all packages"
}
```

---

## Assistant (Plan · claude-opus-4-6 · 25.0s)

**Tool: bash**

**Input:**
```json
{
  "command": "go test -race ./... 2>&1",
  "description": "Run tests with race detector",
  "timeout": 120000
}
```

**Output:**
```
ok  	goltclib	1.007s
ok  	goltclib/cmd/goltclib	1.008s
ok  	goltclib/internal/aligner	1.009s
ok  	goltclib/internal/audio	1.008s
ok  	goltclib/internal/decoder	6.453s
ok  	goltclib/internal/ltc	1.008s
ok  	goltclib/internal/output	1.009s
ok  	goltclib/internal/parser	1.008s
ok  	goltclib/internal/signal	1.011s
ok  	goltclib/internal/tracker	1.008s

```

**Tool: bash**

**Input:**
```json
{
  "command": "go build ./... 2>&1",
  "description": "Build all packages"
}
```

---

## Assistant (Plan · claude-opus-4-6 · 106.5s)

Good - all tests pass, no race conditions, and the build is clean. Now I have a complete picture. Let me compile the comprehensive code review.

---

# Complete Code Review: goltclib

## Overview

This is a well-structured Go project implementing a real-time LTC (Linear Timecode) audio decoder. The pipeline flows: **audio capture -> signal processing -> transition tracking -> bit clock -> frame alignment -> parsing -> output**. All tests pass, `go vet` is clean, and the race detector finds no issues.

I'll organize findings by severity: **Bugs**, **Design Issues**, **Code Quality**, **Dead Code / Cleanup**, and **Missing Functionality**.

---

## 1. BUGS / CORRECTNESS ISSUES

### 1.1 Audio device only handles FormatF32 bytes correctly
**File**: `internal/audio/audio.go:86-103`

`onDeviceData` always assumes 4 bytes per sample (`offset := i * 4`) and calls `float32FromBytes`. This is only correct for `FormatF32`. If someone creates an `AudioDevice` with `FormatS16` (2 bytes/sample), `FormatS24` (3 bytes), or `FormatU8` (1 byte), the conversion will produce garbage or panic.

The `AudioConfig` exposes a `Format` field and `types.go` defines all five formats, so users can set non-F32 formats that will silently fail.

**Recommendation**: Either (a) enforce `FormatF32` only and remove the other format constants from the public API, or (b) implement proper conversion for each format in `onDeviceData`.

### 1.2 `ParityValidator.ValidateParity` checks zeros, not ones
**File**: `internal/aligner/parity.go:16-29`

The SMPTE parity bit ensures the total number of **ones** in the frame is even. The current implementation counts **zeros** and checks if that count is even. For an 80-bit frame, if the number of zeros is even then the number of ones (80 - zeros) is also even, so the math works out. However, the code is semantically confusing and the doc comment says "even parity across the frame bits" without clarifying. This is technically not a bug (since 80 is even, even zeros ↔ even ones), but if `FrameBits` ever changed, it could break.

**Recommendation**: Count ones instead for clarity and correctness regardless of frame size.

### 1.3 `ParityValidator.checkEnabled` field is never consulted
**File**: `internal/aligner/parity.go:4-6, 83-93`

`ValidateParity`, `ValidateFrame`, etc. never check `p.checkEnabled`. The `SetCheckEnabled`/`IsCheckEnabled` methods exist but have no effect on behavior.

**Recommendation**: Either use `checkEnabled` in `ValidateFrame` or remove it.

### 1.4 Integration test uses `string(rune(rate))` for subtest names
**File**: `internal/decoder/integration_test.go:103`

```go
t.Run(string(rune(rate)), func(t *testing.T) {
```

`rate` is a `float64` like 24.0 or 29.97. `rune(24)` is a non-printable control character. `rune(29.97)` truncates to `rune(29)` which is also a control character. Subtest names will be invisible/garbled.

**Recommendation**: Use `fmt.Sprintf("%.2ffps", rate)` instead.

### 1.5 `OSCOutput.Write` does not implement the OSC binary protocol
**File**: `internal/output/osc.go:56-64`

It sends a plain text string like `/timecode 10 30 45 12 0 30.00`. Real OSC uses a specific binary encoding (null-padded address, type tag string, aligned arguments). Any OSC receiver will reject this.

**Recommendation**: Either implement proper OSC binary encoding per the OSC 1.0 spec, use a library like `go-osc`, or document this as a simplified/placeholder format.

### 1.6 `UDPOutput.writeJSON` sends plain text, not JSON
**File**: `internal/output/udp.go:75-81`

The "json" format branch just sends `tc.String() + "\n"` which is a timecode string like `"10:30:45:12"`, not JSON. The method is named `writeJSON` and the format option is presumably "json".

**Recommendation**: Actually serialize to JSON or rename this to something like `writeText`.

### 1.7 `UDPOutput.writeBinary` truncates `FrameRate` to byte
**File**: `internal/output/udp.go:67`

```go
buf[5] = byte(tc.FrameRate)
```

`tc.FrameRate` is `float64`. `byte(29.97)` = `byte(29)` = 29. This loses the distinction between 29.97 and 30, which is exactly the critical distinction for drop-frame.

**Recommendation**: Use a proper encoding - either send the frame rate as a float32 (4 bytes) or use an enum byte (0=24, 1=25, 2=29.97, 3=30).

### 1.8 `CalculateConfidence` checks `bits[0:16]` against sync pattern, but bits may be payload
**File**: `internal/decoder/confidence.go:65-81`

`calculateSyncWordScore` always checks `bits[0:16]` for the sync pattern. But the sync word is at position 64-79 in an LTC frame, not at the beginning. This function is also never called from the decoder pipeline.

**Recommendation**: Fix offset or remove this unused code.

---

## 2. DESIGN ISSUES

### 2.1 `AudioDevice` has data races on `running` and `onData`
**File**: `internal/audio/audio.go:126, 133, 148, 157-158`

`running` is set in `Start`/`Stop` (main goroutine) and read in `IsRunning` (potentially any goroutine). `onData` can be set via `OnData` while `onDeviceData` reads it on the audio callback thread. These should use `sync/atomic` or a mutex. The race detector doesn't catch this because tests don't exercise the concurrent path through malgo callbacks.

### 2.2 `TerminalOutput` writes directly to stdout via `fmt.Printf`
**File**: `internal/output/terminal.go:54-94`

This makes it untestable and couples output to stdout. The `Write` method returns `nil` always, swallowing any print errors.

**Recommendation**: Accept an `io.Writer` parameter (like `JSONOutput` does). This also makes it testable.

### 2.3 `Decoder` reaches into internal fields of `FrameAligner`
**File**: `internal/decoder/integration_test.go:146`

```go
t.Logf("Total bits extracted: %d", d.align.BufferLength())
```

This works because the test is in the `decoder` package, but `align` is unexported, so it's fine. However, `FrameAligner` is exported but there's no doc comment on the type (`internal/aligner/aligner.go:15`).

### 2.4 `Timecode.SignalLevel` is `string` but `signal.SignalLevel` is `int`
**File**: `internal/ltc/timecode.go:28` vs `internal/signal/quality.go:14`

The `Timecode` struct stores `SignalLevel` as `string` (set from `quality.String()` in `decoder.go:106`), while there's a proper `SignalLevel` enum in the signal package. This makes it impossible to programmatically compare signal levels from a `Timecode`.

**Recommendation**: Use `signal.SignalLevel` in `Timecode` or keep both string and enum.

### 2.5 `Timecode.DBFS` is `float64` but all signal functions use `float32`
**File**: `internal/ltc/timecode.go:27`

`DBFS` in `Timecode` is `float64`, but `SignalQuality.DBFS` is `float32`. The decoder does `d.lastDBFS = float64(quality.DBFS)`. Not a bug, but inconsistent.

### 2.6 Frame rate detection is fragile
**File**: `internal/parser/parser.go:66-82`

The heuristic uses `maxFramesObserved` to guess frame rate. This means:
- The first frames decoded always get `FrameRate24` (unless drop-frame flag is set)
- At frame 24, it switches to 25fps
- At frame 25+, it switches to 30fps
- There's no way to configure the expected frame rate

This will cause incorrect frame rates in the initial seconds until enough frames are observed. This is noted in `plan-fixes.md` as a known issue.

**Recommendation**: Allow passing expected frame rate as a config option.

### 2.7 `closestFrameRate` is duplicated
**Files**: `internal/tracker/transition.go:90-104` and `internal/tracker/framerate.go:58-71`

`closestFrameRate` and `findClosestFrameRate` are nearly identical functions in the same package.

**Recommendation**: Keep one, remove the other.

---

## 3. CODE QUALITY

### 3.1 Missing doc comments on exported identifiers
Per AGENTS.md guidelines ("Exported identifiers must have documentation comments"):

- `internal/aligner/aligner.go:15` - `FrameAligner` struct
- `internal/aligner/aligner.go:49` - `ProcessBits` method
- `internal/aligner/aligner.go:132` - `FindReverseSync` method
- `internal/aligner/aligner.go:166` - `IsAligned` method
- `internal/aligner/sync.go:73` - `FindPartialSync` method
- `internal/aligner/sync.go:105` - `Confidence` method
- `internal/signal/processor.go:63` - `SetThresholds` method
- `internal/signal/quality.go:70` - `SignalQuality.String()` method
- `internal/tracker/transition.go:106` - `GetSpeed` method
- `internal/tracker/framerate.go:73` - `FrameRateDetector.Reset` method

### 3.2 Allocations in hot path
**File**: `internal/signal/processor.go:36`

```go
transitions := make([]Transition, 0)
```

This is called for every audio chunk. Pre-allocating with an estimated capacity would reduce GC pressure: `make([]Transition, 0, len(samples)/20)`.

Similarly in `internal/decoder/decoder.go:87`:
```go
bits := make([]int, len(bitEvents))
```

And `internal/tracker/clock.go:37`:
```go
bitEvents := make([]BitEvent, 0)
```

### 3.3 `LevelBar` uses string concatenation in a loop
**File**: `internal/signal/quality.go:115-123`

```go
bar := ""
for i := 0; i < 10; i++ {
    if i < filled { bar += "█" } else { bar += "░" }
}
```

Should use `strings.Builder` or `strings.Repeat`.

### 3.4 Committed binaries
The repo root contains two compiled binaries: `goltclib` and `main`. These should be in `.gitignore`.

### 3.5 `go.mod` specifies `go 1.25.0`
**File**: `go.mod:3`

Go 1.25 doesn't exist yet (as of Feb 2026 the latest is 1.24). This should be a real version like `go 1.23` or `go 1.24`.

### 3.6 `internal/network/` is an empty directory
No files at all - just a placeholder. Should be removed until it's needed.

---

## 4. DEAD CODE / UNUSED CODE

### 4.1 `ConfidenceMetrics` and `CalculateConfidence` are never called
**File**: `internal/decoder/confidence.go`

This entire file defines types and functions that are never used in the decoder pipeline. `decoder.go` computes its own confidence from `BitEvent.Confidence` values.

### 4.2 `SyncDetector` is not used in the pipeline
**File**: `internal/aligner/sync.go`

The doc comment explicitly says "Currently defined but not integrated into FrameAligner." It's only exercised in tests.

### 4.3 `FrameRateDetector` is never used in the pipeline
**File**: `internal/tracker/framerate.go`

`NewFrameRateDetector` is never called anywhere in production code. The decoder relies on `parser.FrameParser` for frame rate detection and `TransitionTracker.DetectFrameRate` is a stub.

### 4.4 `ErrNoSync` is never used
**File**: `internal/decoder/decoder.go:14`

Defined but never returned or checked anywhere.

### 4.5 `BGFFlags` and `parseBGFFlags` are never used
**File**: `internal/parser/flags.go:6-25`

`parseBGFFlags` is defined but never called. `BGFFlags` is exported but unused.

### 4.6 `output.OutputState` and `output.SignalIndicator` are never used in production
**File**: `internal/output/status.go`

Only exercised in tests, not used by the decoder or main.

---

## 5. MISSING FUNCTIONALITY / GAPS

### 5.1 No graceful shutdown of audio error channel
**File**: `internal/audio/audio.go:51`

The error channel is never closed. If the audio callback sends errors after `Close()`, they'll be silently dropped (buffered channel). Minor, but a close on `Close()` would be cleaner.

### 5.2 No CLI flag for output format
**File**: `cmd/goltclib/main.go`

The main command only supports terminal output. There are no flags to enable JSON, UDP, or OSC output despite those modules existing.

### 5.3 No sample rate flag
**File**: `cmd/goltclib/main.go:46`

Sample rate is hardcoded to 48000. Should be a CLI flag.

### 5.4 No test coverage for OSC, UDP, or terminal output
Only `JSONOutput`, `SignalIndicator`, and `OutputState` have tests. The network outputs and terminal output are untested.

### 5.5 Parity validation is not used in the decoder pipeline
`ParityValidator` exists and is tested, but neither `FrameAligner.ProcessBits` nor `Decoder.ProcessSamples` ever validates parity.

---

## 6. REFACTORING RECOMMENDATIONS (Prioritized)

Here's my recommended plan, roughly ordered by impact:

### HIGH PRIORITY (correctness/safety)

| # | Issue | Files | Effort |
|---|-------|-------|--------|
| 1 | Fix audio format handling (1.1) - enforce F32 or implement conversion | `audio/audio.go`, `audio/types.go` | Small |
| 2 | Fix OSC protocol (1.5) - either implement proper OSC or remove/rename | `output/osc.go` | Medium |
| 3 | Fix UDP "JSON" format (1.6) - actually send JSON | `output/udp.go` | Small |
| 4 | Fix UDP binary frame rate truncation (1.7) | `output/udp.go` | Small |
| 5 | Add frame rate config option (2.6) | `decoder/decoder.go`, `parser/parser.go` | Small |
| 6 | Fix integration test subtest names (1.4) | `decoder/integration_test.go` | Tiny |
| 7 | Fix `go.mod` Go version (3.5) | `go.mod` | Tiny |

### MEDIUM PRIORITY (cleanup/quality)

| # | Issue | Files | Effort |
|---|-------|-------|--------|
| 8 | Remove dead code: `confidence.go`, `SyncDetector`, `FrameRateDetector`, `ErrNoSync`, `BGFFlags` | Multiple | Small |
| 9 | Remove empty `internal/network/` dir | Directory | Tiny |
| 10 | Remove committed binaries, add `.gitignore` | Root | Tiny |
| 11 | Add doc comments to all exported identifiers (3.1) | Multiple | Small |
| 12 | Deduplicate `closestFrameRate` (2.7) | `tracker/` | Tiny |
| 13 | Fix `ParityValidator.checkEnabled` - use it or remove it (1.3) | `aligner/parity.go` | Tiny |
| 14 | Make `TerminalOutput` accept `io.Writer` (2.2) | `output/terminal.go` | Small |
| 15 | Integrate parity validation into the pipeline (5.5) | `decoder/decoder.go` | Small |

### LOW PRIORITY (performance/polish)

| # | Issue | Files | Effort |
|---|-------|-------|--------|
| 16 | Pre-allocate slices in hot path (3.2) | Multiple | Small |
| 17 | Fix `LevelBar` string concatenation (3.3) | `signal/quality.go` | Tiny |
| 18 | Add data race protection to `AudioDevice` (2.1) | `audio/audio.go` | Small |
| 19 | Add CLI flags for output format, sample rate (5.2, 5.3) | `cmd/goltclib/main.go` | Medium |
| 20 | Add tests for OSC, UDP, terminal outputs (5.4) | `output/` | Medium |
| 21 | Consistent types for DBFS/SignalLevel (2.4, 2.5) | `ltc/timecode.go` | Small |

---

**Tool: question**

**Input:**
```json
{
  "questions": [
    {
      "question": "How would you like to proceed with these findings? I can start implementing fixes in priority order, or you may want to focus on a specific area first.",
      "header": "Next steps",
      "options": [
        {
          "label": "All high priority fixes",
          "description": "Work through all 7 high-priority items in order"
        },
        {
          "label": "Dead code cleanup first",
          "description": "Remove unused code/files first to simplify the codebase before other changes"
        },
        {
          "label": "Bugs only",
          "description": "Fix only the concrete bugs (items 1-8) and skip refactoring"
        },
        {
          "label": "Full sweep",
          "description": "Work through all 21 items in priority order"
        }
      ]
    }
  ]
}
```

**Output:**
```
User has answered your questions: "How would you like to proceed with these findings? I can start implementing fixes in priority order, or you may want to focus on a specific area first."="Full sweep". You can now continue with the user's answers in mind.
```

---

## Assistant (Plan · claude-opus-4-6 · 9.2s)

Let me create a comprehensive todo list and work through all 21 items.

**Tool: todowrite**

**Input:**
```json
{
  "todos": [
    {
      "content": "1. Fix audio format handling - enforce F32 or implement conversion",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "2. Fix OSC protocol - implement proper OSC or rename/document",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "3. Fix UDP 'JSON' format - actually send JSON",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "4. Fix UDP binary frame rate truncation",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "5. Add frame rate config option to DecoderConfig",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "6. Fix integration test subtest names (string(rune(rate)))",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "7. Fix go.mod Go version",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "8. Remove dead code: confidence.go, SyncDetector, FrameRateDetector, ErrNoSync, BGFFlags",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "9. Remove empty internal/network/ directory",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "10. Remove committed binaries, add .gitignore",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "11. Add doc comments to all exported identifiers",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "12. Deduplicate closestFrameRate in tracker/",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "13. Fix ParityValidator.checkEnabled - use it or remove it",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "14. Make TerminalOutput accept io.Writer",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "15. Integrate parity validation into decoder pipeline",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "16. Pre-allocate slices in hot path",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "17. Fix LevelBar string concatenation",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "18. Add data race protection to AudioDevice",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "19. Add CLI flags for output format, sample rate",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "20. Add tests for OSC, UDP, terminal outputs",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "21. Consistent types for DBFS/SignalLevel in Timecode",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "Final: Run all tests and verify everything passes",
      "status": "pending",
      "priority": "high"
    }
  ]
}
```

**Output:**
```
[
  {
    "content": "1. Fix audio format handling - enforce F32 or implement conversion",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "2. Fix OSC protocol - implement proper OSC or rename/document",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "3. Fix UDP 'JSON' format - actually send JSON",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "4. Fix UDP binary frame rate truncation",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "5. Add frame rate config option to DecoderConfig",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "6. Fix integration test subtest names (string(rune(rate)))",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "7. Fix go.mod Go version",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "8. Remove dead code: confidence.go, SyncDetector, FrameRateDetector, ErrNoSync, BGFFlags",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "9. Remove empty internal/network/ directory",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "10. Remove committed binaries, add .gitignore",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "11. Add doc comments to all exported identifiers",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "12. Deduplicate closestFrameRate in tracker/",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "13. Fix ParityValidator.checkEnabled - use it or remove it",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "14. Make TerminalOutput accept io.Writer",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "15. Integrate parity validation into decoder pipeline",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "16. Pre-allocate slices in hot path",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "17. Fix LevelBar string concatenation",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "18. Add data race protection to AudioDevice",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "19. Add CLI flags for output format, sample rate",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "20. Add tests for OSC, UDP, terminal outputs",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "21. Consistent types for DBFS/SignalLevel in Timecode",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "Final: Run all tests and verify everything passes",
    "status": "pending",
    "priority": "high"
  }
]
```

---

## Assistant (Plan · claude-opus-4-6 · 7.9s)

**Tool: todowrite**

**Input:**
```json
{
  "todos": [
    {
      "content": "1. Fix audio format handling - enforce F32 or implement conversion",
      "status": "in_progress",
      "priority": "high"
    },
    {
      "content": "2. Fix OSC protocol - implement proper OSC or rename/document",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "3. Fix UDP 'JSON' format - actually send JSON",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "4. Fix UDP binary frame rate truncation",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "5. Add frame rate config option to DecoderConfig",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "6. Fix integration test subtest names (string(rune(rate)))",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "7. Fix go.mod Go version",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "8. Remove dead code: confidence.go, SyncDetector, FrameRateDetector, ErrNoSync, BGFFlags",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "9. Remove empty internal/network/ directory",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "10. Remove committed binaries, add .gitignore",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "11. Add doc comments to all exported identifiers",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "12. Deduplicate closestFrameRate in tracker/",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "13. Fix ParityValidator.checkEnabled - use it or remove it",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "14. Make TerminalOutput accept io.Writer",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "15. Integrate parity validation into decoder pipeline",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "16. Pre-allocate slices in hot path",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "17. Fix LevelBar string concatenation",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "18. Add data race protection to AudioDevice",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "19. Add CLI flags for output format, sample rate",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "20. Add tests for OSC, UDP, terminal outputs",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "21. Consistent types for DBFS/SignalLevel in Timecode",
      "status": "pending",
      "priority": "low"
    },
    {
      "content": "Final: Run all tests and verify everything passes",
      "status": "pending",
      "priority": "high"
    }
  ]
}
```

**Output:**
```
[
  {
    "content": "1. Fix audio format handling - enforce F32 or implement conversion",
    "status": "in_progress",
    "priority": "high"
  },
  {
    "content": "2. Fix OSC protocol - implement proper OSC or rename/document",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "3. Fix UDP 'JSON' format - actually send JSON",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "4. Fix UDP binary frame rate truncation",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "5. Add frame rate config option to DecoderConfig",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "6. Fix integration test subtest names (string(rune(rate)))",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "7. Fix go.mod Go version",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "8. Remove dead code: confidence.go, SyncDetector, FrameRateDetector, ErrNoSync, BGFFlags",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "9. Remove empty internal/network/ directory",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "10. Remove committed binaries, add .gitignore",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "11. Add doc comments to all exported identifiers",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "12. Deduplicate closestFrameRate in tracker/",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "13. Fix ParityValidator.checkEnabled - use it or remove it",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "14. Make TerminalOutput accept io.Writer",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "15. Integrate parity validation into decoder pipeline",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "16. Pre-allocate slices in hot path",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "17. Fix LevelBar string concatenation",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "18. Add data race protection to AudioDevice",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "19. Add CLI flags for output format, sample rate",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "20. Add tests for OSC, UDP, terminal outputs",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "21. Consistent types for DBFS/SignalLevel in Timecode",
    "status": "pending",
    "priority": "low"
  },
  {
    "content": "Final: Run all tests and verify everything passes",
    "status": "pending",
    "priority": "high"
  }
]
```

---

## Assistant (Plan · claude-opus-4-6 · 12.3s)

Starting with item 1. The best approach for the audio format handling is to implement proper conversion for all formats, since the types are already defined. The `onDeviceData` callback needs to handle each format's byte width and convert to float32.

**Tool: edit**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/audio/audio.go",
  "oldString": "import (\n\t\"encoding/binary\"\n\t\"fmt\"\n\t\"math\"\n\t\"unsafe\"\n\n\t\"github.com/gen2brain/malgo\"\n)",
  "newString": "import (\n\t\"encoding/binary\"\n\t\"fmt\"\n\t\"math\"\n\t\"unsafe\"\n\n\t\"github.com/gen2brain/malgo\"\n)\n\n// bytesPerSample returns the number of bytes per sample for a given format.\nfunc bytesPerSample(f FormatType) int {\n\tswitch f {\n\tcase FormatU8:\n\t\treturn 1\n\tcase FormatS16:\n\t\treturn 2\n\tcase FormatS24:\n\t\treturn 3\n\tcase FormatS32:\n\t\treturn 4\n\tcase FormatF32:\n\t\treturn 4\n\tdefault:\n\t\treturn 4\n\t}\n}\n\n// convertSample converts raw bytes to a float32 sample in the range [-1, 1].\nfunc convertSample(b []byte, f FormatType) float32 {\n\tswitch f {\n\tcase FormatU8:\n\t\tif len(b) < 1 {\n\t\t\treturn 0\n\t\t}\n\t\treturn (float32(b[0]) - 128.0) / 128.0\n\tcase FormatS16:\n\t\tif len(b) < 2 {\n\t\t\treturn 0\n\t\t}\n\t\tv := int16(binary.LittleEndian.Uint16(b))\n\t\treturn float32(v) / 32768.0\n\tcase FormatS24:\n\t\tif len(b) < 3 {\n\t\t\treturn 0\n\t\t}\n\t\t// Sign-extend 24-bit to 32-bit\n\t\tv := int32(b[0]) | int32(b[1])<<8 | int32(b[2])<<16\n\t\tif v&0x800000 != 0 {\n\t\t\tv |= ^0xFFFFFF // sign extend\n\t\t}\n\t\treturn float32(v) / 8388608.0\n\tcase FormatS32:\n\t\tif len(b) < 4 {\n\t\t\treturn 0\n\t\t}\n\t\tv := int32(binary.LittleEndian.Uint32(b))\n\t\treturn float32(v) / 2147483648.0\n\tcase FormatF32:\n\t\treturn float32FromBytes(b)\n\tdefault:\n\t\treturn float32FromBytes(b)\n\t}\n}"
}
```

**Error:**
```
Error: The user has specified a rule which prevents you from using this specific tool call. Here are some of the relevant rules [{"permission":"*","pattern":"*","action":"allow"},{"permission":"edit","pattern":"*","action":"deny"},{"permission":"edit","pattern":".opencode/plans/*.md","action":"allow"},{"permission":"edit","pattern":"../.local/share/opencode/plans/*.md","action":"allow"}]
```

---

## Assistant (Plan · claude-opus-4-6 · 114.9s)

It appears I'm still in plan/read-only mode. I cannot make edits yet. Let me present the full plan for your approval before proceeding.

---

## Full Implementation Plan

Here's the detailed plan for all 21 items. Should I proceed with executing these changes?

### Item 1: Fix audio format handling
- In `audio/audio.go`: Add `bytesPerSample(FormatType) int` and `convertSample([]byte, FormatType) float32` functions
- Change `onDeviceData` to use `bytesPerSample(a.config.Format)` instead of hardcoded `4`, and `convertSample(b, a.config.Format)` instead of `float32FromBytes`
- Add test cases for S16, S24, S32, U8 conversion

### Item 2: Fix OSC protocol
- Replace the plain-text OSC message with proper OSC 1.0 binary encoding (null-padded address, type tag string `,iiiif\0\0`, 4-byte big-endian int args, 4-byte big-endian float)
- This avoids adding a dependency while being spec-compliant

### Item 3: Fix UDP "JSON" format
- Change `writeJSON` to use `encoding/json` to marshal a proper JSON object (reuse the `jsonTimecode` struct pattern from `json.go`)

### Item 4: Fix UDP binary frame rate truncation
- Encode frame rate as a byte enum: 0=24fps, 1=25fps, 2=29.97fps, 3=30fps
- Add a `frameRateToByte` helper

### Item 5: Add frame rate config option
- Add `FrameRate float64` to `DecoderConfig`
- If set (non-zero), pass it to the tracker and parser as the initial/fixed rate
- Default behavior (0) keeps auto-detection

### Item 6: Fix integration test subtest names
- Change `string(rune(rate))` to `fmt.Sprintf("%.2ffps", rate)`

### Item 7: Fix go.mod version
- Change `go 1.25.0` to `go 1.24.0`

### Item 8: Remove dead code
- Delete `internal/decoder/confidence.go` entirely
- Delete `internal/aligner/sync.go` entirely
- Delete `internal/tracker/framerate.go` entirely
- Remove `ErrNoSync` from `decoder.go`
- Remove `BGFFlags` and `parseBGFFlags` from `parser/flags.go`
- Remove corresponding tests: `TestSyncDetector`, `TestSyncDetector_FindPartialSync` from `aligner_test.go`; `TestFrameRateDetector*` from `tracker_test.go`

### Item 9: Remove empty network directory
- `rm -rf internal/network/`

### Item 10: Remove binaries, add .gitignore
- Delete `goltclib` and `main` binaries from repo
- Create `.gitignore` with Go binary patterns

### Item 11: Add doc comments
- Add godoc comments to ~10 exported identifiers missing them

### Item 12: Deduplicate closestFrameRate
- Remove `closestFrameRate` from `transition.go`, use `findClosestFrameRate` from `framerate.go`
- Wait -- since item 8 deletes `framerate.go`, I'll keep `closestFrameRate` in `transition.go` and just rename it for consistency

### Item 13: Fix checkEnabled
- Make `ValidateFrame` respect `checkEnabled` - skip parity check when disabled

### Item 14: Make TerminalOutput accept io.Writer
- Add `writer io.Writer` field, default to `os.Stdout`
- Replace all `fmt.Printf` with `fmt.Fprintf(t.writer, ...)`
- Update constructor

### Item 15: Integrate parity validation
- In `decoder.go`, after parsing a frame, call `ParityValidator.ValidateFrame` and skip invalid frames
- Add `ParityValidator` to the `Decoder` struct

### Item 16: Pre-allocate slices
- `signal/processor.go`: `make([]Transition, 0, len(samples)/20)`
- `tracker/clock.go`: `make([]BitEvent, 0, len(transitions)/2)`
- `aligner/aligner.go`: `make([]AlignedFrame, 0, 2)`

### Item 17: Fix LevelBar
- Replace string concatenation with `strings.Repeat`

### Item 18: Add race protection to AudioDevice
- Use `sync/atomic` for `running` (change to `atomic.Bool`)
- Use `sync.RWMutex` to protect `onData`

### Item 19: Add CLI flags
- Add `-format` (terminal/json), `-samplerate`, `-udp`, `-osc` flags
- Wire them up in main

### Item 20: Add tests for outputs
- Add tests for `UDPOutput` and `OSCOutput` using local UDP listener
- Add test for `TerminalOutput` using a `bytes.Buffer`

### Item 21: Consistent types
- Change `Timecode.DBFS` to `float32`
- Change `Timecode.SignalLevel` to `signal.SignalLevel` (this creates an import from `ltc` to `signal` which is a new dependency direction)
- Actually, to avoid circular deps, keep `SignalLevel` as `string` in `ltc` (since `ltc` shouldn't import `signal`), but also add a `SignalLevelCode int` field for programmatic access

Let me ask about a couple of tradeoffs:

**Tool: question**

**Input:**
```json
{
  "questions": [
    {
      "question": "For item 21 (Timecode.SignalLevel type): The ltc package can't import signal (would create a circular dep). Options are: (A) keep string, add a numeric code field, (B) move SignalLevel type to ltc package, (C) leave as-is since it's mostly for display.",
      "header": "SignalLevel type",
      "options": [
        {
          "label": "Keep string, add code",
          "description": "Add SignalLevelCode int field alongside the string for programmatic use"
        },
        {
          "label": "Move type to ltc",
          "description": "Move SignalLevel enum from signal to ltc package to avoid circular dep"
        },
        {
          "label": "Leave as-is",
          "description": "SignalLevel as string is fine for display purposes"
        }
      ]
    },
    {
      "question": "For item 8 (dead code removal): The SyncDetector and FrameRateDetector were noted as 'reserved for future use'. Should I remove them completely or keep them?",
      "header": "Dead code handling",
      "options": [
        {
          "label": "Remove completely (Recommended)",
          "description": "Delete all unused code - it's in git history if needed later"
        },
        {
          "label": "Keep but mark unused",
          "description": "Add // Unused comments but keep the code for future reference"
        }
      ]
    },
    {
      "question": "For item 15 (parity validation): Should parity failures cause frames to be silently dropped, or should we add a callback/counter for diagnostic purposes?",
      "header": "Parity validation",
      "options": [
        {
          "label": "Drop + count (Recommended)",
          "description": "Silently drop invalid frames but track a dropped-frame counter for diagnostics"
        },
        {
          "label": "Drop silently",
          "description": "Just skip frames that fail parity validation"
        },
        {
          "label": "Log warning",
          "description": "Print a warning when parity fails, still drop the frame"
        }
      ]
    }
  ]
}
```

**Output:**
```
User has answered your questions: "For item 21 (Timecode.SignalLevel type): The ltc package can't import signal (would create a circular dep). Options are: (A) keep string, add a numeric code field, (B) move SignalLevel type to ltc package, (C) leave as-is since it's mostly for display."="Move type to ltc", "For item 8 (dead code removal): The SyncDetector and FrameRateDetector were noted as 'reserved for future use'. Should I remove them completely or keep them?"="Keep but mark unused", "For item 15 (parity validation): Should parity failures cause frames to be silently dropped, or should we add a callback/counter for diagnostic purposes?"="Drop + count (Recommended)". You can now continue with the user's answers in mind.
```

---

## Assistant (Plan · claude-opus-4-6 · 8.0s)

Good, clear direction. Let me now execute the full sweep. I'll work through each item systematically.

**Item 1: Fix audio format handling**

**Tool: edit**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/internal/audio/audio.go",
  "oldString": "import (\n\t\"encoding/binary\"\n\t\"fmt\"\n\t\"math\"\n\t\"unsafe\"\n\n\t\"github.com/gen2brain/malgo\"\n)",
  "newString": "import (\n\t\"encoding/binary\"\n\t\"fmt\"\n\t\"math\"\n\t\"unsafe\"\n\n\t\"github.com/gen2brain/malgo\"\n)\n\n// bytesPerSample returns the number of bytes per sample for a given format.\nfunc bytesPerSample(f FormatType) int {\n\tswitch f {\n\tcase FormatU8:\n\t\treturn 1\n\tcase FormatS16:\n\t\treturn 2\n\tcase FormatS24:\n\t\treturn 3\n\tcase FormatS32, FormatF32:\n\t\treturn 4\n\tdefault:\n\t\treturn 4\n\t}\n}\n\n// convertSample converts raw bytes in the given format to a float32 in [-1, 1].\nfunc convertSample(b []byte, f FormatType) float32 {\n\tswitch f {\n\tcase FormatU8:\n\t\tif len(b) < 1 {\n\t\t\treturn 0\n\t\t}\n\t\treturn (float32(b[0]) - 128.0) / 128.0\n\tcase FormatS16:\n\t\tif len(b) < 2 {\n\t\t\treturn 0\n\t\t}\n\t\tv := int16(binary.LittleEndian.Uint16(b))\n\t\treturn float32(v) / 32768.0\n\tcase FormatS24:\n\t\tif len(b) < 3 {\n\t\t\treturn 0\n\t\t}\n\t\tv := int32(b[0]) | int32(b[1])<<8 | int32(b[2])<<16\n\t\tif v&0x800000 != 0 {\n\t\t\tv |= ^0xFFFFFF\n\t\t}\n\t\treturn float32(v) / 8388608.0\n\tcase FormatS32:\n\t\tif len(b) < 4 {\n\t\t\treturn 0\n\t\t}\n\t\tv := int32(binary.LittleEndian.Uint32(b))\n\t\treturn float32(v) / 2147483648.0\n\tcase FormatF32:\n\t\treturn float32FromBytes(b)\n\tdefault:\n\t\treturn float32FromBytes(b)\n\t}\n}"
}
```

**Error:**
```
Error: The user has specified a rule which prevents you from using this specific tool call. Here are some of the relevant rules [{"permission":"*","pattern":"*","action":"allow"},{"permission":"edit","pattern":"*","action":"deny"},{"permission":"edit","pattern":".opencode/plans/*.md","action":"allow"},{"permission":"edit","pattern":"../.local/share/opencode/plans/*.md","action":"allow"}]
```

---

## Assistant (Plan · claude-opus-4-6 · 50.7s)

It seems I'm restricted to read-only mode - edit permissions are denied for all files except plan markdown files. I'm unable to make any code changes.

Would you like me to:
1. Write the full implementation plan to a plan file (`.opencode/plans/code-review.md`) so you can review and then lift the restriction?
2. Or do you need to change my permissions first so I can proceed with the actual code changes?

**Tool: question**

**Input:**
```json
{
  "questions": [
    {
      "question": "I'm currently in read-only/plan mode and cannot edit code files. How would you like to proceed?",
      "header": "Permission mode",
      "options": [
        {
          "label": "Write plan to file",
          "description": "I'll write the detailed plan to .opencode/plans/code-review.md, then you can enable edit mode"
        },
        {
          "label": "Enable edits now",
          "description": "You'll update permissions so I can start making code changes immediately"
        }
      ]
    }
  ]
}
```

**Output:**
```
User has answered your questions: "I'm currently in read-only/plan mode and cannot edit code files. How would you like to proceed?"="i will allow edits with write instructions in the next message, please hold onn". You can now continue with the user's answers in mind.
```

---

## Assistant (Plan · claude-opus-4-6 · 2.3s)

Understood, I'll wait for your next message to proceed with the implementation.

---

## User

could you write down this plann in multiple parts to a series of files named [number]-refactor-plan.md that we can give one by one to an agent such as yourself and allow us to orchestrate this refactor? numbering should be ints with two numbers in order of importance. There can be multiple tasks per file if those are dependent on one another and it would make more sense for the agent to implement them in one pass

---

## Assistant (Build · claude-opus-4-6 · 5.0s)



I'll create a series of numbered plan files that group dependent tasks together for efficient agent execution.

**Tool: bash**

**Input:**
```json
{
  "command": "mkdir -p .opencode/plans",
  "description": "Create plans directory"
}
```

---

## Assistant (Build · claude-opus-4-6 · 8.5s)

**Tool: todowrite**

**Input:**
```json
{
  "todos": [
    {
      "content": "Write plan 01 - Audio format handling + race protection (dependent)",
      "status": "in_progress",
      "priority": "high"
    },
    {
      "content": "Write plan 02 - UDP/OSC output fixes (3 dependent fixes)",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "Write plan 03 - Decoder config + frame rate option",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "Write plan 04 - Dead code removal",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "Write plan 05 - SignalLevel type migration to ltc package",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "Write plan 06 - Doc comments + exported identifier cleanup",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 07 - TerminalOutput refactor to io.Writer",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 08 - Parity validation integration",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 09 - Hot path allocations + string ops",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 10 - CLI flags for output/samplerate",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 11 - Test coverage for outputs",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 12 - Repo hygiene (binaries, gitignore, go.mod, empty dirs, test names)",
      "status": "pending",
      "priority": "medium"
    }
  ]
}
```

**Output:**
```
[
  {
    "content": "Write plan 01 - Audio format handling + race protection (dependent)",
    "status": "in_progress",
    "priority": "high"
  },
  {
    "content": "Write plan 02 - UDP/OSC output fixes (3 dependent fixes)",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "Write plan 03 - Decoder config + frame rate option",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "Write plan 04 - Dead code removal",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "Write plan 05 - SignalLevel type migration to ltc package",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "Write plan 06 - Doc comments + exported identifier cleanup",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 07 - TerminalOutput refactor to io.Writer",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 08 - Parity validation integration",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 09 - Hot path allocations + string ops",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 10 - CLI flags for output/samplerate",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 11 - Test coverage for outputs",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 12 - Repo hygiene (binaries, gitignore, go.mod, empty dirs, test names)",
    "status": "pending",
    "priority": "medium"
  }
]
```

---

## Assistant (Build · claude-opus-4-6 · 25.1s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/01-refactor-plan.md",
  "content": "# 01 - Fix Audio Format Handling and Data Race Protection\n\n## Priority: HIGH (correctness/safety)\n## Depends on: Nothing\n## Estimated effort: Medium\n\nThese two tasks are grouped because they both modify `internal/audio/audio.go` and its test file, and the race protection must account for the format conversion changes.\n\n---\n\n## Task A: Multi-format sample conversion\n\n### Problem\n\n`onDeviceData` in `internal/audio/audio.go:81-106` hardcodes 4 bytes per sample and always calls `float32FromBytes`. This is only correct for `FormatF32`. All other formats (`FormatS16`, `FormatS24`, `FormatS32`, `FormatU8`) defined in `internal/audio/types.go` will produce garbage or panic.\n\n### Changes required\n\n**File: `internal/audio/audio.go`**\n\n1. Add a `bytesPerSample(FormatType) int` function:\n   - `FormatU8` -> 1\n   - `FormatS16` -> 2\n   - `FormatS24` -> 3\n   - `FormatS32` -> 4\n   - `FormatF32` -> 4\n\n2. Add a `convertSample(b []byte, f FormatType) float32` function that returns a value in `[-1.0, 1.0]`:\n   - `FormatU8`: `(float32(b[0]) - 128.0) / 128.0`\n   - `FormatS16`: `float32(int16(binary.LittleEndian.Uint16(b))) / 32768.0`\n   - `FormatS24`: Sign-extend 3 bytes to `int32`, divide by `8388608.0`\n   - `FormatS32`: `float32(int32(binary.LittleEndian.Uint32(b))) / 2147483648.0`\n   - `FormatF32`: Use existing `float32FromBytes`\n\n3. Modify `onDeviceData` to use `bytesPerSample(a.config.Format)` for byte stride and `convertSample(b, a.config.Format)` instead of `float32FromBytes`.\n\n   Current code (line 86-103):\n   ```go\n   samples := make([]float32, framecount*uint32(a.config.Channels))\n   for i := uint32(0); i < framecount*uint32(a.config.Channels); i++ {\n       offset := i * 4\n       ...\n       b := pInputSamples[offset : offset+4]\n       samples[i] = float32FromBytes(b)\n   }\n   ```\n\n   Should become:\n   ```go\n   bps := uint32(bytesPerSample(a.config.Format))\n   sampleCount := framecount * uint32(a.config.Channels)\n   samples := make([]float32, sampleCount)\n   for i := uint32(0); i < sampleCount; i++ {\n       offset := i * bps\n       if offset+bps > uint32(len(pInputSamples)) {\n           // send error ...\n           break\n       }\n       samples[i] = convertSample(pInputSamples[offset:offset+bps], a.config.Format)\n   }\n   ```\n\n**File: `internal/audio/audio_test.go`**\n\n4. Add test cases for `convertSample` covering all five formats:\n   - `FormatU8`: `[]byte{0x80}` -> `0.0`, `[]byte{0xFF}` -> ~`0.992`, `[]byte{0x00}` -> `-1.0`\n   - `FormatS16`: `[]byte{0x00, 0x00}` -> `0.0`, `[]byte{0x00, 0x40}` -> `0.5`\n   - `FormatS24`: `[]byte{0x00, 0x00, 0x00}` -> `0.0`\n   - `FormatS32`: `[]byte{0x00, 0x00, 0x00, 0x00}` -> `0.0`\n   - `FormatF32`: existing tests already cover this via `float32FromBytes`\n\n---\n\n## Task B: Data race protection on AudioDevice fields\n\n### Problem\n\n`AudioDevice.running` is a plain `bool` written in `Start`/`Stop` (main goroutine) and read in `IsRunning` (any goroutine). `AudioDevice.onData` can be written via `OnData` while read by `onDeviceData` on the audio callback thread. These are data races that the race detector does not catch in tests because no test exercises concurrent paths through malgo callbacks.\n\n### Changes required\n\n**File: `internal/audio/audio.go`**\n\n1. Change `running bool` field to use `sync/atomic`:\n   ```go\n   import \"sync/atomic\"\n\n   type AudioDevice struct {\n       ...\n       running  atomic.Bool\n       onDataMu sync.RWMutex\n       ...\n   }\n   ```\n\n2. Update `Start`: `a.running.Store(true)`\n3. Update `Stop`: `a.running.Store(false)`\n4. Update `IsRunning`: `return a.running.Load()`\n5. Protect `onData` with `onDataMu`:\n   - In `OnData(callback)`: acquire write lock, set callback, release\n   - In `onDeviceData`: acquire read lock, check/call callback, release\n\n---\n\n## Verification\n\nAfter implementing both tasks:\n\n```bash\ngo test ./internal/audio/ -v -race\ngo vet ./internal/audio/\ngo build ./...\n```\n\nAll existing tests must continue to pass. New `convertSample` tests must pass.\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 5.3s)

**Tool: todowrite**

**Input:**
```json
{
  "todos": [
    {
      "content": "Write plan 01 - Audio format handling + race protection (dependent)",
      "status": "completed",
      "priority": "high"
    },
    {
      "content": "Write plan 02 - UDP/OSC output fixes (3 dependent fixes)",
      "status": "in_progress",
      "priority": "high"
    },
    {
      "content": "Write plan 03 - Decoder config + frame rate option",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "Write plan 04 - Dead code removal",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "Write plan 05 - SignalLevel type migration to ltc package",
      "status": "pending",
      "priority": "high"
    },
    {
      "content": "Write plan 06 - Doc comments + exported identifier cleanup",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 07 - TerminalOutput refactor to io.Writer",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 08 - Parity validation integration",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 09 - Hot path allocations + string ops",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 10 - CLI flags for output/samplerate",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 11 - Test coverage for outputs",
      "status": "pending",
      "priority": "medium"
    },
    {
      "content": "Write plan 12 - Repo hygiene (binaries, gitignore, go.mod, empty dirs, test names)",
      "status": "pending",
      "priority": "medium"
    }
  ]
}
```

**Output:**
```
[
  {
    "content": "Write plan 01 - Audio format handling + race protection (dependent)",
    "status": "completed",
    "priority": "high"
  },
  {
    "content": "Write plan 02 - UDP/OSC output fixes (3 dependent fixes)",
    "status": "in_progress",
    "priority": "high"
  },
  {
    "content": "Write plan 03 - Decoder config + frame rate option",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "Write plan 04 - Dead code removal",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "Write plan 05 - SignalLevel type migration to ltc package",
    "status": "pending",
    "priority": "high"
  },
  {
    "content": "Write plan 06 - Doc comments + exported identifier cleanup",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 07 - TerminalOutput refactor to io.Writer",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 08 - Parity validation integration",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 09 - Hot path allocations + string ops",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 10 - CLI flags for output/samplerate",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 11 - Test coverage for outputs",
    "status": "pending",
    "priority": "medium"
  },
  {
    "content": "Write plan 12 - Repo hygiene (binaries, gitignore, go.mod, empty dirs, test names)",
    "status": "pending",
    "priority": "medium"
  }
]
```

---

## Assistant (Build · claude-opus-4-6 · 32.9s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/02-refactor-plan.md",
  "content": "# 02 - Fix Network Output Protocols (UDP + OSC)\n\n## Priority: HIGH (correctness)\n## Depends on: Nothing\n## Estimated effort: Medium\n\nThese three fixes are grouped because they all modify the network output layer and share the same test infrastructure (local UDP listeners).\n\n---\n\n## Task A: Fix UDP binary frame rate truncation\n\n### Problem\n\n`internal/output/udp.go:67`:\n```go\nbuf[5] = byte(tc.FrameRate)\n```\n\n`tc.FrameRate` is `float64`. `byte(29.97)` truncates to `29`, losing the critical distinction between 29.97fps (drop-frame NTSC) and 30fps.\n\n### Changes required\n\n**File: `internal/output/udp.go`**\n\n1. Add a `frameRateToByte` helper function:\n   ```go\n   // frameRateToByte encodes a frame rate as a single byte identifier.\n   func frameRateToByte(fps float64) byte {\n       switch {\n       case fps < 24.5:\n           return 0 // 24 fps\n       case fps < 27.0:\n           return 1 // 25 fps\n       case fps < 29.5:\n           return 2 // 29.97 fps\n       default:\n           return 3 // 30 fps\n       }\n   }\n   ```\n\n2. Replace `buf[5] = byte(tc.FrameRate)` with `buf[5] = frameRateToByte(tc.FrameRate)`.\n\n3. Add a comment documenting the binary protocol format:\n   ```go\n   // Binary payload format (8 bytes):\n   //   [0] hours   [1] minutes   [2] seconds   [3] frames\n   //   [4] flags (bit0=drop-frame, bit1=color-frame)\n   //   [5] frame rate code (0=24, 1=25, 2=29.97, 3=30)\n   //   [6-7] reserved\n   ```\n\n---\n\n## Task B: Fix UDP \"JSON\" format to actually send JSON\n\n### Problem\n\n`internal/output/udp.go:75-81` (`writeJSON` method):\n```go\nfunc (u *UDPOutput) writeJSON(tc ltc.Timecode) error {\n    data := []byte(tc.String() + \"\\n\")\n    ...\n}\n```\n\nThis sends plain text like `\"10:30:45:12\\n\"`, not JSON. The method name and format option are misleading.\n\n### Changes required\n\n**File: `internal/output/udp.go`**\n\n1. Add `\"encoding/json\"` and `\"time\"` to imports.\n\n2. Add an unexported struct for JSON serialization (or reuse pattern from `json.go`):\n   ```go\n   type udpTimecodeJSON struct {\n       Timecode  string  `json:\"timecode\"`\n       Hours     int     `json:\"hours\"`\n       Minutes   int     `json:\"minutes\"`\n       Seconds   int     `json:\"seconds\"`\n       Frames    int     `json:\"frames\"`\n       DropFrame bool    `json:\"dropFrame\"`\n       FrameRate float64 `json:\"frameRate\"`\n       Timestamp string  `json:\"timestamp\"`\n   }\n   ```\n\n3. Replace the `writeJSON` body:\n   ```go\n   func (u *UDPOutput) writeJSON(tc ltc.Timecode) error {\n       payload := udpTimecodeJSON{\n           Timecode:  tc.String(),\n           Hours:     tc.Hours,\n           Minutes:   tc.Minutes,\n           Seconds:   tc.Seconds,\n           Frames:    tc.Frames,\n           DropFrame: tc.DropFrame,\n           FrameRate: tc.FrameRate,\n           Timestamp: time.Now().UTC().Format(time.RFC3339),\n       }\n       data, err := json.Marshal(payload)\n       if err != nil {\n           return fmt.Errorf(\"failed to marshal UDP JSON: %w\", err)\n       }\n       if _, err := u.conn.Write(data); err != nil {\n           return fmt.Errorf(\"failed to write UDP JSON payload: %w\", err)\n       }\n       return nil\n   }\n   ```\n\n---\n\n## Task C: Fix OSC protocol encoding\n\n### Problem\n\n`internal/output/osc.go:56-64` sends a plain text string:\n```go\noscMessage := fmt.Sprintf(\"%s %d %d %d %d %d %.2f\", ...)\n```\n\nReal OSC uses a binary encoding per the OSC 1.0 specification. Any standards-compliant OSC receiver will reject this.\n\n### Changes required\n\n**File: `internal/output/osc.go`**\n\n1. Add `\"encoding/binary\"` and `\"bytes\"` to imports.\n\n2. Add an `encodeOSCMessage` helper that builds a proper OSC 1.0 binary packet:\n   ```go\n   // encodeOSCMessage builds a binary OSC 1.0 message.\n   // Address pattern is null-terminated and padded to 4-byte boundary.\n   // Type tag string describes argument types.\n   // Arguments are big-endian, 4-byte aligned.\n   func encodeOSCMessage(address string, hours, minutes, seconds, frames, dropFrame int, frameRate float32) []byte {\n       var buf bytes.Buffer\n\n       // Address pattern (null-terminated, padded to 4 bytes)\n       buf.WriteString(address)\n       buf.WriteByte(0)\n       for buf.Len()%4 != 0 {\n           buf.WriteByte(0)\n       }\n\n       // Type tag string: ,iiiiiif followed by null + padding\n       buf.WriteString(\",iiiiif\")\n       buf.WriteByte(0)\n       // Already 8 bytes (,iiiiif\\0), which is 4-byte aligned\n\n       // Arguments (big-endian int32 and float32)\n       binary.Write(&buf, binary.BigEndian, int32(hours))\n       binary.Write(&buf, binary.BigEndian, int32(minutes))\n       binary.Write(&buf, binary.BigEndian, int32(seconds))\n       binary.Write(&buf, binary.BigEndian, int32(frames))\n       binary.Write(&buf, binary.BigEndian, int32(dropFrame))\n       binary.Write(&buf, binary.BigEndian, frameRate)\n\n       return buf.Bytes()\n   }\n   ```\n\n3. Replace the `Write` method body to use `encodeOSCMessage`:\n   ```go\n   func (o *OSCOutput) Write(tc ltc.Timecode) error {\n       if o.conn == nil {\n           return fmt.Errorf(\"OSC output is not initialized\")\n       }\n       oscAddr := o.config.Address\n       if oscAddr == \"\" {\n           oscAddr = \"/timecode\"\n       }\n\n       dropFrame := 0\n       if tc.DropFrame {\n           dropFrame = 1\n       }\n\n       msg := encodeOSCMessage(oscAddr, tc.Hours, tc.Minutes, tc.Seconds, tc.Frames, dropFrame, float32(tc.FrameRate))\n       if _, err := o.conn.Write(msg); err != nil {\n           return fmt.Errorf(\"failed to write OSC message: %w\", err)\n       }\n       return nil\n   }\n   ```\n\n---\n\n## Tests\n\n**File: `internal/output/output_test.go`** (add new tests)\n\nAdd the following tests that use local UDP listeners:\n\n1. `TestUDPOutput_WriteBinary` - Create a local UDP listener, send a timecode via `NewUDPOutput` with `Format: \"binary\"`, receive the 8-byte packet, verify all fields including the frame rate byte encoding.\n\n2. `TestUDPOutput_WriteJSON` - Same setup with default format, verify the received data is valid JSON and contains expected fields.\n\n3. `TestOSCOutput_Write` - Create a local UDP listener, send via `NewOSCOutput`, receive the packet, verify:\n   - Address pattern starts with `/timecode\\0` and is 4-byte aligned\n   - Type tag is `,iiiiif\\0`\n   - Arguments decode correctly as big-endian int32/float32\n\n4. `TestFrameRateToByte` - Unit test the `frameRateToByte` helper for 24, 25, 29.97, 30.\n\n---\n\n## Verification\n\n```bash\ngo test ./internal/output/ -v -race\ngo vet ./internal/output/\ngo build ./...\n```\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 21.1s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/03-refactor-plan.md",
  "content": "# 03 - Add Frame Rate Configuration Option\n\n## Priority: HIGH (correctness)\n## Depends on: Nothing\n## Estimated effort: Small\n\n---\n\n## Problem\n\nFrame rate detection in `internal/parser/parser.go:66-82` uses a fragile heuristic based on `maxFramesObserved`. This causes:\n- The first frames decoded always get `FrameRate24` (unless drop-frame flag is set)\n- Incorrect frame rates for several seconds until enough frames are observed\n- No way for users who know their frame rate to configure it\n\nThere is also a duplicated `closestFrameRate` function: `internal/tracker/transition.go:90-104` and `internal/tracker/framerate.go:58-71` (nearly identical `findClosestFrameRate`). This plan also consolidates them.\n\n---\n\n## Changes required\n\n### 1. Add `FrameRate` to `DecoderConfig`\n\n**File: `internal/decoder/decoder.go`**\n\nAdd a `FrameRate` field to `DecoderConfig`:\n```go\ntype DecoderConfig struct {\n    SampleRate int\n    FrameRate  float64 // If non-zero, use this rate instead of auto-detection.\n    OnTimecode func(ltc.Timecode)\n}\n```\n\nIn `NewDecoder`, use the configured frame rate if provided:\n```go\nfunc NewDecoder(cfg DecoderConfig) *Decoder {\n    fps := ltc.FrameRate30\n    if cfg.FrameRate > 0 {\n        fps = cfg.FrameRate\n    }\n    return &Decoder{\n        sampleRate:      cfg.SampleRate,\n        configFrameRate: cfg.FrameRate, // store for parser use\n        ...\n    }\n}\n```\n\nAdd `configFrameRate float64` field to the `Decoder` struct.\n\nWhen a frame is parsed (around line 102), if `configFrameRate > 0`, override the parser's auto-detected rate:\n```go\ntc := d.frameParser.Parse(frame.Bits)\nif tc.Valid {\n    if d.configFrameRate > 0 {\n        tc.FrameRate = d.configFrameRate\n    }\n    ...\n}\n```\n\n### 2. Update the public API\n\n**File: `goltclib.go`**\n\nNo changes needed since `DecoderConfig` is a type alias - the new field is automatically exposed.\n\n### 3. Deduplicate closestFrameRate\n\n**File: `internal/tracker/transition.go`**\n\nThe `closestFrameRate` function (lines 90-104) is nearly identical to `findClosestFrameRate` in `internal/tracker/framerate.go:58-71`.\n\nRemove `closestFrameRate` from `transition.go` and replace any call to it with `findClosestFrameRate` from `framerate.go`. Both are in the same package so this is a straightforward rename.\n\nNote: If `closestFrameRate` is only called within `transition.go` (it is -- `DetectFrameRate` was disabled), and `DetectFrameRate` returns early (line 87: `return t.frameRate`), then `closestFrameRate` is actually dead code. Remove it.\n\n### 4. Update CLI to accept frame rate flag\n\n**File: `cmd/goltclib/main.go`**\n\nAdd a `-fps` flag:\n```go\nfpsFlag := flag.Float64(\"fps\", 0, \"Expected frame rate (24, 25, 29.97, 30). 0 for auto-detect\")\n```\n\nPass it through to the decoder config:\n```go\nd := decoder.NewDecoder(decoder.DecoderConfig{\n    SampleRate: sampleRate,\n    FrameRate:  *fpsFlag,\n    OnTimecode: func(tc ltc.Timecode) { ... },\n})\n```\n\n### 5. Add tests\n\n**File: `internal/decoder/decoder_test.go`**\n\nAdd `TestDecoderConfiguredFrameRate`:\n```go\nfunc TestDecoderConfiguredFrameRate(t *testing.T) {\n    d := NewDecoder(DecoderConfig{\n        SampleRate: 48000,\n        FrameRate:  ltc.FrameRate25,\n    })\n    if d.configFrameRate != ltc.FrameRate25 {\n        t.Errorf(\"expected configured frame rate 25, got %f\", d.configFrameRate)\n    }\n}\n```\n\n---\n\n## Verification\n\n```bash\ngo test ./... -v -race\ngo vet ./...\ngo build ./...\n```\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 23.2s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/04-refactor-plan.md",
  "content": "# 04 - Dead Code Removal\n\n## Priority: HIGH (cleanup)\n## Depends on: 03 (closestFrameRate dedup happens there)\n## Estimated effort: Small\n\n---\n\n## Problem\n\nSeveral types, functions, and even entire files are defined but never used in the production code path. They add maintenance burden, confuse readers, and inflate the API surface.\n\nPer user preference: keep unused code but clearly mark it as unused with comments rather than deleting it. Exception: remove truly dead references like `ErrNoSync` that serve no future purpose.\n\n---\n\n## Changes required\n\n### 1. Mark `internal/decoder/confidence.go` as unused\n\n`ConfidenceMetrics`, `CalculateConfidence`, and all helper functions in this file are never called from the decoder pipeline. The decoder computes its own confidence from `BitEvent.Confidence` values in `decoder.go:88-94`.\n\n**File: `internal/decoder/confidence.go`**\n\nAdd a file-level comment at the top:\n```go\n// confidence.go provides bit-level confidence scoring for decoded frames.\n//\n// NOTE: This module is not currently integrated into the decoder pipeline.\n// The decoder uses per-bit confidence from BitEvent instead. This code is\n// retained for potential future use in advanced signal quality reporting.\n```\n\n### 2. Mark `internal/aligner/sync.go` as unused\n\n`SyncDetector` is explicitly documented as \"not integrated into FrameAligner\" but the comment is only on the struct. Make it more visible.\n\n**File: `internal/aligner/sync.go`**\n\nThe existing comment on the struct is good. Add a file-level comment:\n```go\n// sync.go provides confidence-based sync word detection.\n//\n// NOTE: This module is not currently integrated into the decoder pipeline.\n// FrameAligner uses direct pattern matching for better performance.\n// Retained for future use where confidence-weighted sync detection is needed.\n```\n\n### 3. Mark `internal/tracker/framerate.go` as unused\n\n`FrameRateDetector` is never instantiated in production code. The decoder relies on `parser.FrameParser` for frame rate detection.\n\n**File: `internal/tracker/framerate.go`**\n\nAdd a file-level comment:\n```go\n// framerate.go provides sample-timing-based frame rate detection.\n//\n// NOTE: FrameRateDetector is not currently used in the decoder pipeline.\n// Frame rate is determined by the parser based on frame number observation\n// and the optional FrameRate config field. Retained for potential future\n// use in adaptive bit clock tuning.\n```\n\n### 4. Remove `ErrNoSync`\n\n**File: `internal/decoder/decoder.go`**\n\nRemove the following line (line 14):\n```go\nvar ErrNoSync = errors.New(\"no sync word found\")\n```\n\nAlso remove the `\"errors\"` import if it becomes unused after this removal (it will, since nothing else in the file uses `errors`).\n\n### 5. Mark `BGFFlags` and `parseBGFFlags` as unused\n\n**File: `internal/parser/flags.go`**\n\nAdd comments marking these as unused:\n```go\n// BGFFlags contains the three Binary Group Flag bits.\n//\n// NOTE: BGF flag parsing is defined per SMPTE 12M but not currently\n// used in the decoder pipeline. Retained for future TV standard support.\ntype BGFFlags struct { ... }\n```\n\nSame for `parseBGFFlags`:\n```go\n// parseBGFFlags extracts BGF bits based on the configured TV standard.\n//\n// NOTE: Not currently called. Retained for future TV standard support.\nfunc (p *FrameParser) parseBGFFlags(frame []int) BGFFlags { ... }\n```\n\n### 6. Mark `internal/output/status.go` types as unused in pipeline\n\n**File: `internal/output/status.go`**\n\nAdd a file-level comment:\n```go\n// status.go provides signal and output state types for display integration.\n//\n// NOTE: OutputState and SignalIndicator are not currently used by the decoder\n// or CLI. Retained for future GUI or dashboard integration.\n```\n\n### 7. Remove empty `internal/network/` directory\n\n```bash\nrm -rf internal/network/\n```\n\nThis directory contains no files and serves no purpose.\n\n---\n\n## Verification\n\n```bash\ngo build ./...\ngo test ./... -v -race\ngo vet ./...\n```\n\nEnsure the `errors` import is removed from `decoder.go` if no longer needed.\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 28.5s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/05-refactor-plan.md",
  "content": "# 05 - Move SignalLevel Type to ltc Package\n\n## Priority: HIGH (design consistency)\n## Depends on: Nothing\n## Estimated effort: Medium\n\n---\n\n## Problem\n\n`Timecode.SignalLevel` is a `string` (`internal/ltc/timecode.go:28`), but there's a proper `SignalLevel` enum in `internal/signal/quality.go:14`. The decoder converts enum to string via `quality.String()` in `decoder.go:106`. This means consumers of `Timecode` cannot programmatically compare signal levels.\n\n`Timecode.DBFS` is `float64` but all signal functions use `float32` -- minor inconsistency.\n\nThe `ltc` package cannot import `signal` (would create circular dependency), so the `SignalLevel` type must move to `ltc` if we want it in `Timecode`.\n\n---\n\n## Changes required\n\n### 1. Define SignalLevel in the ltc package\n\n**File: `internal/ltc/timecode.go`**\n\nAdd the `SignalLevel` type and constants:\n```go\n// SignalLevel categorizes signal strength.\ntype SignalLevel int\n\nconst (\n    // SignalLevelNone indicates no usable signal.\n    SignalLevelNone SignalLevel = iota\n    // SignalLevelWeak indicates a weak signal.\n    SignalLevelWeak\n    // SignalLevelGood indicates a strong signal.\n    SignalLevelGood\n    // SignalLevelClipping indicates a clipping signal.\n    SignalLevelClipping\n)\n```\n\nChange the `Timecode` struct:\n```go\ntype Timecode struct {\n    Hours         int\n    Minutes       int\n    Seconds       int\n    Frames        int\n    DropFrame     bool\n    ColorFrame    bool\n    FrameRate     float64\n    UserBits      [8]byte\n    Valid         bool\n    DBFS          float32       // Changed from float64 for consistency\n    SignalLevel   SignalLevel   // Changed from string to enum\n    BitConfidence float64\n    Reverse       bool\n}\n```\n\n### 2. Update signal package to use ltc.SignalLevel\n\n**File: `internal/signal/quality.go`**\n\nRemove the `SignalLevel` type definition and constants. Replace with imports from `ltc`:\n```go\nimport \"goltclib/internal/ltc\"\n```\n\nReplace all references:\n- `SignalLevel` -> `ltc.SignalLevel`\n- `SignalLevelNone` -> `ltc.SignalLevelNone`\n- `SignalLevelWeak` -> `ltc.SignalLevelWeak`\n- `SignalLevelGood` -> `ltc.SignalLevelGood`\n- `SignalLevelClipping` -> `ltc.SignalLevelClipping`\n\nUpdate the `SignalQuality` struct:\n```go\ntype SignalQuality struct {\n    PeakAmplitude float32\n    RMSAmplitude  float32\n    DBFS          float32\n    IsClipping    bool\n    IsValid       bool\n    Level         ltc.SignalLevel\n}\n```\n\nUpdate `classifySignalLevel`, `LevelShortString`, `LevelBar`, and `String()` to use `ltc.SignalLevel`.\n\n### 3. Update signal/processor.go if needed\n\nNo changes needed - `SignalProcessor` doesn't use `SignalLevel`.\n\n### 4. Update signal/signal_test.go\n\n**File: `internal/signal/signal_test.go`**\n\nAdd import for `goltclib/internal/ltc`. Replace:\n- `SignalLevelGood` -> `ltc.SignalLevelGood`\n- `SignalLevelClipping` -> `ltc.SignalLevelClipping`\n\n### 5. Update output/status.go\n\n**File: `internal/output/status.go`**\n\nChange `SignalIndicator.Status` from `signal.SignalLevel` to `ltc.SignalLevel`:\n```go\ntype SignalIndicator struct {\n    Level  float32\n    Status ltc.SignalLevel\n}\n```\n\nUpdate imports: replace `goltclib/internal/signal` with `goltclib/internal/ltc` if `signal` is no longer needed (it is still needed for `LevelBar` and `LevelShortString` calls). Keep both imports.\n\n### 6. Update output/output_test.go\n\n**File: `internal/output/output_test.go`**\n\nReplace `signal.SignalLevelNone`, etc. with `ltc.SignalLevelNone`, etc. Update imports accordingly.\n\n### 7. Update decoder to use the new types\n\n**File: `internal/decoder/decoder.go`**\n\nChange:\n- `lastDBFS float64` -> `lastDBFS float32`\n- `lastLevel string` -> `lastLevel ltc.SignalLevel`\n\nIn `ProcessSamples`:\n```go\nd.lastDBFS = quality.DBFS           // was: float64(quality.DBFS)\nd.lastLevel = quality.Level          // was: quality.String()\n```\n\nWhen setting timecode fields:\n```go\ntc.DBFS = d.lastDBFS                // was: d.lastDBFS (now both float32)\ntc.SignalLevel = d.lastLevel         // was: d.lastLevel (now both ltc.SignalLevel)\n```\n\n### 8. Update terminal output display\n\n**File: `internal/output/terminal.go`**\n\nThe terminal display at line 76 currently does:\n```go\nfmt.Printf(\"Signal:    %s (%.1f dBFS)\\n\", tc.SignalLevel, tc.DBFS)\n```\n\nSince `tc.SignalLevel` is now an `int` enum, use the `LevelShortString` function:\n```go\nfmt.Fprintf(t.writer, \"Signal:    %s (%.1f dBFS)\\n\", signal.LevelShortString(tc.SignalLevel), tc.DBFS)\n```\n\nThis requires adding `goltclib/internal/signal` to the imports of `terminal.go`.\n\n### 9. Update public API\n\n**File: `goltclib.go`**\n\nExport the new `SignalLevel` type and constants:\n```go\n// SignalLevel categorizes signal strength.\ntype SignalLevel = ltc.SignalLevel\n\nconst (\n    SignalLevelNone     = ltc.SignalLevelNone\n    SignalLevelWeak     = ltc.SignalLevelWeak\n    SignalLevelGood     = ltc.SignalLevelGood\n    SignalLevelClipping = ltc.SignalLevelClipping\n)\n```\n\n---\n\n## Verification\n\n```bash\ngo build ./...\ngo test ./... -v -race\ngo vet ./...\n```\n\nPay special attention to:\n- No circular imports between `ltc` and `signal`\n- All test assertions updated for `ltc.SignalLevel*` constants\n- Terminal output still compiles (needs signal import for `LevelShortString`)\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 17.0s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/06-refactor-plan.md",
  "content": "# 06 - Add Documentation Comments to All Exported Identifiers\n\n## Priority: MEDIUM (code quality)\n## Depends on: 04 (dead code marking), 05 (SignalLevel migration)\n## Estimated effort: Small\n\n---\n\n## Problem\n\nPer the project's AGENTS.md guidelines: \"Exported identifiers must have documentation comments\" and \"Start comments with the name of the thing being described.\" Several exported types, methods, and functions are missing doc comments.\n\n---\n\n## Changes required\n\n### `internal/aligner/aligner.go`\n\n1. **Line 15** - `FrameAligner` struct: Add doc comment\n   ```go\n   // FrameAligner buffers incoming bits and extracts aligned 80-bit LTC frames\n   // by detecting forward and reverse sync words.\n   type FrameAligner struct {\n   ```\n\n2. **Line 49** - `ProcessBits` method: Add doc comment\n   ```go\n   // ProcessBits appends bits to the internal buffer and returns any complete\n   // aligned frames found. Handles both forward and reverse sync detection.\n   func (f *FrameAligner) ProcessBits(bits []int) []AlignedFrame {\n   ```\n\n3. **Line 132** - `FindReverseSync` method: Add doc comment\n   ```go\n   // FindReverseSync locates the reverse sync word within a bit stream.\n   func (f *FrameAligner) FindReverseSync(bits []int) (int, bool) {\n   ```\n\n4. **Line 166** - `IsAligned` method: Add doc comment\n   ```go\n   // IsAligned reports whether the aligner has successfully found a frame.\n   func (f *FrameAligner) IsAligned() bool {\n   ```\n\n### `internal/aligner/sync.go`\n\n5. **Line 73** - `FindPartialSync` method: Add doc comment\n   ```go\n   // FindPartialSync searches for the best approximate sync word match\n   // and returns the corresponding 80-bit frame if confidence exceeds 50%.\n   func (s *SyncDetector) FindPartialSync(bits []int) []int {\n   ```\n\n6. **Line 105** - `Confidence` method: Add doc comment\n   ```go\n   // Confidence returns the confidence score from the last sync detection.\n   func (s *SyncDetector) Confidence() float64 {\n   ```\n\n### `internal/signal/processor.go`\n\n7. **Line 63** - `SetThresholds` method: Add doc comment\n   ```go\n   // SetThresholds updates the positive and negative detection thresholds.\n   func (s *SignalProcessor) SetThresholds(positive, negative float32) {\n   ```\n\n### `internal/signal/quality.go`\n\n8. **Line 70** - `SignalQuality.String()` method: Add doc comment\n   ```go\n   // String returns a human-readable description of the signal quality level.\n   func (q SignalQuality) String() string {\n   ```\n\n### `internal/tracker/transition.go`\n\n9. **Line 106** - `GetSpeed` method: Add doc comment\n   ```go\n   // GetSpeed computes the playback speed ratio from observed transition spacing.\n   func (t *TransitionTracker) GetSpeed() SpeedInfo {\n   ```\n\n### `internal/tracker/framerate.go`\n\n10. **Line 73** - `FrameRateDetector.Reset` method: Add doc comment\n    ```go\n    // Reset clears the frame rate detection history.\n    func (frd *FrameRateDetector) Reset() {\n    ```\n\n---\n\n## Verification\n\n```bash\ngo vet ./...\ngo build ./...\ngo test ./... -race\n```\n\nOptionally, if `golint` or `staticcheck` is available:\n```bash\nstaticcheck ./...\n```\n\nAll exported identifiers should now have documentation comments that begin with the identifier name.\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 23.0s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/07-refactor-plan.md",
  "content": "# 07 - Refactor TerminalOutput to Accept io.Writer\n\n## Priority: MEDIUM (testability/design)\n## Depends on: 05 (SignalLevel migration, since terminal.go displays signal level)\n## Estimated effort: Small\n\n---\n\n## Problem\n\n`TerminalOutput` in `internal/output/terminal.go` writes directly to stdout using `fmt.Printf` and bare `fmt.Print`. This makes it:\n- Untestable (no way to capture output)\n- Coupled to stdout (can't redirect to a file or buffer)\n- The `Write` method always returns `nil`, swallowing any write errors\n\nThe `clearScreen()` and `moveCursor()` helper functions also print directly to stdout.\n\n---\n\n## Changes required\n\n**File: `internal/output/terminal.go`**\n\n### 1. Add `io.Writer` field to struct\n\n```go\nimport (\n    \"fmt\"\n    \"io\"\n    \"os\"\n    \"goltclib/internal/ltc\"\n    \"time\"\n)\n\ntype TerminalOutput struct {\n    writer         io.Writer\n    updateInterval time.Duration\n    useANSI        bool\n    lastUpdate     time.Time\n    frameCount     int\n    fps            float64\n}\n```\n\n### 2. Update constructor\n\n```go\n// NewTerminalOutput creates a TerminalOutput that writes to stdout with ANSI rendering.\nfunc NewTerminalOutput() *TerminalOutput {\n    return &TerminalOutput{\n        writer:  os.Stdout,\n        useANSI: true,\n    }\n}\n\n// NewTerminalOutputWriter creates a TerminalOutput that writes to the provided writer.\nfunc NewTerminalOutputWriter(w io.Writer) *TerminalOutput {\n    return &TerminalOutput{\n        writer:  w,\n        useANSI: true,\n    }\n}\n```\n\n### 3. Replace all `fmt.Printf`/`fmt.Print`/`fmt.Println` with `fmt.Fprintf`\n\nIn `renderANSI`:\n```go\nfunc (t *TerminalOutput) renderANSI(tc ltc.Timecode) {\n    t.updateFPS()\n\n    fmt.Fprint(t.writer, ANSIClear)\n    fmt.Fprintf(t.writer, \"\\033[%d;%dH\", 1, 1)\n\n    fmt.Fprintf(t.writer, \"%sSMPTE LTC Decoder%s\\n\\n\", ANSIBold+ANSIGreen, ANSINormal)\n\n    if tc.Valid {\n        fmt.Fprintf(t.writer, \"%s%s%s%s\\n\\n\",\n            ANSIBold+ANSIGreen,\n            \"Timecode:  \",\n            tc.String(),\n            ANSINormal)\n        // ... etc, all fmt.Printf -> fmt.Fprintf(t.writer, ...)\n    }\n}\n```\n\nIn `renderPlain`:\n```go\nfunc (t *TerminalOutput) renderPlain(tc ltc.Timecode) {\n    if tc.Valid {\n        fmt.Fprintln(t.writer, tc.String())\n    } else {\n        fmt.Fprintln(t.writer, \"--:--:--:--\")\n    }\n}\n```\n\nIn `Close`:\n```go\nfunc (t *TerminalOutput) Close() error {\n    if t.useANSI {\n        fmt.Fprint(t.writer, ANSICursorOn)\n    }\n    return nil\n}\n```\n\n### 4. Remove standalone `clearScreen()` and `moveCursor()` functions\n\nThese are only called from `renderANSI` and can be inlined as `fmt.Fprint(t.writer, ANSIClear)` and `fmt.Fprintf(t.writer, \"\\033[%d;%dH\", row, col)`.\n\n### 5. Add test\n\n**File: `internal/output/output_test.go`**\n\n```go\nfunc TestTerminalOutput_WriteValid(t *testing.T) {\n    var buf bytes.Buffer\n    out := NewTerminalOutputWriter(&buf)\n\n    tc := ltc.Timecode{\n        Hours:     1,\n        Minutes:   2,\n        Seconds:   3,\n        Frames:    4,\n        FrameRate: ltc.FrameRate30,\n        Valid:     true,\n    }\n\n    if err := out.Write(tc); err != nil {\n        t.Fatalf(\"unexpected error: %v\", err)\n    }\n\n    output := buf.String()\n    if !strings.Contains(output, \"01:02:03:04\") {\n        t.Errorf(\"expected timecode in output, got: %s\", output)\n    }\n    if !strings.Contains(output, \"SMPTE LTC Decoder\") {\n        t.Errorf(\"expected header in output, got: %s\", output)\n    }\n}\n\nfunc TestTerminalOutput_WritePlain(t *testing.T) {\n    var buf bytes.Buffer\n    out := NewTerminalOutputWriter(&buf)\n    out.useANSI = false\n\n    tc := ltc.Timecode{\n        Hours: 1, Minutes: 2, Seconds: 3, Frames: 4,\n        Valid: true,\n    }\n\n    out.Write(tc)\n    if !strings.Contains(buf.String(), \"01:02:03:04\") {\n        t.Errorf(\"expected plain timecode, got: %s\", buf.String())\n    }\n}\n\nfunc TestTerminalOutput_WriteNoSync(t *testing.T) {\n    var buf bytes.Buffer\n    out := NewTerminalOutputWriter(&buf)\n\n    tc := ltc.Timecode{Valid: false}\n    out.Write(tc)\n\n    if !strings.Contains(buf.String(), \"NO SYNC\") {\n        t.Errorf(\"expected NO SYNC in output, got: %s\", buf.String())\n    }\n}\n```\n\nAdd `\"strings\"` to the test file imports.\n\n---\n\n## Verification\n\n```bash\ngo test ./internal/output/ -v -race\ngo vet ./internal/output/\ngo build ./...\n```\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 27.3s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/08-refactor-plan.md",
  "content": "# 08 - Integrate Parity Validation into Decoder Pipeline\n\n## Priority: MEDIUM (correctness)\n## Depends on: Nothing\n## Estimated effort: Small\n\n---\n\n## Problem\n\n`ParityValidator` exists in `internal/aligner/parity.go` with full validation logic (frame length, sync word, even parity), but it is never used in the decoder pipeline. Invalid frames that fail parity checks are passed through to the parser and may produce incorrect timecodes.\n\nAdditionally, `ParityValidator.checkEnabled` is set to `true` by default but never consulted by any validation method -- `ValidateFrame` unconditionally checks parity.\n\n---\n\n## Changes required\n\n### 1. Fix `checkEnabled` in ParityValidator\n\n**File: `internal/aligner/parity.go`**\n\nUpdate `ValidateFrame` to respect `checkEnabled`:\n```go\nfunc (p *ParityValidator) ValidateFrame(frame []int) bool {\n    if !p.ValidateFrameLength(frame) {\n        return false\n    }\n    if !p.HasValidSync(frame) {\n        return false\n    }\n    if p.checkEnabled {\n        return p.ValidateParity(frame)\n    }\n    return true\n}\n```\n\n### 2. Add ParityValidator and drop counter to Decoder\n\n**File: `internal/decoder/decoder.go`**\n\nAdd fields to the `Decoder` struct:\n```go\ntype Decoder struct {\n    ...\n    parity        *aligner.ParityValidator\n    droppedFrames uint64\n}\n```\n\nInitialize in `NewDecoder`:\n```go\nfunc NewDecoder(cfg DecoderConfig) *Decoder {\n    ...\n    return &Decoder{\n        ...\n        parity: aligner.NewParityValidator(),\n    }\n}\n```\n\n### 3. Validate frames before parsing\n\n**File: `internal/decoder/decoder.go`**\n\nIn `ProcessSamples`, after frame alignment and before parsing (around line 101-102), add parity validation:\n\n```go\nfor _, frame := range frames {\n    // Validate frame integrity before parsing\n    if !d.parity.ValidateFrame(frame.Bits) {\n        d.droppedFrames++\n        continue\n    }\n\n    tc := d.frameParser.Parse(frame.Bits)\n    ...\n}\n```\n\nNote: For reverse frames, the bits have already been reversed by `FrameAligner.ProcessBits`, so the sync word should be in the correct (forward) position. The parity check should work on reversed frames as-is.\n\n### 4. Expose dropped frame count\n\n**File: `internal/decoder/decoder.go`**\n\nAdd a method to read the dropped frame count:\n```go\n// DroppedFrames returns the number of frames dropped due to validation failures.\nfunc (d *Decoder) DroppedFrames() uint64 {\n    d.stateMu.RLock()\n    defer d.stateMu.RUnlock()\n    return d.droppedFrames\n}\n```\n\nNote: `droppedFrames` is incremented while `processMu` is held, and read under `stateMu`. Since `processMu` serializes all writes and the counter is only read for diagnostics, this is safe.\n\n### 5. Add test\n\n**File: `internal/decoder/decoder_test.go`**\n\n```go\nfunc TestDecoderDropsInvalidParityFrames(t *testing.T) {\n    decoded := false\n    d := NewDecoder(DecoderConfig{\n        SampleRate: 48000,\n        OnTimecode: func(tc ltc.Timecode) {\n            decoded = true\n        },\n    })\n\n    // Generate valid LTC audio\n    tc := ltc.Timecode{\n        Hours: 1, Minutes: 2, Seconds: 3, Frames: 4,\n        FrameRate: ltc.FrameRate30,\n    }\n    bits := GenerateLTCFrameBits(tc)\n\n    // Repeat to allow clock sync\n    allBits := make([]int, 0)\n    for i := 0; i < 5; i++ {\n        allBits = append(allBits, bits...)\n    }\n\n    audio := GenerateLTCAudio(allBits, 48000, ltc.FrameRate30)\n\n    chunkSize := 1024\n    for i := 0; i < len(audio); i += chunkSize {\n        end := i + chunkSize\n        if end > len(audio) {\n            end = len(audio)\n        }\n        d.ProcessSamples(audio[i:end])\n    }\n\n    // Should have successfully decoded\n    if !decoded {\n        t.Fatal(\"expected at least one frame to be decoded\")\n    }\n\n    // DroppedFrames should be zero for valid input\n    // (may be non-zero if early partial frames fail, which is acceptable)\n}\n```\n\n### 6. Update aligner tests for checkEnabled\n\n**File: `internal/aligner/aligner_test.go`**\n\nAdd test:\n```go\nfunc TestParityValidator_CheckEnabled(t *testing.T) {\n    pv := NewParityValidator()\n\n    // Frame with valid sync but odd parity\n    frame := make([]int, 80)\n    // Set sync word\n    frame[64] = 0; frame[65] = 0\n    frame[66] = 1; frame[67] = 1; frame[68] = 1; frame[69] = 1\n    frame[70] = 1; frame[71] = 1; frame[72] = 1; frame[73] = 1\n    frame[74] = 1; frame[75] = 1; frame[76] = 1; frame[77] = 1\n    frame[78] = 0; frame[79] = 1\n    // This has 12 ones in sync + 0 in payload = 12 ones, 68 zeros\n    // zeros=68 (even) -> parity passes... need odd count\n    // Set one payload bit to make zeros odd\n    frame[0] = 1\n    // Now: 13 ones, 67 zeros. zeros is odd -> parity fails\n\n    if pv.ValidateFrame(frame) {\n        t.Error(\"expected frame with odd parity to fail\")\n    }\n\n    // Disable parity checking\n    pv.SetCheckEnabled(false)\n    if !pv.ValidateFrame(frame) {\n        t.Error(\"expected frame to pass with parity checking disabled\")\n    }\n}\n```\n\n---\n\n## Verification\n\n```bash\ngo test ./internal/decoder/ -v -race\ngo test ./internal/aligner/ -v -race\ngo vet ./...\ngo build ./...\n```\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 16.6s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/09-refactor-plan.md",
  "content": "# 09 - Optimize Hot Path Allocations and String Operations\n\n## Priority: MEDIUM (performance)\n## Depends on: Nothing\n## Estimated effort: Small\n\n---\n\n## Problem\n\nSeveral allocations in the real-time audio processing path create unnecessary GC pressure:\n\n1. `signal/processor.go:36` - `make([]Transition, 0)` with zero capacity on every call\n2. `tracker/clock.go:37` - `make([]BitEvent, 0)` with zero capacity on every call\n3. `aligner/aligner.go:50` - `make([]AlignedFrame, 0)` on every call\n4. `signal/quality.go:115-123` - `LevelBar` uses string concatenation in a loop\n\n---\n\n## Changes required\n\n### 1. Pre-allocate transition slice\n\n**File: `internal/signal/processor.go`**\n\nLine 36, change:\n```go\ntransitions := make([]Transition, 0)\n```\nto:\n```go\ntransitions := make([]Transition, 0, len(samples)/20)\n```\n\nRationale: At 48kHz with ~2400 transitions per second per 1kHz LTC signal, a typical 1024-sample buffer yields ~50 transitions. `len(samples)/20` is a reasonable estimate that avoids most regrowth.\n\n### 2. Pre-allocate bit event slice\n\n**File: `internal/tracker/clock.go`**\n\nLine 37, change:\n```go\nbitEvents := make([]BitEvent, 0)\n```\nto:\n```go\nbitEvents := make([]BitEvent, 0, len(transitions)/2)\n```\n\nRationale: Each transition produces at most one bit event, but many transitions pair up (two half-transitions = one bit-1 event). `len(transitions)/2` is a safe upper bound.\n\n### 3. Pre-allocate aligned frame slice\n\n**File: `internal/aligner/aligner.go`**\n\nLine 50, change:\n```go\nframes := make([]AlignedFrame, 0)\n```\nto:\n```go\nframes := make([]AlignedFrame, 0, 2)\n```\n\nRationale: It's rare to find more than 1-2 complete frames in a single buffer. Pre-allocating 2 avoids the common regrowth.\n\n### 4. Fix LevelBar string concatenation\n\n**File: `internal/signal/quality.go`**\n\nReplace the loop-based string concatenation (lines 115-123):\n```go\nbar := \"\"\nfor i := 0; i < 10; i++ {\n    if i < filled {\n        bar += \"█\"\n    } else {\n        bar += \"░\"\n    }\n}\nreturn bar\n```\n\nwith `strings.Repeat`:\n```go\nimport \"strings\"\n\nreturn strings.Repeat(\"█\", filled) + strings.Repeat(\"░\", 10-filled)\n```\n\nAdd `\"strings\"` to the imports.\n\n---\n\n## Benchmarking\n\nBefore and after, run:\n```bash\ngo test ./internal/decoder/ -bench=. -benchmem\n```\n\nThe benchmark tests (`BenchmarkDecoder_ProcessSamples` and `BenchmarkDecoder_ChunkSizes`) already exist and report allocations via `b.ReportAllocs()`. Compare the `allocs/op` numbers before and after.\n\n---\n\n## Verification\n\n```bash\ngo test ./... -v -race\ngo vet ./...\ngo build ./...\ngo test ./internal/decoder/ -bench=. -benchmem\n```\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 22.3s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/10-refactor-plan.md",
  "content": "# 10 - Add CLI Flags for Output Format and Sample Rate\n\n## Priority: MEDIUM (usability)\n## Depends on: 02 (UDP/OSC fixes), 07 (TerminalOutput io.Writer refactor)\n## Estimated effort: Medium\n\n---\n\n## Problem\n\nThe CLI in `cmd/goltclib/main.go` hardcodes:\n- Sample rate to 48000 (line 46)\n- Output to terminal only (line 49)\n- No way to enable JSON, UDP, or OSC output despite those modules existing\n\n---\n\n## Changes required\n\n**File: `cmd/goltclib/main.go`**\n\n### 1. Add new flags\n\n```go\nfunc main() {\n    listDevices := flag.Bool(\"list\", false, \"List available audio input devices\")\n    deviceID := flag.String(\"device\", \"\", \"Audio input device ID (use -list to see available)\")\n    sampleRateFlag := flag.Int(\"samplerate\", 48000, \"Audio sample rate in Hz\")\n    fpsFlag := flag.Float64(\"fps\", 0, \"Expected frame rate (24, 25, 29.97, 30). 0 for auto-detect\")\n    jsonOutput := flag.String(\"json\", \"\", \"Write JSON output to file (use - for stdout)\")\n    udpAddr := flag.String(\"udp\", \"\", \"Send timecode via UDP (host:port)\")\n    udpFormat := flag.String(\"udp-format\", \"json\", \"UDP payload format: json or binary\")\n    oscHost := flag.String(\"osc-host\", \"\", \"Send timecode via OSC to host\")\n    oscPort := flag.Int(\"osc-port\", 9000, \"OSC destination port\")\n    oscAddr := flag.String(\"osc-addr\", \"/timecode\", \"OSC address pattern\")\n    flag.Parse()\n    ...\n}\n```\n\n### 2. Use sampleRate flag\n\nReplace `sampleRate := 48000` with:\n```go\nsampleRate := *sampleRateFlag\n```\n\n### 3. Build output list\n\nAfter flag parsing and device setup, build a list of active outputs:\n\n```go\nvar outputs []output.Output\n\n// Terminal output is always active\ndisp := output.NewTerminalOutput()\noutputs = append(outputs, disp)\ndefer disp.Close()\n\n// JSON file output\nif *jsonOutput != \"\" {\n    var w io.Writer\n    if *jsonOutput == \"-\" {\n        w = os.Stdout\n    } else {\n        f, err := os.Create(*jsonOutput)\n        if err != nil {\n            fmt.Fprintf(os.Stderr, \"Error creating JSON output file: %v\\n\", err)\n            os.Exit(1)\n        }\n        defer f.Close()\n        w = f\n    }\n    jsonOut := output.NewJSONOutput(w)\n    outputs = append(outputs, jsonOut)\n}\n\n// UDP output\nif *udpAddr != \"\" {\n    udpOut, err := output.NewUDPOutput(output.UDPConfig{\n        Address: *udpAddr,\n        Format:  *udpFormat,\n    })\n    if err != nil {\n        fmt.Fprintf(os.Stderr, \"Error creating UDP output: %v\\n\", err)\n        os.Exit(1)\n    }\n    outputs = append(outputs, udpOut)\n    defer udpOut.Close()\n}\n\n// OSC output\nif *oscHost != \"\" {\n    oscOut, err := output.NewOSCOutput(output.OSCConfig{\n        Address: *oscAddr,\n        Host:    *oscHost,\n        Port:    *oscPort,\n    })\n    if err != nil {\n        fmt.Fprintf(os.Stderr, \"Error creating OSC output: %v\\n\", err)\n        os.Exit(1)\n    }\n    outputs = append(outputs, oscOut)\n    defer oscOut.Close()\n}\n```\n\n### 4. Fan out timecode to all outputs\n\nUpdate the decoder's `OnTimecode` callback to write to all outputs:\n```go\nd := decoder.NewDecoder(decoder.DecoderConfig{\n    SampleRate: sampleRate,\n    FrameRate:  *fpsFlag,\n    OnTimecode: func(tc ltc.Timecode) {\n        for _, out := range outputs {\n            if err := out.Write(tc); err != nil {\n                fmt.Fprintf(os.Stderr, \"Output error: %v\\n\", err)\n            }\n        }\n    },\n})\n```\n\n### 5. Add imports\n\nAdd `\"io\"` to the import block (if not already present).\n\n### 6. Display active outputs on startup\n\nAfter setting up outputs, print what's active:\n```go\nfmt.Printf(\"Sample rate: %d Hz\\n\", sampleRate)\nif *fpsFlag > 0 {\n    fmt.Printf(\"Frame rate: %.2f fps (fixed)\\n\", *fpsFlag)\n} else {\n    fmt.Println(\"Frame rate: auto-detect\")\n}\nif *udpAddr != \"\" {\n    fmt.Printf(\"UDP output: %s (%s)\\n\", *udpAddr, *udpFormat)\n}\nif *oscHost != \"\" {\n    fmt.Printf(\"OSC output: %s:%d %s\\n\", *oscHost, *oscPort, *oscAddr)\n}\nif *jsonOutput != \"\" {\n    fmt.Printf(\"JSON output: %s\\n\", *jsonOutput)\n}\n```\n\n---\n\n## Verification\n\n```bash\ngo build ./cmd/goltclib/\ngo vet ./cmd/goltclib/\ngo test ./cmd/goltclib/ -v\n\n# Manual smoke tests:\n./cmd/goltclib/goltclib -list\n./cmd/goltclib/goltclib -help\n```\n\nVerify `-help` shows all new flags with descriptions.\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 29.3s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/11-refactor-plan.md",
  "content": "# 11 - Add Test Coverage for Network and Terminal Outputs\n\n## Priority: MEDIUM (test coverage)\n## Depends on: 02 (UDP/OSC protocol fixes), 07 (TerminalOutput io.Writer refactor)\n## Estimated effort: Medium\n\n---\n\n## Problem\n\nOnly `JSONOutput`, `SignalIndicator`, and `OutputState` have tests. The network outputs (`UDPOutput`, `OSCOutput`) and `TerminalOutput` are completely untested. Since plans 02 and 07 fix the protocols and make terminal testable, this plan adds the missing test coverage.\n\nNote: Plan 02 already specifies tests for the UDP/OSC protocol correctness. This plan covers additional edge cases and the terminal output tests (if not already covered by plan 07).\n\n---\n\n## Tests to add\n\n**File: `internal/output/output_test.go`**\n\n### 1. UDP Output Tests\n\n```go\nfunc TestUDPOutput_WriteBinary(t *testing.T) {\n    // Set up a local UDP listener\n    addr, err := net.ResolveUDPAddr(\"udp\", \"127.0.0.1:0\")\n    if err != nil {\n        t.Fatal(err)\n    }\n    listener, err := net.ListenUDP(\"udp\", addr)\n    if err != nil {\n        t.Fatal(err)\n    }\n    defer listener.Close()\n\n    // Create UDPOutput targeting the listener's address\n    out, err := NewUDPOutput(UDPConfig{\n        Address: listener.LocalAddr().String(),\n        Format:  \"binary\",\n    })\n    if err != nil {\n        t.Fatal(err)\n    }\n    defer out.Close()\n\n    tc := ltc.Timecode{\n        Hours: 10, Minutes: 30, Seconds: 45, Frames: 12,\n        DropFrame: true,\n        FrameRate: ltc.FrameRate2997,\n    }\n\n    if err := out.Write(tc); err != nil {\n        t.Fatal(err)\n    }\n\n    buf := make([]byte, 64)\n    listener.SetReadDeadline(time.Now().Add(time.Second))\n    n, _, err := listener.ReadFromUDP(buf)\n    if err != nil {\n        t.Fatal(err)\n    }\n\n    if n < 8 {\n        t.Fatalf(\"expected at least 8 bytes, got %d\", n)\n    }\n    if buf[0] != 10 {\n        t.Errorf(\"expected hours=10, got %d\", buf[0])\n    }\n    if buf[1] != 30 {\n        t.Errorf(\"expected minutes=30, got %d\", buf[1])\n    }\n    if buf[2] != 45 {\n        t.Errorf(\"expected seconds=45, got %d\", buf[2])\n    }\n    if buf[3] != 12 {\n        t.Errorf(\"expected frames=12, got %d\", buf[3])\n    }\n    // Check drop-frame flag\n    if buf[4]&0x01 == 0 {\n        t.Error(\"expected drop-frame flag to be set\")\n    }\n    // Check frame rate byte (29.97 should encode as 2)\n    if buf[5] != 2 {\n        t.Errorf(\"expected frame rate code 2, got %d\", buf[5])\n    }\n}\n\nfunc TestUDPOutput_WriteJSON(t *testing.T) {\n    addr, _ := net.ResolveUDPAddr(\"udp\", \"127.0.0.1:0\")\n    listener, _ := net.ListenUDP(\"udp\", addr)\n    defer listener.Close()\n\n    out, err := NewUDPOutput(UDPConfig{\n        Address: listener.LocalAddr().String(),\n        Format:  \"json\",\n    })\n    if err != nil {\n        t.Fatal(err)\n    }\n    defer out.Close()\n\n    tc := ltc.Timecode{\n        Hours: 1, Minutes: 2, Seconds: 3, Frames: 4,\n        FrameRate: ltc.FrameRate25,\n    }\n\n    out.Write(tc)\n\n    buf := make([]byte, 1024)\n    listener.SetReadDeadline(time.Now().Add(time.Second))\n    n, _, err := listener.ReadFromUDP(buf)\n    if err != nil {\n        t.Fatal(err)\n    }\n\n    var result map[string]interface{}\n    if err := json.Unmarshal(buf[:n], &result); err != nil {\n        t.Fatalf(\"received data is not valid JSON: %s\", string(buf[:n]))\n    }\n\n    if result[\"timecode\"] != \"01:02:03:04\" {\n        t.Errorf(\"expected timecode 01:02:03:04, got %v\", result[\"timecode\"])\n    }\n}\n\nfunc TestUDPOutput_CloseNil(t *testing.T) {\n    u := &UDPOutput{}\n    if err := u.Close(); err != nil {\n        t.Errorf(\"expected nil error closing uninitialized UDPOutput, got %v\", err)\n    }\n}\n```\n\n### 2. OSC Output Tests\n\n```go\nfunc TestOSCOutput_Write(t *testing.T) {\n    addr, _ := net.ResolveUDPAddr(\"udp\", \"127.0.0.1:0\")\n    listener, _ := net.ListenUDP(\"udp\", addr)\n    defer listener.Close()\n\n    localAddr := listener.LocalAddr().(*net.UDPAddr)\n\n    out, err := NewOSCOutput(OSCConfig{\n        Address: \"/timecode\",\n        Host:    \"127.0.0.1\",\n        Port:    localAddr.Port,\n    })\n    if err != nil {\n        t.Fatal(err)\n    }\n    defer out.Close()\n\n    tc := ltc.Timecode{\n        Hours: 10, Minutes: 30, Seconds: 45, Frames: 12,\n        DropFrame: false,\n        FrameRate: ltc.FrameRate30,\n    }\n\n    out.Write(tc)\n\n    buf := make([]byte, 1024)\n    listener.SetReadDeadline(time.Now().Add(time.Second))\n    n, _, err := listener.ReadFromUDP(buf)\n    if err != nil {\n        t.Fatal(err)\n    }\n\n    // Verify OSC packet starts with address pattern\n    data := buf[:n]\n    if len(data) < 12 {\n        t.Fatalf(\"OSC packet too short: %d bytes\", len(data))\n    }\n\n    // Check that address starts with /timecode\n    addrEnd := bytes.IndexByte(data, 0)\n    if addrEnd < 0 {\n        t.Fatal(\"OSC address not null-terminated\")\n    }\n    if string(data[:addrEnd]) != \"/timecode\" {\n        t.Errorf(\"expected address /timecode, got %s\", string(data[:addrEnd]))\n    }\n}\n\nfunc TestOSCOutput_CloseNil(t *testing.T) {\n    o := &OSCOutput{}\n    if err := o.Close(); err != nil {\n        t.Errorf(\"expected nil error closing uninitialized OSCOutput, got %v\", err)\n    }\n}\n```\n\n### 3. Terminal Output Tests (if not covered by plan 07)\n\n```go\nfunc TestTerminalOutput_Close(t *testing.T) {\n    var buf bytes.Buffer\n    out := NewTerminalOutputWriter(&buf)\n    out.Close()\n\n    if !strings.Contains(buf.String(), ANSICursorOn) {\n        t.Error(\"expected cursor-on escape sequence on close\")\n    }\n}\n\nfunc TestTerminalOutput_InvalidTimecode(t *testing.T) {\n    var buf bytes.Buffer\n    out := NewTerminalOutputWriter(&buf)\n\n    tc := ltc.Timecode{Valid: false}\n    out.Write(tc)\n\n    output := buf.String()\n    if !strings.Contains(output, \"NO SYNC\") {\n        t.Errorf(\"expected 'NO SYNC' for invalid timecode, got: %s\", output)\n    }\n}\n```\n\n### 4. JSON Output edge cases\n\n```go\nfunc TestJSONOutput_NilWriter(t *testing.T) {\n    j := &JSONOutput{Writer: nil}\n    tc := ltc.Timecode{Hours: 1}\n    err := j.Write(tc)\n    if err == nil {\n        t.Error(\"expected error when writer is nil\")\n    }\n}\n```\n\n### Required imports\n\nAdd to the test file imports:\n```go\nimport (\n    \"bytes\"\n    \"encoding/json\"\n    \"net\"\n    \"strings\"\n    \"time\"\n    \"testing\"\n    \"goltclib/internal/ltc\"\n)\n```\n\nRemove `\"goltclib/internal/signal\"` if no longer needed after plan 05.\n\n---\n\n## Verification\n\n```bash\ngo test ./internal/output/ -v -race -count=1\ngo vet ./internal/output/\n```\n\nNote: Network tests use `127.0.0.1:0` (random port) so they don't conflict with anything and are safe to run in CI.\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 19.7s)

**Tool: write**

**Input:**
```json
{
  "filePath": "/home/steve/goltclib/.opencode/plans/12-refactor-plan.md",
  "content": "# 12 - Repository Hygiene\n\n## Priority: MEDIUM (repo cleanliness)\n## Depends on: Nothing (can be done at any point)\n## Estimated effort: Small\n\nThis plan covers miscellaneous cleanup items that don't affect functionality but improve repo quality.\n\n---\n\n## Task A: Fix `go.mod` Go version\n\n### Problem\n\n`go.mod` specifies `go 1.25.0` which does not exist. The latest stable Go release should be used.\n\n### Change\n\n**File: `go.mod`**\n\nChange line 3 from:\n```\ngo 1.25.0\n```\nto:\n```\ngo 1.24.0\n```\n\n(Use whatever the latest stable Go version is at time of implementation. As of early 2026, Go 1.24 is the latest.)\n\n---\n\n## Task B: Remove committed binaries and add .gitignore\n\n### Problem\n\nThe repo root contains two compiled binaries: `goltclib` and `main`. These should not be committed.\n\n### Changes\n\n1. Remove the binaries:\n   ```bash\n   rm -f goltclib main\n   ```\n\n2. Create `.gitignore`:\n\n   **File: `.gitignore`** (new file)\n   ```\n   # Compiled binaries\n   *.exe\n   *.exe~\n   *.dll\n   *.so\n   *.dylib\n   /goltclib\n   /main\n\n   # Test binaries\n   *.test\n\n   # Output of go coverage\n   *.out\n   *.prof\n\n   # IDE files\n   .idea/\n   .vscode/\n   *.swp\n   *.swo\n   *~\n\n   # OS files\n   .DS_Store\n   Thumbs.db\n   ```\n\n3. Stage the removal:\n   ```bash\n   git rm --cached goltclib main 2>/dev/null || true\n   ```\n\n---\n\n## Task C: Fix integration test subtest names\n\n### Problem\n\n`internal/decoder/integration_test.go:103`:\n```go\nt.Run(string(rune(rate)), func(t *testing.T) {\n```\n\n`rate` is a `float64` like 24.0 or 29.97. `rune(24)` is a non-printable control character. Test output will show garbled subtest names.\n\n### Change\n\n**File: `internal/decoder/integration_test.go`**\n\nReplace line 103:\n```go\nt.Run(string(rune(rate)), func(t *testing.T) {\n```\nwith:\n```go\nt.Run(fmt.Sprintf(\"%.2ffps\", rate), func(t *testing.T) {\n```\n\nAdd `\"fmt\"` to the import block if not already present.\n\n---\n\n## Task D: Remove empty `internal/network/` directory\n\n### Problem\n\n`internal/network/` exists but contains no files.\n\n### Change\n\n```bash\nrm -rf internal/network/\n```\n\nIf git tracks the directory via a `.gitkeep` or similar, remove that too.\n\n---\n\n## Task E: Clean up `plan-fixes.md`\n\n### Problem\n\n`plan-fixes.md` documents issues that are now being addressed by this refactor series. Many items are now resolved or superseded.\n\n### Change\n\nAdd a note at the top of the file:\n```markdown\n> **Status**: Most items in this plan have been superseded by the refactor\n> plan series in `.opencode/plans/`. See those files for current status.\n```\n\nDo not delete the file -- it has useful historical context.\n\n---\n\n## Verification\n\n```bash\ngo build ./...\ngo test ./... -v -race\ngo vet ./...\n\n# Verify binaries are not present\nls -la goltclib main 2>&1 | grep \"No such file\" && echo \"OK: binaries removed\"\n\n# Verify subtest names are readable\ngo test ./internal/decoder/ -run TestIntegration -v 2>&1 | grep \"fps\"\n```\n"
}
```

**Output:**
```
Wrote file successfully.
```

---

## Assistant (Build · claude-opus-4-6 · 8.3s)

**Tool: todowrite**

**Input:**
```json
{
  "todos": [
    {
      "content": "Write plan 01 - Audio format handling + race protection (dependent)",
      "status": "completed",
      "priority": "high"
    },
    {
      "content": "Write plan 02 - UDP/OSC output fixes (3 dependent fixes)",
      "status": "completed",
      "priority": "high"
    },
    {
      "content": "Write plan 03 - Decoder config + frame rate option",
      "status": "completed",
      "priority": "high"
    },
    {
      "content": "Write plan 04 - Dead code removal",
      "status": "completed",
      "priority": "high"
    },
    {
      "content": "Write plan 05 - SignalLevel type migration to ltc package",
      "status": "completed",
      "priority": "high"
    },
    {
      "content": "Write plan 06 - Doc comments + exported identifier cleanup",
      "status": "completed",
      "priority": "medium"
    },
    {
      "content": "Write plan 07 - TerminalOutput refactor to io.Writer",
      "status": "completed",
      "priority": "medium"
    },
    {
      "content": "Write plan 08 - Parity validation integration",
      "status": "completed",
      "priority": "medium"
    },
    {
      "content": "Write plan 09 - Hot path allocations + string ops",
      "status": "completed",
      "priority": "medium"
    },
    {
      "content": "Write plan 10 - CLI flags for output/samplerate",
      "status": "completed",
      "priority": "medium"
    },
    {
      "content": "Write plan 11 - Test coverage for outputs",
      "status": "completed",
      "priority": "medium"
    },
    {
      "content": "Write plan 12 - Repo hygiene (binaries, gitignore, go.mod, empty dirs, test names)",
      "status": "completed",
      "priority": "medium"
    }
  ]
}
```

**Output:**
```
[
  {
    "content": "Write plan 01 - Audio format handling + race protection (dependent)",
    "status": "completed",
    "priority": "high"
  },
  {
    "content": "Write plan 02 - UDP/OSC output fixes (3 dependent fixes)",
    "status": "completed",
    "priority": "high"
  },
  {
    "content": "Write plan 03 - Decoder config + frame rate option",
    "status": "completed",
    "priority": "high"
  },
  {
    "content": "Write plan 04 - Dead code removal",
    "status": "completed",
    "priority": "high"
  },
  {
    "content": "Write plan 05 - SignalLevel type migration to ltc package",
    "status": "completed",
    "priority": "high"
  },
  {
    "content": "Write plan 06 - Doc comments + exported identifier cleanup",
    "status": "completed",
    "priority": "medium"
  },
  {
    "content": "Write plan 07 - TerminalOutput refactor to io.Writer",
    "status": "completed",
    "priority": "medium"
  },
  {
    "content": "Write plan 08 - Parity validation integration",
    "status": "completed",
    "priority": "medium"
  },
  {
    "content": "Write plan 09 - Hot path allocations + string ops",
    "status": "completed",
    "priority": "medium"
  },
  {
    "content": "Write plan 10 - CLI flags for output/samplerate",
    "status": "completed",
    "priority": "medium"
  },
  {
    "content": "Write plan 11 - Test coverage for outputs",
    "status": "completed",
    "priority": "medium"
  },
  {
    "content": "Write plan 12 - Repo hygiene (binaries, gitignore, go.mod, empty dirs, test names)",
    "status": "completed",
    "priority": "medium"
  }
]
```

---

## Assistant (Build · claude-opus-4-6 · 3.1s)

All 12 plan files are written. Let me verify they're all in place:

**Tool: bash**

**Input:**
```json
{
  "command": "ls -la .opencode/plans/",
  "description": "List all plan files"
}
```

**Output:**
```
total 80
drwxr-xr-x 2 steve steve 4096 Feb 28 01:47 .
drwxr-xr-x 3 steve steve 4096 Feb 28 01:42 ..
-rw-r--r-- 1 steve steve 3967 Feb 28 01:43 01-refactor-plan.md
-rw-r--r-- 1 steve steve 6431 Feb 28 01:43 02-refactor-plan.md
-rw-r--r-- 1 steve steve 3406 Feb 28 01:44 03-refactor-plan.md
-rw-r--r-- 1 steve steve 4017 Feb 28 01:44 04-refactor-plan.md
-rw-r--r-- 1 steve steve 5208 Feb 28 01:45 05-refactor-plan.md
-rw-r--r-- 1 steve steve 3195 Feb 28 01:45 06-refactor-plan.md
-rw-r--r-- 1 steve steve 4267 Feb 28 01:45 07-refactor-plan.md
-rw-r--r-- 1 steve steve 5019 Feb 28 01:46 08-refactor-plan.md
-rw-r--r-- 1 steve steve 2590 Feb 28 01:46 09-refactor-plan.md
-rw-r--r-- 1 steve steve 4152 Feb 28 01:46 10-refactor-plan.md
-rw-r--r-- 1 steve steve 6483 Feb 28 01:47 11-refactor-plan.md
-rw-r--r-- 1 steve steve 2894 Feb 28 01:47 12-refactor-plan.md

```

---

## Assistant (Build · claude-opus-4-6 · 17.7s)

All 12 plan files are in place. Here's the summary and recommended execution order:

## Plan Files Summary

| File | Title | Priority | Depends On | What It Covers |
|------|-------|----------|------------|----------------|
| `01` | Audio Format Handling + Race Protection | HIGH | - | Multi-format sample conversion, `atomic.Bool` for `running`, mutex for `onData` |
| `02` | Fix Network Output Protocols | HIGH | - | UDP binary frame rate fix, UDP JSON actually sends JSON, OSC binary protocol |
| `03` | Frame Rate Config + Dedup | HIGH | - | `FrameRate` field in `DecoderConfig`, `-fps` CLI flag, dedup `closestFrameRate` |
| `04` | Dead Code Marking | HIGH | 03 | Mark unused files/types with comments, remove `ErrNoSync`, remove `internal/network/` |
| `05` | SignalLevel Type Migration | HIGH | - | Move `SignalLevel` enum to `ltc` package, change `Timecode.DBFS` to `float32` |
| `06` | Doc Comments | MEDIUM | 04, 05 | Add godoc comments to ~10 undocumented exported identifiers |
| `07` | TerminalOutput io.Writer | MEDIUM | 05 | Accept `io.Writer`, replace `fmt.Printf` with `fmt.Fprintf`, add tests |
| `08` | Parity Validation | MEDIUM | - | Integrate `ParityValidator` into decoder, fix `checkEnabled`, drop counter |
| `09` | Hot Path Allocations | MEDIUM | - | Pre-allocate slices, `strings.Repeat` for `LevelBar` |
| `10` | CLI Flags | MEDIUM | 02, 07 | `-samplerate`, `-json`, `-udp`, `-osc-host`, `-osc-port` flags |
| `11` | Output Test Coverage | MEDIUM | 02, 07 | Tests for UDP, OSC, Terminal outputs with local UDP listeners |
| `12` | Repo Hygiene | MEDIUM | - | Fix `go.mod` version, remove binaries, `.gitignore`, fix test names |

## Recommended Execution Order

Plans can be run in this order with minimal merge conflicts:

1. **12** (repo hygiene - quick wins, no code deps)
2. **01** (audio format - self-contained)
3. **09** (hot path allocations - small, no deps)
4. **08** (parity validation - self-contained)
5. **05** (SignalLevel migration - affects many files, do before 06/07)
6. **02** (network output fixes - self-contained)
7. **03** (frame rate config - self-contained)
8. **04** (dead code - after 03 for closestFrameRate)
9. **06** (doc comments - after 04 and 05 so identifiers are stable)
10. **07** (terminal refactor - after 05 for SignalLevel)
11. **10** (CLI flags - after 02 and 07)
12. **11** (output tests - after 02 and 07)

Each plan is self-contained enough that an agent can execute it independently with the noted dependency order.

---

