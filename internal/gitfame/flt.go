package gitfame

import (
	"path/filepath"
	"strings"
)

func normExtSet(exts []string) map[string]bool {
	m := map[string]bool{}

	for _, e := range exts {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}

		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}

		e = strings.ToLower(e)
		m[e] = true
	}

	return m
}

func allowByPatterns(fn string, rests, excls []string) bool {
	if len(rests) > 0 {
		ok := false

		for _, pat := range rests {
			pat = strings.TrimSpace(pat)
			if pat == "" {
				continue
			}

			m, _ := filepath.Match(pat, fn)
			if m {
				ok = true
				break
			}
		}

		if !ok {
			return false
		}
	}

	if len(excls) > 0 {
		for _, pat := range excls {
			pat = strings.TrimSpace(pat)
			if pat == "" {
				continue
			}

			m, _ := filepath.Match(pat, fn)
			if m {
				return false
			}
		}
	}

	return true
}

func allowByExt(
	fn string,
	allowedExts map[string]bool,
	allowedLangExts map[string]bool,
	useLangFilter bool,
) bool {
	ext := strings.ToLower(filepath.Ext(fn))

	if len(allowedExts) > 0 {
		if ext == "" || !allowedExts[ext] {
			return false
		}
	}

	if useLangFilter {
		if ext == "" || !allowedLangExts[ext] {
			return false
		}
	}

	return true
}
