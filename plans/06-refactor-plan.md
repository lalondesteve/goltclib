# 06 - Add Documentation Comments to All Exported Identifiers

## Priority: MEDIUM (code quality)
## Depends on: 04 (dead code marking), 05 (SignalLevel migration)
## Estimated effort: Small

---

## Problem

Per the project's AGENTS.md guidelines: "Exported identifiers must have documentation comments" and "Start comments with the name of the thing being described." Several exported types, methods, and functions are missing doc comments.

---

## Changes required

### `internal/aligner/aligner.go`

1. **Line 15** - `FrameAligner` struct: Add doc comment
   ```go
   // FrameAligner buffers incoming bits and extracts aligned 80-bit LTC frames
   // by detecting forward and reverse sync words.
   type FrameAligner struct {
   ```

2. **Line 49** - `ProcessBits` method: Add doc comment
   ```go
   // ProcessBits appends bits to the internal buffer and returns any complete
   // aligned frames found. Handles both forward and reverse sync detection.
   func (f *FrameAligner) ProcessBits(bits []int) []AlignedFrame {
   ```

3. **Line 132** - `FindReverseSync` method: Add doc comment
   ```go
   // FindReverseSync locates the reverse sync word within a bit stream.
   func (f *FrameAligner) FindReverseSync(bits []int) (int, bool) {
   ```

4. **Line 166** - `IsAligned` method: Add doc comment
   ```go
   // IsAligned reports whether the aligner has successfully found a frame.
   func (f *FrameAligner) IsAligned() bool {
   ```

### `internal/aligner/sync.go`

5. **Line 73** - `FindPartialSync` method: Add doc comment
   ```go
   // FindPartialSync searches for the best approximate sync word match
   // and returns the corresponding 80-bit frame if confidence exceeds 50%.
   func (s *SyncDetector) FindPartialSync(bits []int) []int {
   ```

6. **Line 105** - `Confidence` method: Add doc comment
   ```go
   // Confidence returns the confidence score from the last sync detection.
   func (s *SyncDetector) Confidence() float64 {
   ```

### `internal/signal/processor.go`

7. **Line 63** - `SetThresholds` method: Add doc comment
   ```go
   // SetThresholds updates the positive and negative detection thresholds.
   func (s *SignalProcessor) SetThresholds(positive, negative float32) {
   ```

### `internal/signal/quality.go`

8. **Line 70** - `SignalQuality.String()` method: Add doc comment
   ```go
   // String returns a human-readable description of the signal quality level.
   func (q SignalQuality) String() string {
   ```

### `internal/tracker/transition.go`

9. **Line 106** - `GetSpeed` method: Add doc comment
   ```go
   // GetSpeed computes the playback speed ratio from observed transition spacing.
   func (t *TransitionTracker) GetSpeed() SpeedInfo {
   ```

### `internal/tracker/framerate.go`

10. **Line 73** - `FrameRateDetector.Reset` method: Add doc comment
    ```go
    // Reset clears the frame rate detection history.
    func (frd *FrameRateDetector) Reset() {
    ```

---

## Verification

```bash
go vet ./...
go build ./...
go test ./... -race
```

Optionally, if `golint` or `staticcheck` is available:
```bash
staticcheck ./...
```

All exported identifiers should now have documentation comments that begin with the identifier name.
