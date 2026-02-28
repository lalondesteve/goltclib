# 07 - Refactor TerminalOutput to Accept io.Writer

## Priority: MEDIUM (testability/design)
## Depends on: 05 (SignalLevel migration, since terminal.go displays signal level)
## Estimated effort: Small

---

## Problem

`TerminalOutput` in `internal/output/terminal.go` writes directly to stdout using `fmt.Printf` and bare `fmt.Print`. This makes it:
- Untestable (no way to capture output)
- Coupled to stdout (can't redirect to a file or buffer)
- The `Write` method always returns `nil`, swallowing any write errors

The `clearScreen()` and `moveCursor()` helper functions also print directly to stdout.

---

## Changes required

**File: `internal/output/terminal.go`**

### 1. Add `io.Writer` field to struct

```go
import (
    "fmt"
    "io"
    "os"
    "goltclib/internal/ltc"
    "time"
)

type TerminalOutput struct {
    writer         io.Writer
    updateInterval time.Duration
    useANSI        bool
    lastUpdate     time.Time
    frameCount     int
    fps            float64
}
```

### 2. Update constructor

```go
// NewTerminalOutput creates a TerminalOutput that writes to stdout with ANSI rendering.
func NewTerminalOutput() *TerminalOutput {
    return &TerminalOutput{
        writer:  os.Stdout,
        useANSI: true,
    }
}

// NewTerminalOutputWriter creates a TerminalOutput that writes to the provided writer.
func NewTerminalOutputWriter(w io.Writer) *TerminalOutput {
    return &TerminalOutput{
        writer:  w,
        useANSI: true,
    }
}
```

### 3. Replace all `fmt.Printf`/`fmt.Print`/`fmt.Println` with `fmt.Fprintf`

In `renderANSI`:
```go
func (t *TerminalOutput) renderANSI(tc ltc.Timecode) {
    t.updateFPS()

    fmt.Fprint(t.writer, ANSIClear)
    fmt.Fprintf(t.writer, "\033[%d;%dH", 1, 1)

    fmt.Fprintf(t.writer, "%sSMPTE LTC Decoder%s\n\n", ANSIBold+ANSIGreen, ANSINormal)

    if tc.Valid {
        fmt.Fprintf(t.writer, "%s%s%s%s\n\n",
            ANSIBold+ANSIGreen,
            "Timecode:  ",
            tc.String(),
            ANSINormal)
        // ... etc, all fmt.Printf -> fmt.Fprintf(t.writer, ...)
    }
}
```

In `renderPlain`:
```go
func (t *TerminalOutput) renderPlain(tc ltc.Timecode) {
    if tc.Valid {
        fmt.Fprintln(t.writer, tc.String())
    } else {
        fmt.Fprintln(t.writer, "--:--:--:--")
    }
}
```

In `Close`:
```go
func (t *TerminalOutput) Close() error {
    if t.useANSI {
        fmt.Fprint(t.writer, ANSICursorOn)
    }
    return nil
}
```

### 4. Remove standalone `clearScreen()` and `moveCursor()` functions

These are only called from `renderANSI` and can be inlined as `fmt.Fprint(t.writer, ANSIClear)` and `fmt.Fprintf(t.writer, "\033[%d;%dH", row, col)`.

### 5. Add test

**File: `internal/output/output_test.go`**

```go
func TestTerminalOutput_WriteValid(t *testing.T) {
    var buf bytes.Buffer
    out := NewTerminalOutputWriter(&buf)

    tc := ltc.Timecode{
        Hours:     1,
        Minutes:   2,
        Seconds:   3,
        Frames:    4,
        FrameRate: ltc.FrameRate30,
        Valid:     true,
    }

    if err := out.Write(tc); err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    output := buf.String()
    if !strings.Contains(output, "01:02:03:04") {
        t.Errorf("expected timecode in output, got: %s", output)
    }
    if !strings.Contains(output, "SMPTE LTC Decoder") {
        t.Errorf("expected header in output, got: %s", output)
    }
}

func TestTerminalOutput_WritePlain(t *testing.T) {
    var buf bytes.Buffer
    out := NewTerminalOutputWriter(&buf)
    out.useANSI = false

    tc := ltc.Timecode{
        Hours: 1, Minutes: 2, Seconds: 3, Frames: 4,
        Valid: true,
    }

    out.Write(tc)
    if !strings.Contains(buf.String(), "01:02:03:04") {
        t.Errorf("expected plain timecode, got: %s", buf.String())
    }
}

func TestTerminalOutput_WriteNoSync(t *testing.T) {
    var buf bytes.Buffer
    out := NewTerminalOutputWriter(&buf)

    tc := ltc.Timecode{Valid: false}
    out.Write(tc)

    if !strings.Contains(buf.String(), "NO SYNC") {
        t.Errorf("expected NO SYNC in output, got: %s", buf.String())
    }
}
```

Add `"strings"` to the test file imports.

---

## Verification

```bash
go test ./internal/output/ -v -race
go vet ./internal/output/
go build ./...
```
