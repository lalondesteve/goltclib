# 01 - Fix Audio Format Handling and Data Race Protection

## Priority: HIGH (correctness/safety)
## Depends on: Nothing
## Estimated effort: Medium

These two tasks are grouped because they both modify `internal/audio/audio.go` and its test file, and the race protection must account for the format conversion changes.

---

## Task A: Multi-format sample conversion

### Problem

`onDeviceData` in `internal/audio/audio.go:81-106` hardcodes 4 bytes per sample and always calls `float32FromBytes`. This is only correct for `FormatF32`. All other formats (`FormatS16`, `FormatS24`, `FormatS32`, `FormatU8`) defined in `internal/audio/types.go` will produce garbage or panic.

### Changes required

**File: `internal/audio/audio.go`**

1. Add a `bytesPerSample(FormatType) int` function:
   - `FormatU8` -> 1
   - `FormatS16` -> 2
   - `FormatS24` -> 3
   - `FormatS32` -> 4
   - `FormatF32` -> 4

2. Add a `convertSample(b []byte, f FormatType) float32` function that returns a value in `[-1.0, 1.0]`:
   - `FormatU8`: `(float32(b[0]) - 128.0) / 128.0`
   - `FormatS16`: `float32(int16(binary.LittleEndian.Uint16(b))) / 32768.0`
   - `FormatS24`: Sign-extend 3 bytes to `int32`, divide by `8388608.0`
   - `FormatS32`: `float32(int32(binary.LittleEndian.Uint32(b))) / 2147483648.0`
   - `FormatF32`: Use existing `float32FromBytes`

3. Modify `onDeviceData` to use `bytesPerSample(a.config.Format)` for byte stride and `convertSample(b, a.config.Format)` instead of `float32FromBytes`.

   Current code (line 86-103):
   ```go
   samples := make([]float32, framecount*uint32(a.config.Channels))
   for i := uint32(0); i < framecount*uint32(a.config.Channels); i++ {
       offset := i * 4
       ...
       b := pInputSamples[offset : offset+4]
       samples[i] = float32FromBytes(b)
   }
   ```

   Should become:
   ```go
   bps := uint32(bytesPerSample(a.config.Format))
   sampleCount := framecount * uint32(a.config.Channels)
   samples := make([]float32, sampleCount)
   for i := uint32(0); i < sampleCount; i++ {
       offset := i * bps
       if offset+bps > uint32(len(pInputSamples)) {
           // send error ...
           break
       }
       samples[i] = convertSample(pInputSamples[offset:offset+bps], a.config.Format)
   }
   ```

**File: `internal/audio/audio_test.go`**

4. Add test cases for `convertSample` covering all five formats:
   - `FormatU8`: `[]byte{0x80}` -> `0.0`, `[]byte{0xFF}` -> ~`0.992`, `[]byte{0x00}` -> `-1.0`
   - `FormatS16`: `[]byte{0x00, 0x00}` -> `0.0`, `[]byte{0x00, 0x40}` -> `0.5`
   - `FormatS24`: `[]byte{0x00, 0x00, 0x00}` -> `0.0`
   - `FormatS32`: `[]byte{0x00, 0x00, 0x00, 0x00}` -> `0.0`
   - `FormatF32`: existing tests already cover this via `float32FromBytes`

---

## Task B: Data race protection on AudioDevice fields

### Problem

`AudioDevice.running` is a plain `bool` written in `Start`/`Stop` (main goroutine) and read in `IsRunning` (any goroutine). `AudioDevice.onData` can be written via `OnData` while read by `onDeviceData` on the audio callback thread. These are data races that the race detector does not catch in tests because no test exercises concurrent paths through malgo callbacks.

### Changes required

**File: `internal/audio/audio.go`**

1. Change `running bool` field to use `sync/atomic`:
   ```go
   import "sync/atomic"

   type AudioDevice struct {
       ...
       running  atomic.Bool
       onDataMu sync.RWMutex
       ...
   }
   ```

2. Update `Start`: `a.running.Store(true)`
3. Update `Stop`: `a.running.Store(false)`
4. Update `IsRunning`: `return a.running.Load()`
5. Protect `onData` with `onDataMu`:
   - In `OnData(callback)`: acquire write lock, set callback, release
   - In `onDeviceData`: acquire read lock, check/call callback, release

---

## Verification

After implementing both tasks:

```bash
go test ./internal/audio/ -v -race
go vet ./internal/audio/
go build ./...
```

All existing tests must continue to pass. New `convertSample` tests must pass.
