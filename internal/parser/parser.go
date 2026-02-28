package parser

import "goltclib/internal/ltc"

// FrameParser parses LTC frames into timecode values.
type FrameParser struct {
	standard          TVStandard
	maxFramesObserved int
	frameCount        int
}

// TVStandard identifies broadcast standards affecting flag locations.
type TVStandard int

const (
	// TV525_60 represents 525/60 (NTSC).
	TV525_60 TVStandard = iota
	// TV625_50 represents 625/50 (PAL).
	TV625_50
	// TV1125_60 represents 1125/60 (HD).
	TV1125_60
	// TVFILM_24 represents 24 fps film.
	TVFILM_24
)

// NewFrameParser constructs a FrameParser with default settings.
func NewFrameParser() *FrameParser {
	return &FrameParser{
		standard:          TV525_60,
		maxFramesObserved: -1,
		frameCount:        0,
	}
}

// Parse converts an 80-bit frame into a Timecode.
func (p *FrameParser) Parse(frame []int) ltc.Timecode {
	tc := ltc.Timecode{}

	if len(frame) < 80 {
		tc.Valid = false
		return tc
	}

	var fOk, sOk, mOk, hOk bool
	tc.Frames, fOk = DecodeBCD(frame[0:4], frame[8:10])
	tc.DropFrame = frame[10] == 1
	tc.ColorFrame = frame[11] == 1
	tc.Seconds, sOk = DecodeBCD(frame[16:20], frame[24:27])
	tc.Minutes, mOk = DecodeBCD(frame[32:36], frame[40:43])
	tc.Hours, hOk = DecodeBCD(frame[48:52], frame[56:58])

	if !fOk || !sOk || !mOk || !hOk {
		tc.Valid = false
		return tc
	}

	tc.UserBits = extractUserBits(frame)

	// Update frame statistics for rate detection
	p.frameCount++
	if tc.Frames > p.maxFramesObserved {
		p.maxFramesObserved = tc.Frames
	}

	// Frame rate detection
	if tc.DropFrame {
		// Drop frame flag indicates 29.97 fps (NTSC)
		tc.FrameRate = ltc.FrameRate2997
	} else if p.maxFramesObserved >= 25 {
		// If we've seen frames 25 or higher, it must be 30 fps
		tc.FrameRate = ltc.FrameRate30
	} else if p.maxFramesObserved == 24 && p.frameCount >= 25 {
		// If max frame is 24 and we've processed enough frames, it's likely 25fps
		// 24fps would only show frames 0-23, so frame 24 appearing means 25fps
		tc.FrameRate = ltc.FrameRate25
	} else if tc.Frames < 24 {
		// Frames 0-23 could be 24, 25, or 30 fps - default to 24 for now
		tc.FrameRate = ltc.FrameRate24
	} else {
		// Frame 24 observed but not enough history - conservative default
		tc.FrameRate = ltc.FrameRate25
	}

	if !IsValidTimecode(tc) {
		tc.Valid = false
		return tc
	}

	tc.Valid = true

	return tc
}

// SetStandard sets the parser TV standard.
func (p *FrameParser) SetStandard(standard TVStandard) {
	p.standard = standard
}

// GetStandard returns the current TV standard.
func (p *FrameParser) GetStandard() TVStandard {
	return p.standard
}

// Reset clears frame rate detection history.
func (p *FrameParser) Reset() {
	p.maxFramesObserved = -1
	p.frameCount = 0
}

// Validate checks whether a frame parses into a valid timecode.
func (p *FrameParser) Validate(frame []int) error {
	if len(frame) < 80 {
		return ErrInvalidFrameLength
	}

	tc := p.Parse(frame)

	if tc.Frames > 29 {
		return ErrInvalidFrame
	}
	if tc.Seconds > 59 {
		return ErrInvalidSeconds
	}
	if tc.Minutes > 59 {
		return ErrInvalidMinutes
	}
	if tc.Hours > 23 {
		return ErrInvalidHours
	}
	if !ValidateDropFrame(tc) {
		return ErrInvalidDropFrame
	}

	return nil
}

var (
	// ErrInvalidFrameLength indicates an invalid frame length.
	ErrInvalidFrameLength = &ParseError{"invalid frame length"}
	// ErrInvalidFrame indicates an invalid frame number.
	ErrInvalidFrame = &ParseError{"invalid frame number"}
	// ErrInvalidSeconds indicates an invalid seconds value.
	ErrInvalidSeconds = &ParseError{"invalid seconds"}
	// ErrInvalidMinutes indicates an invalid minutes value.
	ErrInvalidMinutes = &ParseError{"invalid minutes"}
	// ErrInvalidHours indicates an invalid hours value.
	ErrInvalidHours = &ParseError{"invalid hours"}
	// ErrInvalidDropFrame indicates an invalid drop-frame timecode.
	ErrInvalidDropFrame = &ParseError{"invalid drop frame"}
)

// ParseError describes a timecode parse failure.
type ParseError struct {
	message string
}

// Error returns the parse error message.
func (e *ParseError) Error() string {
	return e.message
}
