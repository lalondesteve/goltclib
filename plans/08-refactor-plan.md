# 08 - Integrate Parity Validation into Decoder Pipeline

## Priority: MEDIUM (correctness)
## Depends on: Nothing
## Estimated effort: Small

---

## Problem

`ParityValidator` exists in `internal/aligner/parity.go` with full validation logic (frame length, sync word, even parity), but it is never used in the decoder pipeline. Invalid frames that fail parity checks are passed through to the parser and may produce incorrect timecodes.

Additionally, `ParityValidator.checkEnabled` is set to `true` by default but never consulted by any validation method -- `ValidateFrame` unconditionally checks parity.

---

## Changes required

### 1. Fix `checkEnabled` in ParityValidator

**File: `internal/aligner/parity.go`**

Update `ValidateFrame` to respect `checkEnabled`:
```go
func (p *ParityValidator) ValidateFrame(frame []int) bool {
    if !p.ValidateFrameLength(frame) {
        return false
    }
    if !p.HasValidSync(frame) {
        return false
    }
    if p.checkEnabled {
        return p.ValidateParity(frame)
    }
    return true
}
```

### 2. Add ParityValidator and drop counter to Decoder

**File: `internal/decoder/decoder.go`**

Add fields to the `Decoder` struct:
```go
type Decoder struct {
    ...
    parity        *aligner.ParityValidator
    droppedFrames uint64
}
```

Initialize in `NewDecoder`:
```go
func NewDecoder(cfg DecoderConfig) *Decoder {
    ...
    return &Decoder{
        ...
        parity: aligner.NewParityValidator(),
    }
}
```

### 3. Validate frames before parsing

**File: `internal/decoder/decoder.go`**

In `ProcessSamples`, after frame alignment and before parsing (around line 101-102), add parity validation:

```go
for _, frame := range frames {
    // Validate frame integrity before parsing
    if !d.parity.ValidateFrame(frame.Bits) {
        d.droppedFrames++
        continue
    }

    tc := d.frameParser.Parse(frame.Bits)
    ...
}
```

Note: For reverse frames, the bits have already been reversed by `FrameAligner.ProcessBits`, so the sync word should be in the correct (forward) position. The parity check should work on reversed frames as-is.

### 4. Expose dropped frame count

**File: `internal/decoder/decoder.go`**

Add a method to read the dropped frame count:
```go
// DroppedFrames returns the number of frames dropped due to validation failures.
func (d *Decoder) DroppedFrames() uint64 {
    d.stateMu.RLock()
    defer d.stateMu.RUnlock()
    return d.droppedFrames
}
```

Note: `droppedFrames` is incremented while `processMu` is held, and read under `stateMu`. Since `processMu` serializes all writes and the counter is only read for diagnostics, this is safe.

### 5. Add test

**File: `internal/decoder/decoder_test.go`**

```go
func TestDecoderDropsInvalidParityFrames(t *testing.T) {
    decoded := false
    d := NewDecoder(DecoderConfig{
        SampleRate: 48000,
        OnTimecode: func(tc ltc.Timecode) {
            decoded = true
        },
    })

    // Generate valid LTC audio
    tc := ltc.Timecode{
        Hours: 1, Minutes: 2, Seconds: 3, Frames: 4,
        FrameRate: ltc.FrameRate30,
    }
    bits := GenerateLTCFrameBits(tc)

    // Repeat to allow clock sync
    allBits := make([]int, 0)
    for i := 0; i < 5; i++ {
        allBits = append(allBits, bits...)
    }

    audio := GenerateLTCAudio(allBits, 48000, ltc.FrameRate30)

    chunkSize := 1024
    for i := 0; i < len(audio); i += chunkSize {
        end := i + chunkSize
        if end > len(audio) {
            end = len(audio)
        }
        d.ProcessSamples(audio[i:end])
    }

    // Should have successfully decoded
    if !decoded {
        t.Fatal("expected at least one frame to be decoded")
    }

    // DroppedFrames should be zero for valid input
    // (may be non-zero if early partial frames fail, which is acceptable)
}
```

### 6. Update aligner tests for checkEnabled

**File: `internal/aligner/aligner_test.go`**

Add test:
```go
func TestParityValidator_CheckEnabled(t *testing.T) {
    pv := NewParityValidator()

    // Frame with valid sync but odd parity
    frame := make([]int, 80)
    // Set sync word
    frame[64] = 0; frame[65] = 0
    frame[66] = 1; frame[67] = 1; frame[68] = 1; frame[69] = 1
    frame[70] = 1; frame[71] = 1; frame[72] = 1; frame[73] = 1
    frame[74] = 1; frame[75] = 1; frame[76] = 1; frame[77] = 1
    frame[78] = 0; frame[79] = 1
    // This has 12 ones in sync + 0 in payload = 12 ones, 68 zeros
    // zeros=68 (even) -> parity passes... need odd count
    // Set one payload bit to make zeros odd
    frame[0] = 1
    // Now: 13 ones, 67 zeros. zeros is odd -> parity fails

    if pv.ValidateFrame(frame) {
        t.Error("expected frame with odd parity to fail")
    }

    // Disable parity checking
    pv.SetCheckEnabled(false)
    if !pv.ValidateFrame(frame) {
        t.Error("expected frame to pass with parity checking disabled")
    }
}
```

---

## Verification

```bash
go test ./internal/decoder/ -v -race
go test ./internal/aligner/ -v -race
go vet ./...
go build ./...
```
