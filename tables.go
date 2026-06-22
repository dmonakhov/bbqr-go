package bbqr

import "fmt"

// versionChars[v-1] = number of alphanumeric characters that fit in a QR symbol
// of version v at EC level L. This is pyqrcode's data_capacity[v]['L'][2], the
// exact table the reference implementation's version_to_chars() returns, and it
// matches the "Chars" column of the BBQr specification.
var versionChars = [40]int{
	25, 47, 77, 114, 154, 195, 224, 279, 335, 395,
	468, 535, 619, 667, 758, 854, 938, 1046, 1153, 1249,
	1352, 1460, 1588, 1704, 1853, 1990, 2132, 2223, 2369, 2520,
	2677, 2840, 3009, 3183, 3351, 3537, 3729, 3927, 4087, 4296,
}

// versionToChars returns the alphanumeric char capacity for QR version v (1..40).
func versionToChars(v int) (int, error) {
	if v < 1 || v > 40 {
		return 0, fmt.Errorf("bbqr: version %d out of range 1..40", v)
	}
	return versionChars[v-1], nil
}
