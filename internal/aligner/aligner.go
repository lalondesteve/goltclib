package aligner

const (
	// SyncWord is the 16-bit LTC frame sync pattern.
	SyncWord = 0x3FFD
	// FrameBits is the total number of bits in an LTC frame.
	FrameBits = 80

	syncWordBits  = 16
	payloadBits   = FrameBits - syncWordBits
	maxBufferBits = 1024
	minTailBits   = payloadBits + syncWordBits - 1
)

// FrameAligner buffers incoming bits and extracts aligned 80-bit LTC frames
// by detecting forward and reverse sync words.
type FrameAligner struct {
	syncWord   uint16
	syncMask   uint16
	bitBuffer  []int
	maxBuffer  int
	aligned    bool
	frameStart int
}

// NewFrameAligner creates a FrameAligner with default settings.
func NewFrameAligner() *FrameAligner {
	return &FrameAligner{
		syncWord:   SyncWord,
		syncMask:   0xFFFF,
		bitBuffer:  make([]int, 0),
		maxBuffer:  maxBufferBits,
		aligned:    false,
		frameStart: -1,
	}
}

// AlignedFrame represents a recovered 80-bit frame and its direction.
type AlignedFrame struct {
	Bits    []int
	Reverse bool
}

var (
	syncWordFirst8       = []int{0, 0, 1, 1, 1, 1, 1, 1}
	syncWordLast8        = []int{1, 1, 1, 1, 1, 1, 0, 1}
	reverseSyncWordFirst = []int{1, 0, 1, 1, 1, 1, 1, 1}
	reverseSyncWordLast  = []int{1, 1, 1, 1, 1, 1, 0, 0}
)

// ProcessBits appends bits to the internal buffer and returns any complete
// aligned frames found. Handles both forward and reverse sync detection.
func (f *FrameAligner) ProcessBits(bits []int) []AlignedFrame {
	frames := make([]AlignedFrame, 0, 2)

	f.bitBuffer = append(f.bitBuffer, bits...)

	for {
		idx, forwardFound := f.FindSync(f.bitBuffer)
		reverseIdx, reverseFound := f.FindReverseSync(f.bitBuffer)

		if !forwardFound && !reverseFound {
			break
		}

		if forwardFound && (!reverseFound || idx <= reverseIdx) {
			// Forward frame
			frameStart := idx - 64

			if frameStart < 0 {
				f.bitBuffer = f.bitBuffer[idx+16:]
				continue
			}

			frameBits := make([]int, FrameBits)
			copy(frameBits, f.bitBuffer[frameStart:frameStart+FrameBits])
			frames = append(frames, AlignedFrame{Bits: frameBits, Reverse: false})

			f.aligned = true
			f.frameStart = frameStart
			f.bitBuffer = f.bitBuffer[idx+16:]
		} else if reverseFound {
			// Reverse frame
			// The sync word is at reverseIdx, and the 64 bits of payload follow it
			// So the frame goes from reverseIdx to reverseIdx + 80
			if reverseIdx+FrameBits > len(f.bitBuffer) {
				// Not enough bits yet
				break
			}

			frameBits := make([]int, FrameBits)
			// Copy and reverse
			for i := 0; i < FrameBits; i++ {
				frameBits[i] = f.bitBuffer[reverseIdx+FrameBits-1-i]
			}
			frames = append(frames, AlignedFrame{Bits: frameBits, Reverse: true})

			f.aligned = true
			f.frameStart = reverseIdx
			f.bitBuffer = f.bitBuffer[reverseIdx+FrameBits:]
		}
	}

	if len(f.bitBuffer) > f.maxBuffer {
		trimTo := minTailBits
		if trimTo > f.maxBuffer {
			trimTo = f.maxBuffer
		}
		if len(f.bitBuffer) > trimTo {
			f.bitBuffer = f.bitBuffer[len(f.bitBuffer)-trimTo:]
		}
	}

	return frames
}

// FindSync locates the forward sync word within a bit stream.
func (f *FrameAligner) FindSync(bits []int) (int, bool) {
	if len(bits) < 16 {
		return -1, false
	}

	for i := 0; i <= len(bits)-16; i++ {
		if f.isSyncWordAt(bits, i) {
			return i, true
		}
	}

	return -1, false
}

func (f *FrameAligner) isSyncWordAt(bits []int, pos int) bool {
	return matchesSyncWordAt(bits, pos, syncWordFirst8, syncWordLast8)
}

// FindReverseSync locates the reverse sync word within a bit stream.
func (f *FrameAligner) FindReverseSync(bits []int) (int, bool) {
	if len(bits) < 16 {
		return -1, false
	}

	for i := 0; i <= len(bits)-16; i++ {
		if f.isReverseSyncWordAt(bits, i) {
			return i, true
		}
	}

	return -1, false
}

func (f *FrameAligner) isReverseSyncWordAt(bits []int, pos int) bool {
	return matchesSyncWordAt(bits, pos, reverseSyncWordFirst, reverseSyncWordLast)
}

func matchesSyncWordAt(bits []int, pos int, first8, last8 []int) bool {
	for i := 0; i < 8; i++ {
		if pos+i >= len(bits) || bits[pos+i] != first8[i] {
			return false
		}
	}

	for i := 0; i < 8; i++ {
		if pos+8+i >= len(bits) || bits[pos+8+i] != last8[i] {
			return false
		}
	}

	return true
}

// IsAligned reports whether the aligner has successfully found a frame.
func (f *FrameAligner) IsAligned() bool {
	return f.aligned
}

// GetAlignment returns the start index of the most recently aligned frame.
func (f *FrameAligner) GetAlignment() int {
	return f.frameStart
}

// Reset clears the aligner state and buffer.
func (f *FrameAligner) Reset() {
	f.bitBuffer = f.bitBuffer[:0]
	f.aligned = false
	f.frameStart = -1
}

// BufferLength returns the number of buffered bits retained.
func (f *FrameAligner) BufferLength() int {
	return len(f.bitBuffer)
}
