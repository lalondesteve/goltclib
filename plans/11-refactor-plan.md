# 11 - Add Test Coverage for Network and Terminal Outputs

## Priority: MEDIUM (test coverage)
## Depends on: 02 (UDP/OSC protocol fixes), 07 (TerminalOutput io.Writer refactor)
## Estimated effort: Medium

---

## Problem

Only `JSONOutput`, `SignalIndicator`, and `OutputState` have tests. The network outputs (`UDPOutput`, `OSCOutput`) and `TerminalOutput` are completely untested. Since plans 02 and 07 fix the protocols and make terminal testable, this plan adds the missing test coverage.

Note: Plan 02 already specifies tests for the UDP/OSC protocol correctness. This plan covers additional edge cases and the terminal output tests (if not already covered by plan 07).

---

## Tests to add

**File: `internal/output/output_test.go`**

### 1. UDP Output Tests

```go
func TestUDPOutput_WriteBinary(t *testing.T) {
    // Set up a local UDP listener
    addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
    if err != nil {
        t.Fatal(err)
    }
    listener, err := net.ListenUDP("udp", addr)
    if err != nil {
        t.Fatal(err)
    }
    defer listener.Close()

    // Create UDPOutput targeting the listener's address
    out, err := NewUDPOutput(UDPConfig{
        Address: listener.LocalAddr().String(),
        Format:  "binary",
    })
    if err != nil {
        t.Fatal(err)
    }
    defer out.Close()

    tc := ltc.Timecode{
        Hours: 10, Minutes: 30, Seconds: 45, Frames: 12,
        DropFrame: true,
        FrameRate: ltc.FrameRate2997,
    }

    if err := out.Write(tc); err != nil {
        t.Fatal(err)
    }

    buf := make([]byte, 64)
    listener.SetReadDeadline(time.Now().Add(time.Second))
    n, _, err := listener.ReadFromUDP(buf)
    if err != nil {
        t.Fatal(err)
    }

    if n < 8 {
        t.Fatalf("expected at least 8 bytes, got %d", n)
    }
    if buf[0] != 10 {
        t.Errorf("expected hours=10, got %d", buf[0])
    }
    if buf[1] != 30 {
        t.Errorf("expected minutes=30, got %d", buf[1])
    }
    if buf[2] != 45 {
        t.Errorf("expected seconds=45, got %d", buf[2])
    }
    if buf[3] != 12 {
        t.Errorf("expected frames=12, got %d", buf[3])
    }
    // Check drop-frame flag
    if buf[4]&0x01 == 0 {
        t.Error("expected drop-frame flag to be set")
    }
    // Check frame rate byte (29.97 should encode as 2)
    if buf[5] != 2 {
        t.Errorf("expected frame rate code 2, got %d", buf[5])
    }
}

func TestUDPOutput_WriteJSON(t *testing.T) {
    addr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:0")
    listener, _ := net.ListenUDP("udp", addr)
    defer listener.Close()

    out, err := NewUDPOutput(UDPConfig{
        Address: listener.LocalAddr().String(),
        Format:  "json",
    })
    if err != nil {
        t.Fatal(err)
    }
    defer out.Close()

    tc := ltc.Timecode{
        Hours: 1, Minutes: 2, Seconds: 3, Frames: 4,
        FrameRate: ltc.FrameRate25,
    }

    out.Write(tc)

    buf := make([]byte, 1024)
    listener.SetReadDeadline(time.Now().Add(time.Second))
    n, _, err := listener.ReadFromUDP(buf)
    if err != nil {
        t.Fatal(err)
    }

    var result map[string]interface{}
    if err := json.Unmarshal(buf[:n], &result); err != nil {
        t.Fatalf("received data is not valid JSON: %s", string(buf[:n]))
    }

    if result["timecode"] != "01:02:03:04" {
        t.Errorf("expected timecode 01:02:03:04, got %v", result["timecode"])
    }
}

func TestUDPOutput_CloseNil(t *testing.T) {
    u := &UDPOutput{}
    if err := u.Close(); err != nil {
        t.Errorf("expected nil error closing uninitialized UDPOutput, got %v", err)
    }
}
```

### 2. OSC Output Tests

```go
func TestOSCOutput_Write(t *testing.T) {
    addr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:0")
    listener, _ := net.ListenUDP("udp", addr)
    defer listener.Close()

    localAddr := listener.LocalAddr().(*net.UDPAddr)

    out, err := NewOSCOutput(OSCConfig{
        Address: "/timecode",
        Host:    "127.0.0.1",
        Port:    localAddr.Port,
    })
    if err != nil {
        t.Fatal(err)
    }
    defer out.Close()

    tc := ltc.Timecode{
        Hours: 10, Minutes: 30, Seconds: 45, Frames: 12,
        DropFrame: false,
        FrameRate: ltc.FrameRate30,
    }

    out.Write(tc)

    buf := make([]byte, 1024)
    listener.SetReadDeadline(time.Now().Add(time.Second))
    n, _, err := listener.ReadFromUDP(buf)
    if err != nil {
        t.Fatal(err)
    }

    // Verify OSC packet starts with address pattern
    data := buf[:n]
    if len(data) < 12 {
        t.Fatalf("OSC packet too short: %d bytes", len(data))
    }

    // Check that address starts with /timecode
    addrEnd := bytes.IndexByte(data, 0)
    if addrEnd < 0 {
        t.Fatal("OSC address not null-terminated")
    }
    if string(data[:addrEnd]) != "/timecode" {
        t.Errorf("expected address /timecode, got %s", string(data[:addrEnd]))
    }
}

func TestOSCOutput_CloseNil(t *testing.T) {
    o := &OSCOutput{}
    if err := o.Close(); err != nil {
        t.Errorf("expected nil error closing uninitialized OSCOutput, got %v", err)
    }
}
```

### 3. Terminal Output Tests (if not covered by plan 07)

```go
func TestTerminalOutput_Close(t *testing.T) {
    var buf bytes.Buffer
    out := NewTerminalOutputWriter(&buf)
    out.Close()

    if !strings.Contains(buf.String(), ANSICursorOn) {
        t.Error("expected cursor-on escape sequence on close")
    }
}

func TestTerminalOutput_InvalidTimecode(t *testing.T) {
    var buf bytes.Buffer
    out := NewTerminalOutputWriter(&buf)

    tc := ltc.Timecode{Valid: false}
    out.Write(tc)

    output := buf.String()
    if !strings.Contains(output, "NO SYNC") {
        t.Errorf("expected 'NO SYNC' for invalid timecode, got: %s", output)
    }
}
```

### 4. JSON Output edge cases

```go
func TestJSONOutput_NilWriter(t *testing.T) {
    j := &JSONOutput{Writer: nil}
    tc := ltc.Timecode{Hours: 1}
    err := j.Write(tc)
    if err == nil {
        t.Error("expected error when writer is nil")
    }
}
```

### Required imports

Add to the test file imports:
```go
import (
    "bytes"
    "encoding/json"
    "net"
    "strings"
    "time"
    "testing"
    "goltclib/internal/ltc"
)
```

Remove `"goltclib/internal/signal"` if no longer needed after plan 05.

---

## Verification

```bash
go test ./internal/output/ -v -race -count=1
go vet ./internal/output/
```

Note: Network tests use `127.0.0.1:0` (random port) so they don't conflict with anything and are safe to run in CI.
