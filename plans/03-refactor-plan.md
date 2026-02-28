# 03 - Add Frame Rate Configuration Option

## Priority: HIGH (correctness)
## Depends on: Nothing
## Estimated effort: Small

---

## Problem

Frame rate detection in `internal/parser/parser.go:66-82` uses a fragile heuristic based on `maxFramesObserved`. This causes:
- The first frames decoded always get `FrameRate24` (unless drop-frame flag is set)
- Incorrect frame rates for several seconds until enough frames are observed
- No way for users who know their frame rate to configure it

There is also a duplicated `closestFrameRate` function: `internal/tracker/transition.go:90-104` and `internal/tracker/framerate.go:58-71` (nearly identical `findClosestFrameRate`). This plan also consolidates them.

---

## Changes required

### 1. Add `FrameRate` to `DecoderConfig`

**File: `internal/decoder/decoder.go`**

Add a `FrameRate` field to `DecoderConfig`:
```go
type DecoderConfig struct {
    SampleRate int
    FrameRate  float64 // If non-zero, use this rate instead of auto-detection.
    OnTimecode func(ltc.Timecode)
}
```

In `NewDecoder`, use the configured frame rate if provided:
```go
func NewDecoder(cfg DecoderConfig) *Decoder {
    fps := ltc.FrameRate30
    if cfg.FrameRate > 0 {
        fps = cfg.FrameRate
    }
    return &Decoder{
        sampleRate:      cfg.SampleRate,
        configFrameRate: cfg.FrameRate, // store for parser use
        ...
    }
}
```

Add `configFrameRate float64` field to the `Decoder` struct.

When a frame is parsed (around line 102), if `configFrameRate > 0`, override the parser's auto-detected rate:
```go
tc := d.frameParser.Parse(frame.Bits)
if tc.Valid {
    if d.configFrameRate > 0 {
        tc.FrameRate = d.configFrameRate
    }
    ...
}
```

### 2. Update the public API

**File: `goltclib.go`**

No changes needed since `DecoderConfig` is a type alias - the new field is automatically exposed.

### 3. Deduplicate closestFrameRate

**File: `internal/tracker/transition.go`**

The `closestFrameRate` function (lines 90-104) is nearly identical to `findClosestFrameRate` in `internal/tracker/framerate.go:58-71`.

Remove `closestFrameRate` from `transition.go` and replace any call to it with `findClosestFrameRate` from `framerate.go`. Both are in the same package so this is a straightforward rename.

Note: If `closestFrameRate` is only called within `transition.go` (it is -- `DetectFrameRate` was disabled), and `DetectFrameRate` returns early (line 87: `return t.frameRate`), then `closestFrameRate` is actually dead code. Remove it.

### 4. Update CLI to accept frame rate flag

**File: `cmd/goltclib/main.go`**

Add a `-fps` flag:
```go
fpsFlag := flag.Float64("fps", 0, "Expected frame rate (24, 25, 29.97, 30). 0 for auto-detect")
```

Pass it through to the decoder config:
```go
d := decoder.NewDecoder(decoder.DecoderConfig{
    SampleRate: sampleRate,
    FrameRate:  *fpsFlag,
    OnTimecode: func(tc ltc.Timecode) { ... },
})
```

### 5. Add tests

**File: `internal/decoder/decoder_test.go`**

Add `TestDecoderConfiguredFrameRate`:
```go
func TestDecoderConfiguredFrameRate(t *testing.T) {
    d := NewDecoder(DecoderConfig{
        SampleRate: 48000,
        FrameRate:  ltc.FrameRate25,
    })
    if d.configFrameRate != ltc.FrameRate25 {
        t.Errorf("expected configured frame rate 25, got %f", d.configFrameRate)
    }
}
```

---

## Verification

```bash
go test ./... -v -race
go vet ./...
go build ./...
```
