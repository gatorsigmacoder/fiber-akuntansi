package utils

import (
	"strings"
)

func SplitAndTrim(input, sep string) []string {
	parts := strings.Split(input, sep)
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
