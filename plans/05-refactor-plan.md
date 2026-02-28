# 05 - Move SignalLevel Type to ltc Package

## Priority: HIGH (design consistency)
## Depends on: Nothing
## Estimated effort: Medium

---

## Problem

`Timecode.SignalLevel` is a `string` (`internal/ltc/timecode.go:28`), but there's a proper `SignalLevel` enum in `internal/signal/quality.go:14`. The decoder converts enum to string via `quality.String()` in `decoder.go:106`. This means consumers of `Timecode` cannot programmatically compare signal levels.

`Timecode.DBFS` is `float64` but all signal functions use `float32` -- minor inconsistency.

The `ltc` package cannot import `signal` (would create circular dependency), so the `SignalLevel` type must move to `ltc` if we want it in `Timecode`.

---

## Changes required

### 1. Define SignalLevel in the ltc package

**File: `internal/ltc/timecode.go`**

Add the `SignalLevel` type and constants:
```go
// SignalLevel categorizes signal strength.
type SignalLevel int

const (
    // SignalLevelNone indicates no usable signal.
    SignalLevelNone SignalLevel = iota
    // SignalLevelWeak indicates a weak signal.
    SignalLevelWeak
    // SignalLevelGood indicates a strong signal.
    SignalLevelGood
    // SignalLevelClipping indicates a clipping signal.
    SignalLevelClipping
)
```

Change the `Timecode` struct:
```go
type Timecode struct {
    Hours         int
    Minutes       int
    Seconds       int
    Frames        int
    DropFrame     bool
    ColorFrame    bool
    FrameRate     float64
    UserBits      [8]byte
    Valid         bool
    DBFS          float32       // Changed from float64 for consistency
    SignalLevel   SignalLevel   // Changed from string to enum
    BitConfidence float64
    Reverse       bool
}
```

### 2. Update signal package to use ltc.SignalLevel

**File: `internal/signal/quality.go`**

Remove the `SignalLevel` type definition and constants. Replace with imports from `ltc`:
```go
import "goltclib/internal/ltc"
```

Replace all references:
- `SignalLevel` -> `ltc.SignalLevel`
- `SignalLevelNone` -> `ltc.SignalLevelNone`
- `SignalLevelWeak` -> `ltc.SignalLevelWeak`
- `SignalLevelGood` -> `ltc.SignalLevelGood`
- `SignalLevelClipping` -> `ltc.SignalLevelClipping`

Update the `SignalQuality` struct:
```go
type SignalQuality struct {
    PeakAmplitude float32
    RMSAmplitude  float32
    DBFS          float32
    IsClipping    bool
    IsValid       bool
    Level         ltc.SignalLevel
}
```

Update `classifySignalLevel`, `LevelShortString`, `LevelBar`, and `String()` to use `ltc.SignalLevel`.

### 3. Update signal/processor.go if needed

No changes needed - `SignalProcessor` doesn't use `SignalLevel`.

### 4. Update signal/signal_test.go

**File: `internal/signal/signal_test.go`**

Add import for `goltclib/internal/ltc`. Replace:
- `SignalLevelGood` -> `ltc.SignalLevelGood`
- `SignalLevelClipping` -> `ltc.SignalLevelClipping`

### 5. Update output/status.go

**File: `internal/output/status.go`**

Change `SignalIndicator.Status` from `signal.SignalLevel` to `ltc.SignalLevel`:
```go
type SignalIndicator struct {
    Level  float32
    Status ltc.SignalLevel
}
```

Update imports: replace `goltclib/internal/signal` with `goltclib/internal/ltc` if `signal` is no longer needed (it is still needed for `LevelBar` and `LevelShortString` calls). Keep both imports.

### 6. Update output/output_test.go

**File: `internal/output/output_test.go`**

Replace `signal.SignalLevelNone`, etc. with `ltc.SignalLevelNone`, etc. Update imports accordingly.

### 7. Update decoder to use the new types

**File: `internal/decoder/decoder.go`**

Change:
- `lastDBFS float64` -> `lastDBFS float32`
- `lastLevel string` -> `lastLevel ltc.SignalLevel`

In `ProcessSamples`:
```go
d.lastDBFS = quality.DBFS           // was: float64(quality.DBFS)
d.lastLevel = quality.Level          // was: quality.String()
```

When setting timecode fields:
```go
tc.DBFS = d.lastDBFS                // was: d.lastDBFS (now both float32)
tc.SignalLevel = d.lastLevel         // was: d.lastLevel (now both ltc.SignalLevel)
```

### 8. Update terminal output display

**File: `internal/output/terminal.go`**

The terminal display at line 76 currently does:
```go
fmt.Printf("Signal:    %s (%.1f dBFS)\n", tc.SignalLevel, tc.DBFS)
```

Since `tc.SignalLevel` is now an `int` enum, use the `LevelShortString` function:
```go
fmt.Fprintf(t.writer, "Signal:    %s (%.1f dBFS)\n", signal.LevelShortString(tc.SignalLevel), tc.DBFS)
```

This requires adding `goltclib/internal/signal` to the imports of `terminal.go`.

### 9. Update public API

**File: `goltclib.go`**

Export the new `SignalLevel` type and constants:
```go
// SignalLevel categorizes signal strength.
type SignalLevel = ltc.SignalLevel

const (
    SignalLevelNone     = ltc.SignalLevelNone
    SignalLevelWeak     = ltc.SignalLevelWeak
    SignalLevelGood     = ltc.SignalLevelGood
    SignalLevelClipping = ltc.SignalLevelClipping
)
```

---

## Verification

```bash
go build ./...
go test ./... -v -race
go vet ./...
```

Pay special attention to:
- No circular imports between `ltc` and `signal`
- All test assertions updated for `ltc.SignalLevel*` constants
- Terminal output still compiles (needs signal import for `LevelShortString`)
