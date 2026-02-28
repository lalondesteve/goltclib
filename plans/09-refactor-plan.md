# 09 - Optimize Hot Path Allocations and String Operations

## Priority: MEDIUM (performance)
## Depends on: Nothing
## Estimated effort: Small

---

## Problem

Several allocations in the real-time audio processing path create unnecessary GC pressure:

1. `signal/processor.go:36` - `make([]Transition, 0)` with zero capacity on every call
2. `tracker/clock.go:37` - `make([]BitEvent, 0)` with zero capacity on every call
3. `aligner/aligner.go:50` - `make([]AlignedFrame, 0)` on every call
4. `signal/quality.go:115-123` - `LevelBar` uses string concatenation in a loop

---

## Changes required

### 1. Pre-allocate transition slice

**File: `internal/signal/processor.go`**

Line 36, change:
```go
transitions := make([]Transition, 0)
```
to:
```go
transitions := make([]Transition, 0, len(samples)/20)
```

Rationale: At 48kHz with ~2400 transitions per second per 1kHz LTC signal, a typical 1024-sample buffer yields ~50 transitions. `len(samples)/20` is a reasonable estimate that avoids most regrowth.

### 2. Pre-allocate bit event slice

**File: `internal/tracker/clock.go`**

Line 37, change:
```go
bitEvents := make([]BitEvent, 0)
```
to:
```go
bitEvents := make([]BitEvent, 0, len(transitions)/2)
```

Rationale: Each transition produces at most one bit event, but many transitions pair up (two half-transitions = one bit-1 event). `len(transitions)/2` is a safe upper bound.

### 3. Pre-allocate aligned frame slice

**File: `internal/aligner/aligner.go`**

Line 50, change:
```go
frames := make([]AlignedFrame, 0)
```
to:
```go
frames := make([]AlignedFrame, 0, 2)
```

Rationale: It's rare to find more than 1-2 complete frames in a single buffer. Pre-allocating 2 avoids the common regrowth.

### 4. Fix LevelBar string concatenation

**File: `internal/signal/quality.go`**

Replace the loop-based string concatenation (lines 115-123):
```go
bar := ""
for i := 0; i < 10; i++ {
    if i < filled {
        bar += "█"
    } else {
        bar += "░"
    }
}
return bar
```

with `strings.Repeat`:
```go
import "strings"

return strings.Repeat("█", filled) + strings.Repeat("░", 10-filled)
```

Add `"strings"` to the imports.

---

## Benchmarking

Before and after, run:
```bash
go test ./internal/decoder/ -bench=. -benchmem
```

The benchmark tests (`BenchmarkDecoder_ProcessSamples` and `BenchmarkDecoder_ChunkSizes`) already exist and report allocations via `b.ReportAllocs()`. Compare the `allocs/op` numbers before and after.

---

## Verification

```bash
go test ./... -v -race
go vet ./...
go build ./...
go test ./internal/decoder/ -bench=. -benchmem
```
