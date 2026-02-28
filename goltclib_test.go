package goltclib

import "testing"

func TestNewDecoderInitialState(t *testing.T) {
	d := NewDecoder(DecoderConfig{SampleRate: 48000})
	if d == nil {
		t.Fatal("expected decoder to be non-nil")
	}

	tc := d.GetTimecode()
	if tc.Valid {
		t.Error("expected initial timecode to be invalid")
	}
}
