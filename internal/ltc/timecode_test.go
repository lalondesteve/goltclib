package ltc

import "testing"

func TestTimecodeString(t *testing.T) {
	tc := Timecode{Hours: 1, Minutes: 2, Seconds: 3, Frames: 4}
	if tc.String() != "01:02:03:04" {
		t.Errorf("expected 01:02:03:04, got %s", tc.String())
	}
}

func TestTimecodeStringDropFrame(t *testing.T) {
	tc := Timecode{Hours: 1, Minutes: 2, Seconds: 3, Frames: 4, DropFrame: true}
	if tc.String() != "01:02:03;04" {
		t.Errorf("expected 01:02:03;04, got %s", tc.String())
	}
}
