package util

import "strings"

const returnPathMax = 1024

func ReturnPath(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || len(path) > returnPathMax {
		return "/"
	}

	if strings.ContainsFunc(path, func(r rune) bool { return r == '\\' || r < ' ' || r == 0x7f }) {
		return "/"
	}

	return path
}
