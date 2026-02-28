# 04 - Dead Code Removal

## Priority: HIGH (cleanup)
## Depends on: 03 (closestFrameRate dedup happens there)
## Estimated effort: Small

---

## Problem

Several types, functions, and even entire files are defined but never used in the production code path. They add maintenance burden, confuse readers, and inflate the API surface.

Per user preference: keep unused code but clearly mark it as unused with comments rather than deleting it. Exception: remove truly dead references like `ErrNoSync` that serve no future purpose.

---

## Changes required

### 1. Mark `internal/decoder/confidence.go` as unused

`ConfidenceMetrics`, `CalculateConfidence`, and all helper functions in this file are never called from the decoder pipeline. The decoder computes its own confidence from `BitEvent.Confidence` values in `decoder.go:88-94`.

**File: `internal/decoder/confidence.go`**

Add a file-level comment at the top:
```go
// confidence.go provides bit-level confidence scoring for decoded frames.
//
// NOTE: This module is not currently integrated into the decoder pipeline.
// The decoder uses per-bit confidence from BitEvent instead. This code is
// retained for potential future use in advanced signal quality reporting.
```

### 2. Mark `internal/aligner/sync.go` as unused

`SyncDetector` is explicitly documented as "not integrated into FrameAligner" but the comment is only on the struct. Make it more visible.

**File: `internal/aligner/sync.go`**

The existing comment on the struct is good. Add a file-level comment:
```go
// sync.go provides confidence-based sync word detection.
//
// NOTE: This module is not currently integrated into the decoder pipeline.
// FrameAligner uses direct pattern matching for better performance.
// Retained for future use where confidence-weighted sync detection is needed.
```

### 3. Mark `internal/tracker/framerate.go` as unused

`FrameRateDetector` is never instantiated in production code. The decoder relies on `parser.FrameParser` for frame rate detection.

**File: `internal/tracker/framerate.go`**

Add a file-level comment:
```go
// framerate.go provides sample-timing-based frame rate detection.
//
// NOTE: FrameRateDetector is not currently used in the decoder pipeline.
// Frame rate is determined by the parser based on frame number observation
// and the optional FrameRate config field. Retained for potential future
// use in adaptive bit clock tuning.
```

### 4. Remove `ErrNoSync`

**File: `internal/decoder/decoder.go`**

Remove the following line (line 14):
```go
var ErrNoSync = errors.New("no sync word found")
```

Also remove the `"errors"` import if it becomes unused after this removal (it will, since nothing else in the file uses `errors`).

### 5. Mark `BGFFlags` and `parseBGFFlags` as unused

**File: `internal/parser/flags.go`**

Add comments marking these as unused:
```go
// BGFFlags contains the three Binary Group Flag bits.
//
// NOTE: BGF flag parsing is defined per SMPTE 12M but not currently
// used in the decoder pipeline. Retained for future TV standard support.
type BGFFlags struct { ... }
```

Same for `parseBGFFlags`:
```go
// parseBGFFlags extracts BGF bits based on the configured TV standard.
//
// NOTE: Not currently called. Retained for future TV standard support.
func (p *FrameParser) parseBGFFlags(frame []int) BGFFlags { ... }
```

### 6. Mark `internal/output/status.go` types as unused in pipeline

**File: `internal/output/status.go`**

Add a file-level comment:
```go
// status.go provides signal and output state types for display integration.
//
// NOTE: OutputState and SignalIndicator are not currently used by the decoder
// or CLI. Retained for future GUI or dashboard integration.
```

### 7. Remove empty `internal/network/` directory

```bash
rm -rf internal/network/
```

This directory contains no files and serves no purpose.

---

## Verification

```bash
go build ./...
go test ./... -v -race
go vet ./...
```

Ensure the `errors` import is removed from `decoder.go` if no longer needed.
