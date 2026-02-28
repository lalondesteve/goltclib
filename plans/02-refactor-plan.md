# 02 - Fix Network Output Protocols (UDP + OSC)

## Priority: HIGH (correctness)
## Depends on: Nothing
## Estimated effort: Medium

These three fixes are grouped because they all modify the network output layer and share the same test infrastructure (local UDP listeners).

---

## Task A: Fix UDP binary frame rate truncation

### Problem

`internal/output/udp.go:67`:
```go
buf[5] = byte(tc.FrameRate)
```

`tc.FrameRate` is `float64`. `byte(29.97)` truncates to `29`, losing the critical distinction between 29.97fps (drop-frame NTSC) and 30fps.

### Changes required

**File: `internal/output/udp.go`**

1. Add a `frameRateToByte` helper function:
   ```go
   // frameRateToByte encodes a frame rate as a single byte identifier.
   func frameRateToByte(fps float64) byte {
       switch {
       case fps < 24.5:
           return 0 // 24 fps
       case fps < 27.0:
           return 1 // 25 fps
       case fps < 29.5:
           return 2 // 29.97 fps
       default:
           return 3 // 30 fps
       }
   }
   ```

2. Replace `buf[5] = byte(tc.FrameRate)` with `buf[5] = frameRateToByte(tc.FrameRate)`.

3. Add a comment documenting the binary protocol format:
   ```go
   // Binary payload format (8 bytes):
   //   [0] hours   [1] minutes   [2] seconds   [3] frames
   //   [4] flags (bit0=drop-frame, bit1=color-frame)
   //   [5] frame rate code (0=24, 1=25, 2=29.97, 3=30)
   //   [6-7] reserved
   ```

---

## Task B: Fix UDP "JSON" format to actually send JSON

### Problem

`internal/output/udp.go:75-81` (`writeJSON` method):
```go
func (u *UDPOutput) writeJSON(tc ltc.Timecode) error {
    data := []byte(tc.String() + "\n")
    ...
}
```

This sends plain text like `"10:30:45:12\n"`, not JSON. The method name and format option are misleading.

### Changes required

**File: `internal/output/udp.go`**

1. Add `"encoding/json"` and `"time"` to imports.

2. Add an unexported struct for JSON serialization (or reuse pattern from `json.go`):
   ```go
   type udpTimecodeJSON struct {
       Timecode  string  `json:"timecode"`
       Hours     int     `json:"hours"`
       Minutes   int     `json:"minutes"`
       Seconds   int     `json:"seconds"`
       Frames    int     `json:"frames"`
       DropFrame bool    `json:"dropFrame"`
       FrameRate float64 `json:"frameRate"`
       Timestamp string  `json:"timestamp"`
   }
   ```

3. Replace the `writeJSON` body:
   ```go
   func (u *UDPOutput) writeJSON(tc ltc.Timecode) error {
       payload := udpTimecodeJSON{
           Timecode:  tc.String(),
           Hours:     tc.Hours,
           Minutes:   tc.Minutes,
           Seconds:   tc.Seconds,
           Frames:    tc.Frames,
           DropFrame: tc.DropFrame,
           FrameRate: tc.FrameRate,
           Timestamp: time.Now().UTC().Format(time.RFC3339),
       }
       data, err := json.Marshal(payload)
       if err != nil {
           return fmt.Errorf("failed to marshal UDP JSON: %w", err)
       }
       if _, err := u.conn.Write(data); err != nil {
           return fmt.Errorf("failed to write UDP JSON payload: %w", err)
       }
       return nil
   }
   ```

---

## Task C: Fix OSC protocol encoding

### Problem

`internal/output/osc.go:56-64` sends a plain text string:
```go
oscMessage := fmt.Sprintf("%s %d %d %d %d %d %.2f", ...)
```

Real OSC uses a binary encoding per the OSC 1.0 specification. Any standards-compliant OSC receiver will reject this.

### Changes required

**File: `internal/output/osc.go`**

1. Add `"encoding/binary"` and `"bytes"` to imports.

2. Add an `encodeOSCMessage` helper that builds a proper OSC 1.0 binary packet:
   ```go
   // encodeOSCMessage builds a binary OSC 1.0 message.
   // Address pattern is null-terminated and padded to 4-byte boundary.
   // Type tag string describes argument types.
   // Arguments are big-endian, 4-byte aligned.
   func encodeOSCMessage(address string, hours, minutes, seconds, frames, dropFrame int, frameRate float32) []byte {
       var buf bytes.Buffer

       // Address pattern (null-terminated, padded to 4 bytes)
       buf.WriteString(address)
       buf.WriteByte(0)
       for buf.Len()%4 != 0 {
           buf.WriteByte(0)
       }

       // Type tag string: ,iiiiiif followed by null + padding
       buf.WriteString(",iiiiif")
       buf.WriteByte(0)
       // Already 8 bytes (,iiiiif\0), which is 4-byte aligned

       // Arguments (big-endian int32 and float32)
       binary.Write(&buf, binary.BigEndian, int32(hours))
       binary.Write(&buf, binary.BigEndian, int32(minutes))
       binary.Write(&buf, binary.BigEndian, int32(seconds))
       binary.Write(&buf, binary.BigEndian, int32(frames))
       binary.Write(&buf, binary.BigEndian, int32(dropFrame))
       binary.Write(&buf, binary.BigEndian, frameRate)

       return buf.Bytes()
   }
   ```

3. Replace the `Write` method body to use `encodeOSCMessage`:
   ```go
   func (o *OSCOutput) Write(tc ltc.Timecode) error {
       if o.conn == nil {
           return fmt.Errorf("OSC output is not initialized")
       }
       oscAddr := o.config.Address
       if oscAddr == "" {
           oscAddr = "/timecode"
       }

       dropFrame := 0
       if tc.DropFrame {
           dropFrame = 1
       }

       msg := encodeOSCMessage(oscAddr, tc.Hours, tc.Minutes, tc.Seconds, tc.Frames, dropFrame, float32(tc.FrameRate))
       if _, err := o.conn.Write(msg); err != nil {
           return fmt.Errorf("failed to write OSC message: %w", err)
       }
       return nil
   }
   ```

---

## Tests

**File: `internal/output/output_test.go`** (add new tests)

Add the following tests that use local UDP listeners:

1. `TestUDPOutput_WriteBinary` - Create a local UDP listener, send a timecode via `NewUDPOutput` with `Format: "binary"`, receive the 8-byte packet, verify all fields including the frame rate byte encoding.

2. `TestUDPOutput_WriteJSON` - Same setup with default format, verify the received data is valid JSON and contains expected fields.

3. `TestOSCOutput_Write` - Create a local UDP listener, send via `NewOSCOutput`, receive the packet, verify:
   - Address pattern starts with `/timecode\0` and is 4-byte aligned
   - Type tag is `,iiiiif\0`
   - Arguments decode correctly as big-endian int32/float32

4. `TestFrameRateToByte` - Unit test the `frameRateToByte` helper for 24, 25, 29.97, 30.

---

## Verification

```bash
go test ./internal/output/ -v -race
go vet ./internal/output/
go build ./...
```
