package parser

import (
	"goltclib/internal/ltc"
	"testing"
)

func TestDecodeBCD(t *testing.T) {
	tests := []struct {
		bits []int
		want int
	}{
		{[]int{0, 0, 0, 0, 0, 0, 0, 0}, 0},
		{[]int{1, 0, 0, 0, 0, 0, 0, 0}, 1},
		{[]int{0, 1, 0, 0, 0, 0, 0, 0}, 2},
		{[]int{1, 1, 0, 0, 0, 0, 0, 0}, 3},
		{[]int{0, 0, 1, 0, 0, 0, 0, 0}, 4},
		{[]int{0, 0, 0, 0, 1, 0, 0, 0}, 10},
		{[]int{0, 0, 0, 0, 0, 1, 0, 0}, 20},
		{[]int{0, 0, 0, 0, 0, 0, 1, 0}, 40},
		{[]int{0, 0, 0, 0, 0, 0, 0, 1}, 80},
		{[]int{1, 0, 0, 1, 1, 0, 0, 1}, 99},
	}

	for _, tt := range tests {
		got, ok := DecodeBCD(tt.bits[0:4], tt.bits[4:8])
		if !ok {
			t.Fatalf("DecodeBCD(%v) returned invalid BCD", tt.bits)
		}
		if got != tt.want {
			t.Errorf("DecodeBCD(%v) = %d, want %d", tt.bits, got, tt.want)
		}
	}
}

func TestEncodeBCD(t *testing.T) {
	tests := []int{0, 1, 10, 25, 59, 99}

	for _, v := range tests {
		bits := EncodeBCD(v)
		got, ok := DecodeBCD(bits[0:4], bits[4:8])
		if !ok {
			t.Fatalf("DecodeBCD(%v) returned invalid BCD", bits)
		}
		if got != v {
			t.Errorf("EncodeBCD(%d) = %v, decode gives %d", v, bits, got)
		}
	}
}

func TestFrameParser_Parse(t *testing.T) {
	p := NewFrameParser()

	frame := make([]int, 80)

	frame[0] = 1
	frame[1] = 0
	frame[2] = 0
	frame[3] = 0
	frame[4] = 0
	frame[5] = 0
	frame[6] = 0
	frame[7] = 0

	frame[8] = 0
	frame[9] = 0
	frame[10] = 0
	frame[11] = 0

	frame[16] = 1
	frame[17] = 0
	frame[18] = 0
	frame[19] = 0
	frame[20] = 0
	frame[21] = 0
	frame[22] = 0
	frame[23] = 0

	frame[32] = 1
	frame[33] = 0
	frame[34] = 0
	frame[35] = 0
	frame[36] = 0
	frame[37] = 0
	frame[38] = 0
	frame[39] = 0

	frame[48] = 1
	frame[49] = 0
	frame[50] = 0
	frame[51] = 0
	frame[52] = 0
	frame[53] = 0
	frame[54] = 0
	frame[55] = 0

	tc := p.Parse(frame)

	if tc.Frames != 1 {
		t.Errorf("expected Frames=1, got %d", tc.Frames)
	}
	if tc.Seconds != 1 {
		t.Errorf("expected Seconds=1, got %d", tc.Seconds)
	}
	if tc.Minutes != 1 {
		t.Errorf("expected Minutes=1, got %d", tc.Minutes)
	}
	if tc.Hours != 1 {
		t.Errorf("expected Hours=1, got %d", tc.Hours)
	}
	if !tc.Valid {
		t.Error("expected Valid=true")
	}
}

func TestFrameParser_SetStandard(t *testing.T) {
	p := NewFrameParser()

	p.SetStandard(TV625_50)
	if p.GetStandard() != TV625_50 {
		t.Errorf("expected TV625_50")
	}

	p.SetStandard(TVFILM_24)
	if p.GetStandard() != TVFILM_24 {
		t.Errorf("expected TVFILM_24")
	}
}

func TestTimecode_IsValid(t *testing.T) {
	tc := ltc.Timecode{
		Hours:   12,
		Minutes: 30,
		Seconds: 45,
		Frames:  10,
	}

	if !IsValidTimecode(tc) {
		t.Error("expected valid timecode")
	}

	tc.Hours = 24
	if IsValidTimecode(tc) {
		t.Error("expected invalid (hours=24)")
	}
}

func TestTimecode_IsDropFrameCompatible(t *testing.T) {
	tc := ltc.Timecode{
		FrameRate: ltc.FrameRate30,
		Frames:    10,
	}

	if !IsDropFrameCompatible(tc) {
		t.Error("expected drop-frame compatible")
	}

	tc.FrameRate = ltc.FrameRate25
	if IsDropFrameCompatible(tc) {
		t.Error("expected not drop-frame compatible at 25fps")
	}
}

func TestExtractUserBits(t *testing.T) {
	frame := make([]int, 80)

	frame[4] = 1
	frame[5] = 0
	frame[6] = 0
	frame[7] = 0
	frame[0] = 0
	frame[1] = 0
	frame[2] = 0
	frame[3] = 0

	frame[12] = 1
	frame[13] = 0
	frame[14] = 0
	frame[15] = 0
	frame[8] = 0
	frame[9] = 0
	frame[10] = 0
	frame[11] = 0

	userBits := extractUserBits(frame)

	if userBits[0] != 1 {
		t.Errorf("expected userBits[0]=1, got %d", userBits[0])
	}
	if userBits[1] != 1 {
		t.Errorf("expected userBits[1]=1, got %d", userBits[1])
	}
}

func TestFrameParser_Validate(t *testing.T) {
	p := NewFrameParser()

	shortFrame := make([]int, 40)
	err := p.Validate(shortFrame)
	if err == nil {
		t.Error("expected error for short frame")
	}

	validFrame := make([]int, 80)
	err = p.Validate(validFrame)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
