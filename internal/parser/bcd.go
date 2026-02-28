package parser

// DecodeBCD decodes BCD from separate units and tens bit slices.
// Returns the decoded value and a boolean indicating if the BCD was valid.
func DecodeBCD(units []int, tens []int) (int, bool) {
	if len(units) < 4 {
		return 0, false
	}

	u := units[0]*1 + units[1]*2 + units[2]*4 + units[3]*8

	t := 0
	for i := 0; i < len(tens); i++ {
		t += tens[i] * (1 << i)
	}

	// Validate BCD bounds
	if u > 9 {
		return t*10 + u, false
	}

	return t*10 + u, true
}

// EncodeBCD encodes a value into BCD bit fields.
func EncodeBCD(value int) []int {
	if value < 0 || value > 99 {
		return []int{0, 0, 0, 0, 0, 0, 0, 0}
	}

	units := value % 10
	tens := value / 10

	bits := make([]int, 8)
	bits[0] = units & 1
	bits[1] = (units >> 1) & 1
	bits[2] = (units >> 2) & 1
	bits[3] = (units >> 3) & 1
	bits[4] = tens & 1
	bits[5] = (tens >> 1) & 1
	bits[6] = (tens >> 2) & 1
	bits[7] = (tens >> 3) & 1

	return bits
}

// ValidateBCD validates BCD bits using DecodeBCD.
func ValidateBCD(bits []int) bool {
	if len(bits) < 8 {
		return false
	}
	_, valid := DecodeBCD(bits[0:4], bits[4:8])
	return valid
}
