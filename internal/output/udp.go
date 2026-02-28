package output

import (
	"encoding/json"
	"fmt"
	"goltclib/internal/ltc"
	"net"
	"time"
)

// UDPConfig configures UDP output.
type UDPConfig struct {
	Address string
	Format  string
}

// UDPOutput sends timecode updates over UDP.
type UDPOutput struct {
	conn   *net.UDPConn
	config UDPConfig
}

// udpTimecodeJSON is the JSON serialization format for UDP output.
type udpTimecodeJSON struct {
	Timecode  string  `json:"timecode"`
	Hours     int     `json:"hours"`
	Minutes   int     `json:"minutes"`
	Seconds   int     `json:"seconds"`
	Frames    int     `json:"frames"`
	DropFrame bool    `json:"dropFrame"`
	FrameRate float64 `json:"frameRate"`
	Timestamp string  `json:"timestamp"`
}

// frameRateToByte encodes a frame rate as a single byte identifier.
func frameRateToByte(fps float64) byte {
	switch {
	case fps < 24.5:
		return 0 // 24 fps
	case fps < 27.0:
		return 1 // 25 fps
	case fps < 29.985:
		return 2 // 29.97 fps
	default:
		return 3 // 30 fps
	}
}

// NewUDPOutput creates a new UDPOutput instance.
func NewUDPOutput(config UDPConfig) (*UDPOutput, error) {
	addr, err := net.ResolveUDPAddr("udp", config.Address)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve UDP address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial UDP: %w", err)
	}

	return &UDPOutput{
		conn:   conn,
		config: config,
	}, nil
}

// Write sends a timecode update in the configured format.
func (u *UDPOutput) Write(tc ltc.Timecode) error {
	if u.conn == nil {
		return fmt.Errorf("UDP output is not initialized")
	}
	if u.config.Format == "binary" {
		return u.writeBinary(tc)
	}
	return u.writeJSON(tc)
}

func (u *UDPOutput) writeBinary(tc ltc.Timecode) error {
	// Binary payload format (8 bytes):
	//   [0] hours   [1] minutes   [2] seconds   [3] frames
	//   [4] flags (bit0=drop-frame, bit1=color-frame)
	//   [5] frame rate code (0=24, 1=25, 2=29.97, 3=30)
	//   [6-7] reserved
	buf := make([]byte, 8)

	buf[0] = byte(tc.Hours)
	buf[1] = byte(tc.Minutes)
	buf[2] = byte(tc.Seconds)
	buf[3] = byte(tc.Frames)

	flags := byte(0)
	if tc.DropFrame {
		flags |= 0x01
	}
	if tc.ColorFrame {
		flags |= 0x02
	}
	buf[4] = flags

	buf[5] = frameRateToByte(tc.FrameRate)

	if _, err := u.conn.Write(buf); err != nil {
		return fmt.Errorf("failed to write UDP binary payload: %w", err)
	}
	return nil
}

func (u *UDPOutput) writeJSON(tc ltc.Timecode) error {
	payload := udpTimecodeJSON{
		Timecode:  tc.String(),
		Hours:     tc.Hours,
		Minutes:   tc.Minutes,
		Seconds:   tc.Seconds,
		Frames:    tc.Frames,
		DropFrame: tc.DropFrame,
		FrameRate: tc.FrameRate,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal UDP JSON: %w", err)
	}
	if _, err := u.conn.Write(data); err != nil {
		return fmt.Errorf("failed to write UDP JSON payload: %w", err)
	}
	return nil
}

// Close closes the UDP output connection.
func (u *UDPOutput) Close() error {
	if u.conn != nil {
		return u.conn.Close()
	}
	return nil
}
