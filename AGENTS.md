#AGENTS.md


Guidelines for AI coding agents working in this repository.
## Project Overview
Real-time LTC (Linear Timecode) audio decoder written in Go, displaying SMPTE/EBU timecode in HH:MM:SS:FF format.
The plan is to exclusively use live audio input. We do not care about reading ltc audio files.

## Technical Specifications

### Core Requirements
1. **Audio Input**: Capture LTC audio in real-time from system audio interface
2. **LTC Decoding**: Extract SMPTE/EBU timecode from Manchester-biphase encoded audio
3. **Cross-platform**: macOS (M3/Intel) and Linux (x86_64/ARM64)
4. **Real-time display**: Update timecode display at frame rate (24/25/30 fps)
5. **Output formats**: Terminal → Network (UDP/OSC) → JSON → GUI

### LTC Decoder Algorithm (Pure Go)
1. **Signal Processing**:
   - Detect zero-crossings in audio buffer
   - Measure pulse widths (Manchester encoding)
   - Apply hysteresis threshold

2. **Bit Decoding**:
   - Manchester-biphase: 0=1 transition, 1=2 transitions
   - Frame sync: detect 12 consecutive 1s (sync word)
   - Parse 80-bit frames (BCD encoding)

3. **Timecode Parsing**:
   - Extract HH:MM:SS:FF
   - Handle drop-frame flag
   - Parse user bits

### Audio capture
- Using Malgo
- All possible bitrate and framerates

### Terminal Display
- ANSI escape codes for real-time updates
- Frame rate detection display
- Drop-frame indicator

## Success Metrics
1. ✅ Decodes standard LTC samples (24/25/30 fps)
2. ✅ Real-time display updates (<100ms latency)
3. ✅ Works on macOS M3 and Intel
4. ✅ Works on Linux x86_64
5. ✅ Network output functional
6. ✅ Clean installation process
  
## Always
run all tests
write tests for new code
use gofmt or goimports for formatting
use gofmt-style brace placement

### Error Handling 
- Always handle errors explicitly
- Return errors early (guard clauses)
- Wrap errors with context using `fmt.Errorf` or `errors.Wrap`
- Never ignore errors with `_`

### Comments

- Exported identifiers must have documentation comments
- Start comments with the name of the thing being described
- Write complete sentences

## Key Principles

1. **Effective Go**: Follow https://go.dev/doc/effective_go for all code patterns
2. **Simplicity**: Prefer straightforward solutions over clever ones
3. **Explicit over implicit**: Clear is better than concise
4. **Errors are values**: Handle them explicitly
5. **Security**: Never commit secrets; validate inputs; sanitize outputs


## References
- https://pub.smpte.org/pub/st12-1/st0012-1-2014.pdf 
- https://tech.ebu.ch/docs/tech/tech3097.pdf

## Implementation example
- https://x42.github.io/libltc/

