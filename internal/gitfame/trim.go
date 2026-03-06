package gitfame

import "strings"

func ishash(s string) bool {
	if len(s) != 40 {
		return false
	}

	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}

	return true
}

func trimNonEmpty(ss []string) []string {
	r := make([]string, 0, len(ss))
	for _, x := range ss {
		x = strings.TrimSpace(x)
		if x != "" {
			r = append(r, x)
		}
	}

	return r
}
