package common

func BoolToUint(b bool) uint16 {
	if b {
		return 1
	}
	return 0
}
