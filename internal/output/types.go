package output

import "goltclib/internal/ltc"

// Output writes timecode to a target output.
type Output interface {
	Write(tc ltc.Timecode) error
	Close() error
}
