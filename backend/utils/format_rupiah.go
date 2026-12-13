package utils

import (
	"fmt"
	"math"
	"strings"
)

func FormatRupiah(nominal float64) string {
	isNegative := nominal < 0
	angka := int64(math.Round(math.Abs(nominal)))

	str := fmt.Sprintf("%d", angka)
	n := len(str)
	if n <= 3 {
		if isNegative {
			return "-Rp " + str
		}
		return "Rp " + str
	}

	var b strings.Builder
	sisa := n % 3
	if sisa > 0 {
		b.WriteString(str[:sisa])
	}

	for i := sisa; i < n; i += 3 {
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(str[i : i+3])
	}

	if isNegative {
		return "-Rp " + b.String()
	}
	return "Rp " + b.String()
}
