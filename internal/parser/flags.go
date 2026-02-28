package parser

import "goltclib/internal/ltc"

// BGFFlags contains the three Binary Group Flag bits.
//
// NOTE: BGF flag parsing is defined per SMPTE 12M but not currently
// used in the decoder pipeline. Retained for future TV standard support.
type BGFFlags struct {
	BGF0 int
	BGF1 int
	BGF2 int
}

// parseBGFFlags extracts BGF bits based on the configured TV standard.
//
// NOTE: Not currently called. Retained for future TV standard support.
func (p *FrameParser) parseBGFFlags(frame []int) BGFFlags {
	if p.standard == TV625_50 {
		return BGFFlags{
			BGF0: frame[43],
			BGF1: frame[58],
			BGF2: frame[43],
		}
	}
	return BGFFlags{
		BGF0: frame[27],
		BGF1: frame[58],
		BGF2: frame[59],
	}
}

// IsDropFrame reports whether the frame drop-frame flag is set.
func (p *FrameParser) IsDropFrame(frame []int) bool {
	if len(frame) < 80 {
		return false
	}
	return frame[10] == 1
}

// IsColorFrame reports whether the frame color-frame flag is set.
func (p *FrameParser) IsColorFrame(frame []int) bool {
	if len(frame) < 80 {
		return false
	}
	return frame[11] == 1
}

// IsDropFrameCompatible reports whether the timecode can use drop-frame.
func IsDropFrameCompatible(tc ltc.Timecode) bool {
	if tc.FrameRate != ltc.FrameRate30 && tc.FrameRate != ltc.FrameRate2997 {
		return false
	}
	if tc.Frames > 29 {
		return false
	}
	return true
}

// ValidateDropFrame validates drop-frame numbering rules.
func ValidateDropFrame(tc ltc.Timecode) bool {
	if !tc.DropFrame {
		return true
	}

	// In NTSC drop-frame (29.97 fps), frames 0 and 1 are skipped
	// at the start of every minute EXCEPT when the minute is divisible by 10
	if tc.Frames == 0 || tc.Frames == 1 {
		if tc.Seconds == 0 && tc.Minutes%10 != 0 {
			return false
		}
	}

	return true
}

// IsValidTimecode validates timecode bounds and drop-frame rules.
func IsValidTimecode(tc ltc.Timecode) bool {
	if tc.Hours < 0 || tc.Hours > 23 {
		return false
	}
	if tc.Minutes < 0 || tc.Minutes > 59 {
		return false
	}
	if tc.Seconds < 0 || tc.Seconds > 59 {
		return false
	}
	if tc.Frames < 0 || tc.Frames > 29 {
		return false
	}
	if !ValidateDropFrame(tc) {
		return false
	}
	return true
}
