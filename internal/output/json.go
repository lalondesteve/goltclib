package output

import (
	"encoding/json"
	"fmt"
	"goltclib/internal/ltc"
	"io"
	"time"
)

// JSONOutput writes timecode updates as JSON.
type JSONOutput struct {
	Writer io.Writer
}

// NewJSONOutput creates a JSONOutput that writes to the provided writer.
func NewJSONOutput(w io.Writer) *JSONOutput {
	return &JSONOutput{Writer: w}
}

type jsonTimecode struct {
	Timecode   string  `json:"timecode"`
	Hours      int     `json:"hours"`
	Minutes    int     `json:"minutes"`
	Seconds    int     `json:"seconds"`
	Frames     int     `json:"frames"`
	DropFrame  bool    `json:"dropFrame"`
	ColorFrame bool    `json:"colorFrame"`
	FrameRate  float64 `json:"frameRate"`
	UserBits   string  `json:"userBits"`
	Timestamp  string  `json:"timestamp"`
}

// Write serializes the timecode to JSON and writes it.
func (j *JSONOutput) Write(tc ltc.Timecode) error {
	if j.Writer == nil {
		return fmt.Errorf("JSON output writer is nil")
	}
	jt := jsonTimecode{
		Timecode:   tc.String(),
		Hours:      tc.Hours,
		Minutes:    tc.Minutes,
		Seconds:    tc.Seconds,
		Frames:     tc.Frames,
		DropFrame:  tc.DropFrame,
		ColorFrame: tc.ColorFrame,
		FrameRate:  tc.FrameRate,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
	}

	if len(tc.UserBits) > 0 {
		jt.UserBits = fmt.Sprintf("%02X%02X%02X%02X%02X%02X%02X%02X",
			tc.UserBits[0], tc.UserBits[1], tc.UserBits[2], tc.UserBits[3],
			tc.UserBits[4], tc.UserBits[5], tc.UserBits[6], tc.UserBits[7])
	}

	data, err := json.Marshal(jt)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON output: %w", err)
	}

	if _, err := j.Writer.Write(data); err != nil {
		return fmt.Errorf("failed to write JSON output: %w", err)
	}
	if _, err := j.Writer.Write([]byte("\n")); err != nil {
		return fmt.Errorf("failed to write JSON output newline: %w", err)
	}
	return nil
}

// Close is a no-op for JSONOutput.
func (j *JSONOutput) Close() error {
	return nil
}
