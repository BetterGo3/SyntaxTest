package overload

import (
	"fmt"
	"strconv"
	"strings"
)

func Format(v int) string {
	return strconv.Itoa(v)
}

func Format(v int64) string {
	return strconv.FormatInt(v, 10)
}

func Format(v float64, decimals int = 2) string {
	return fmt.Sprintf("%.*f", decimals, v)
}

func Format(v string, upper bool = false) string {
	if upper {
		return strings.ToUpper(v)
	}
	return v
}

func Sum(a int) int {
	return a
}

func Sum(a, b int) int {
	return a + b
}

func Sum(a, b, c int) int {
	return a + b + c
}

func Describe(label string, value int) string {
	return label + ": " + Format(value)
}

func Describe(label string, value string, quoted bool = true) string {
	if quoted {
		return label + ": \"" + value + "\""
	}
	return label + ": " + value
}
