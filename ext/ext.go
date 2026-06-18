package ext

import (
	"strings"
)

func (i int) Square() int {
	return i * i
}

func (i int) IsEven() bool {
	return i % 2 == 0
}

func (s string) WordCount() int {
	words := strings.Fields(s)
	if len(words) == 0 {
		return 0
	}
	return len(words)
}

func (s string) Truncate(n int = 40, suffix string = "...") string {
	if len(s) <= n {
		return s
	}
	return s[:n-len(suffix)] + suffix
}
