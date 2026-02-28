package output

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"goltclib/internal/ltc"
	"net"
)

// OSCConfig configures OSC output.
type OSCConfig struct {
	Address string
	Host    string
	Port    int
}

// OSCOutput sends timecode updates via OSC over UDP.
type OSCOutput struct {
	conn   *net.UDPConn
	config OSCConfig
}

// encodeOSCMessage builds a binary OSC 1.0 message.
// Address pattern is null-terminated and padded to 4-byte boundary.
// Type tag string describes argument types.
// Arguments are big-endian, 4-byte aligned.
func encodeOSCMessage(address string, hours, minutes, seconds, frames, dropFrame int, frameRate float32) []byte {
	var buf bytes.Buffer

	// Address pattern (null-terminated, padded to 4 bytes)
	buf.WriteString(address)
	buf.WriteByte(0)
	for buf.Len()%4 != 0 {
		buf.WriteByte(0)
	}

	// Type tag string: ,iiiiiif followed by null + padding
	buf.WriteString(",iiiiif")
	buf.WriteByte(0)
	// Already 8 bytes (,iiiiif\0), which is 4-byte aligned

	// Arguments (big-endian int32 and float32)
	binary.Write(&buf, binary.BigEndian, int32(hours))
	binary.Write(&buf, binary.BigEndian, int32(minutes))
	binary.Write(&buf, binary.BigEndian, int32(seconds))
	binary.Write(&buf, binary.BigEndian, int32(frames))
	binary.Write(&buf, binary.BigEndian, int32(dropFrame))
	binary.Write(&buf, binary.BigEndian, frameRate)

	return buf.Bytes()
}

// NewOSCOutput creates a new OSCOutput instance.
func NewOSCOutput(config OSCConfig) (*OSCOutput, error) {
	addrStr := fmt.Sprintf("%s:%d", config.Host, config.Port)
	addr, err := net.ResolveUDPAddr("udp", addrStr)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve OSC address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial OSC: %w", err)
	}

	return &OSCOutput{
		conn:   conn,
		config: config,
	}, nil
}

// Write sends a timecode update as an OSC message.
func (o *OSCOutput) Write(tc ltc.Timecode) error {
	if o.conn == nil {
		return fmt.Errorf("OSC output is not initialized")
	}
	oscAddr := o.config.Address
	if oscAddr == "" {
		oscAddr = "/timecode"
	}

	dropFrame := 0
	if tc.DropFrame {
		dropFrame = 1
	}

	msg := encodeOSCMessage(oscAddr, tc.Hours, tc.Minutes, tc.Seconds, tc.Frames, dropFrame, float32(tc.FrameRate))
	if _, err := o.conn.Write(msg); err != nil {
		return fmt.Errorf("failed to write OSC message: %w", err)
	}
	return nil
}

// Close closes the OSC output connection.
func (o *OSCOutput) Close() error {
	if o.conn != nil {
		return o.conn.Close()
	}
	return nil
}
