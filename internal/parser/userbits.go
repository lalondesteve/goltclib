package parser

func extractUserBits(frame []int) [8]byte {
	var userBits [8]byte

	userBitFields := []struct{ start, end int }{
		{4, 8},
		{12, 16},
		{20, 24},
		{28, 32},
		{36, 40},
		{44, 48},
		{52, 56},
		{60, 64},
	}

	for i, field := range userBitFields {
		if field.end <= len(frame) {
			bits := frame[field.start:field.end]
			val := bits[0]*1 + bits[1]*2 + bits[2]*4 + bits[3]*8
			userBits[i] = byte(val)
		}
	}

	return userBits
}

// EncodeUserBits converts 8 bytes into 32 user-bit values.
func EncodeUserBits(bits [8]byte) []int {
	result := make([]int, 0, 32)

	for _, b := range bits {
		result = append(result, int(b&1), int((b>>1)&1), int((b>>2)&1), int((b>>3)&1))
	}

	return result
}
