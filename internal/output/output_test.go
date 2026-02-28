package output

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"goltclib/internal/ltc"
	"math"
	"net"
	"strings"
	"testing"
	"time"
)

func TestJSONOutput_Write(t *testing.T) {
	buf := &bytes.Buffer{}
	j := NewJSONOutput(buf)

	tc := ltc.Timecode{
		Hours:     12,
		Minutes:   30,
		Seconds:   45,
		Frames:    24,
		DropFrame: false,
		FrameRate: ltc.FrameRate30,
		Valid:     true,
		UserBits:  [8]byte{0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48},
	}

	if err := j.Write(tc); err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}

	var result map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &result)
	if err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if result["hours"].(float64) != 12 {
		t.Errorf("expected hours=12, got %v", result["hours"])
	}
	if result["timecode"] != "12:30:45:24" {
		t.Errorf("expected timecode=12:30:45:24, got %v", result["timecode"])
	}
}

func TestSignalIndicator_Bar(t *testing.T) {
	tests := []struct {
		status ltc.SignalLevel
		want   string
	}{
		{ltc.SignalLevelNone, "░░░░░░░░░░"},
		{ltc.SignalLevelWeak, "███░░░░░░░"},
		{ltc.SignalLevelGood, "███████░░░"},
		{ltc.SignalLevelClipping, "██████████"},
	}

	for _, tt := range tests {
		si := &SignalIndicator{Status: tt.status}
		got := si.Bar()
		if got != tt.want {
			t.Errorf("SignalIndicator{status=%d}.Bar() = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestSignalIndicatorString(t *testing.T) {
	tests := []struct {
		status ltc.SignalLevel
		want   string
	}{
		{ltc.SignalLevelNone, "No signal"},
		{ltc.SignalLevelWeak, "Weak"},
		{ltc.SignalLevelGood, "Good"},
		{ltc.SignalLevelClipping, "Clipping"},
	}

	for _, tt := range tests {
		si := SignalIndicator{Status: tt.status}
		got := si.String()
		if got != tt.want {
			t.Errorf("SignalIndicator{status=%d}.String() = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestOutputState_Display(t *testing.T) {
	state := NewOutputState()

	state.SignalValid = false
	if state.Display() != "--:--:--:--" {
		t.Error("expected --:--:--:-- when SignalValid=false")
	}

	state.SignalValid = true
	state.LastValid = ltc.Timecode{Hours: 12, Minutes: 30, Seconds: 45, Frames: 24, Valid: true}
	if state.Display() != "12:30:45:24" {
		t.Errorf("expected 12:30:45:24, got %s", state.Display())
	}
}

func TestFrameRateToByte(t *testing.T) {
	tests := []struct {
		fps  float64
		want byte
	}{
		{24.0, 0},
		{24.49, 0},
		{24.5, 1}, // >= 24.5, so it's 25fps
		{25.0, 1},
		{26.9, 1},
		{27.0, 2}, // >= 27.0 and < 29.985, so it's 29.97fps
		{29.5, 2},
		{29.97, 2},
		{29.6, 2},
		{29.984, 2},
		{29.985, 3}, // >= 29.985, so it's 30fps
		{29.99, 3},
		{30.0, 3},
		{60.0, 3},
	}

	for _, tt := range tests {
		got := frameRateToByte(tt.fps)
		if got != tt.want {
			t.Errorf("frameRateToByte(%v) = %d, want %d", tt.fps, got, tt.want)
		}
	}
}

func TestUDPOutput_WriteBinary(t *testing.T) {
	// Create a local UDP listener
	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to resolve UDP address: %v", err)
	}

	listener, err := net.ListenUDP("udp", addr)
	if err != nil {
		t.Fatalf("failed to listen on UDP: %v", err)
	}
	defer listener.Close()

	// Get the actual address the listener is on
	localAddr := listener.LocalAddr().(*net.UDPAddr)

	// Create UDP output targeting the listener
	output, err := NewUDPOutput(UDPConfig{
		Address: localAddr.String(),
		Format:  "binary",
	})
	if err != nil {
		t.Fatalf("failed to create UDP output: %v", err)
	}
	defer output.Close()

	// Create test timecode
	tc := ltc.Timecode{
		Hours:      10,
		Minutes:    30,
		Seconds:    45,
		Frames:     12,
		DropFrame:  true,
		ColorFrame: true,
		FrameRate:  ltc.FrameRate2997,
		Valid:      true,
	}

	// Send the timecode
	if err := output.Write(tc); err != nil {
		t.Fatalf("failed to write timecode: %v", err)
	}

	// Receive the data
	buf := make([]byte, 8)
	listener.SetReadDeadline(time.Now().Add(time.Second))
	n, _, err := listener.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("failed to read UDP data: %v", err)
	}

	if n != 8 {
		t.Fatalf("expected 8 bytes, got %d", n)
	}

	// Verify the binary format
	if buf[0] != 10 {
		t.Errorf("expected hours=10, got %d", buf[0])
	}
	if buf[1] != 30 {
		t.Errorf("expected minutes=30, got %d", buf[1])
	}
	if buf[2] != 45 {
		t.Errorf("expected seconds=45, got %d", buf[2])
	}
	if buf[3] != 12 {
		t.Errorf("expected frames=12, got %d", buf[3])
	}

	// Check flags: drop-frame (bit0) and color-frame (bit1)
	expectedFlags := byte(0x01 | 0x02)
	if buf[4] != expectedFlags {
		t.Errorf("expected flags=0x%02x, got 0x%02x", expectedFlags, buf[4])
	}

	// Check frame rate code: 2 = 29.97 fps
	if buf[5] != 2 {
		t.Errorf("expected frame rate code=2 (29.97fps), got %d", buf[5])
	}
}

func TestUDPOutput_WriteJSON(t *testing.T) {
	// Create a local UDP listener
	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to resolve UDP address: %v", err)
	}

	listener, err := net.ListenUDP("udp", addr)
	if err != nil {
		t.Fatalf("failed to listen on UDP: %v", err)
	}
	defer listener.Close()

	// Get the actual address
	localAddr := listener.LocalAddr().(*net.UDPAddr)

	// Create UDP output with default (JSON) format
	output, err := NewUDPOutput(UDPConfig{
		Address: localAddr.String(),
	})
	if err != nil {
		t.Fatalf("failed to create UDP output: %v", err)
	}
	defer output.Close()

	// Create test timecode
	tc := ltc.Timecode{
		Hours:     14,
		Minutes:   25,
		Seconds:   30,
		Frames:    15,
		DropFrame: false,
		FrameRate: ltc.FrameRate25,
		Valid:     true,
	}

	// Send the timecode
	if err := output.Write(tc); err != nil {
		t.Fatalf("failed to write timecode: %v", err)
	}

	// Receive the data
	buf := make([]byte, 1024)
	listener.SetReadDeadline(time.Now().Add(time.Second))
	n, _, err := listener.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("failed to read UDP data: %v", err)
	}

	// Parse JSON
	var result udpTimecodeJSON
	if err := json.Unmarshal(buf[:n], &result); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	// Verify fields
	if result.Timecode != "14:25:30:15" {
		t.Errorf("expected timecode=14:25:30:15, got %s", result.Timecode)
	}
	if result.Hours != 14 {
		t.Errorf("expected hours=14, got %d", result.Hours)
	}
	if result.Minutes != 25 {
		t.Errorf("expected minutes=25, got %d", result.Minutes)
	}
	if result.Seconds != 30 {
		t.Errorf("expected seconds=30, got %d", result.Seconds)
	}
	if result.Frames != 15 {
		t.Errorf("expected frames=15, got %d", result.Frames)
	}
	if result.DropFrame != false {
		t.Errorf("expected dropFrame=false, got %v", result.DropFrame)
	}
	if result.FrameRate != 25.0 {
		t.Errorf("expected frameRate=25.0, got %v", result.FrameRate)
	}
	if result.Timestamp == "" {
		t.Error("expected timestamp to be set")
	}
}

func TestOSCOutput_Write(t *testing.T) {
	// Create a local UDP listener
	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to resolve UDP address: %v", err)
	}

	listener, err := net.ListenUDP("udp", addr)
	if err != nil {
		t.Fatalf("failed to listen on UDP: %v", err)
	}
	defer listener.Close()

	// Get the actual address
	localAddr := listener.LocalAddr().(*net.UDPAddr)

	// Create OSC output targeting the listener
	output, err := NewOSCOutput(OSCConfig{
		Host:    "127.0.0.1",
		Port:    localAddr.Port,
		Address: "/timecode",
	})
	if err != nil {
		t.Fatalf("failed to create OSC output: %v", err)
	}
	defer output.Close()

	// Create test timecode
	tc := ltc.Timecode{
		Hours:     8,
		Minutes:   15,
		Seconds:   30,
		Frames:    20,
		DropFrame: true,
		FrameRate: ltc.FrameRate2997,
		Valid:     true,
	}

	// Send the timecode
	if err := output.Write(tc); err != nil {
		t.Fatalf("failed to write timecode: %v", err)
	}

	// Receive the data
	buf := make([]byte, 1024)
	listener.SetReadDeadline(time.Now().Add(time.Second))
	n, _, err := listener.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("failed to read UDP data: %v", err)
	}

	// Verify OSC message structure
	// Address pattern should be "/timecode\0" padded to 8 bytes
	expectedAddr := []byte("/timecode\x00\x00\x00")
	if !bytes.Equal(buf[:12], []byte("/timecode\x00\x00\x00")) {
		t.Errorf("expected address pattern /timecode padded, got %q", buf[:12])
	}
	_ = expectedAddr // silence unused warning if we change the approach

	// Check that first part is "/timecode\0"
	if string(buf[:10]) != "/timecode\x00" {
		t.Errorf("expected '/timecode\\0' at start, got %q", buf[:10])
	}

	// Find the type tag (starts with ',')
	var typeTagStart int
	for i := 0; i < n; i++ {
		if buf[i] == ',' {
			typeTagStart = i
			break
		}
	}

	if typeTagStart == 0 {
		t.Fatal("could not find type tag in OSC message")
	}

	// Verify type tag is ",iiiiif\0"
	if string(buf[typeTagStart:typeTagStart+8]) != ",iiiiif\x00" {
		t.Errorf("expected type tag ,iiiiif\\0, got %q", buf[typeTagStart:typeTagStart+8])
	}

	// Arguments start after type tag (already aligned to 4 bytes)
	argsStart := typeTagStart + 8

	// Read arguments as big-endian int32/float32
	hours := int32(binary.BigEndian.Uint32(buf[argsStart : argsStart+4]))
	minutes := int32(binary.BigEndian.Uint32(buf[argsStart+4 : argsStart+8]))
	seconds := int32(binary.BigEndian.Uint32(buf[argsStart+8 : argsStart+12]))
	frames := int32(binary.BigEndian.Uint32(buf[argsStart+12 : argsStart+16]))
	dropFrame := int32(binary.BigEndian.Uint32(buf[argsStart+16 : argsStart+20]))
	frameRateBits := binary.BigEndian.Uint32(buf[argsStart+20 : argsStart+24])
	frameRateFloat := math.Float32frombits(frameRateBits)

	if hours != 8 {
		t.Errorf("expected hours=8, got %d", hours)
	}
	if minutes != 15 {
		t.Errorf("expected minutes=15, got %d", minutes)
	}
	if seconds != 30 {
		t.Errorf("expected seconds=30, got %d", seconds)
	}
	if frames != 20 {
		t.Errorf("expected frames=20, got %d", frames)
	}
	if dropFrame != 1 {
		t.Errorf("expected dropFrame=1, got %d", dropFrame)
	}

	// Check frame rate (29.97 as float32)
	expectedRate := float32(29.97)
	if frameRateFloat != expectedRate {
		t.Errorf("expected frameRate=%v, got %v", expectedRate, frameRateFloat)
	}
}

func TestUDPOutput_CloseNil(t *testing.T) {
	u := &UDPOutput{}
	if err := u.Close(); err != nil {
		t.Errorf("expected nil error closing uninitialized UDPOutput, got %v", err)
	}
}

func TestOSCOutput_CloseNil(t *testing.T) {
	o := &OSCOutput{}
	if err := o.Close(); err != nil {
		t.Errorf("expected nil error closing uninitialized OSCOutput, got %v", err)
	}
}

func TestTerminalOutput_Close(t *testing.T) {
	var buf bytes.Buffer
	out := NewTerminalOutputWriter(&buf)
	out.Close()

	if !strings.Contains(buf.String(), ANSICursorOn) {
		t.Error("expected cursor-on escape sequence on close")
	}
}

func TestTerminalOutput_InvalidTimecode(t *testing.T) {
	var buf bytes.Buffer
	out := NewTerminalOutputWriter(&buf)

	tc := ltc.Timecode{Valid: false}
	out.Write(tc)

	output := buf.String()
	if !strings.Contains(output, "NO SYNC") {
		t.Errorf("expected 'NO SYNC' for invalid timecode, got: %s", output)
	}
}

func TestJSONOutput_NilWriter(t *testing.T) {
	j := &JSONOutput{Writer: nil}
	tc := ltc.Timecode{Hours: 1}
	err := j.Write(tc)
	if err == nil {
		t.Error("expected error when writer is nil")
	}
}

func TestTerminalOutput_WriteValid(t *testing.T) {
	var buf bytes.Buffer
	out := NewTerminalOutputWriter(&buf)

	tc := ltc.Timecode{
		Hours:     1,
		Minutes:   2,
		Seconds:   3,
		Frames:    4,
		FrameRate: ltc.FrameRate30,
		Valid:     true,
	}

	if err := out.Write(tc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "01:02:03:04") {
		t.Errorf("expected timecode in output, got: %s", output)
	}
	if !strings.Contains(output, "SMPTE LTC Decoder") {
		t.Errorf("expected header in output, got: %s", output)
	}
}

func TestTerminalOutput_WritePlain(t *testing.T) {
	var buf bytes.Buffer
	out := NewTerminalOutputWriter(&buf)
	out.useANSI = false

	tc := ltc.Timecode{
		Hours: 1, Minutes: 2, Seconds: 3, Frames: 4,
		Valid: true,
	}

	out.Write(tc)
	if !strings.Contains(buf.String(), "01:02:03:04") {
		t.Errorf("expected plain timecode, got: %s", buf.String())
	}
}

func TestTerminalOutput_WriteNoSync(t *testing.T) {
	var buf bytes.Buffer
	out := NewTerminalOutputWriter(&buf)

	tc := ltc.Timecode{Valid: false}
	out.Write(tc)

	if !strings.Contains(buf.String(), "NO SYNC") {
		t.Errorf("expected NO SYNC in output, got: %s", buf.String())
	}
}
