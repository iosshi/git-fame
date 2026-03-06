package gitfame

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/configs"
)

func loadLangExts(langs []string, errOut io.Writer) (map[string]bool, bool, error) {
	langs = trimNonEmpty(langs)
	if len(langs) == 0 {
		return map[string]bool{}, false, nil
	}

	var defs []langDef
	if err := json.Unmarshal(configs.LangExt, &defs); err != nil {
		fmt.Fprintln(errOut, err)
		return nil, false, err
	}

	reqLower := map[string]bool{}

	reqOrig := make([]string, 0, len(langs))
	for _, l := range langs {
		reqOrig = append(reqOrig, l)
		reqLower[strings.ToLower(l)] = true
	}

	foundLower := map[string]bool{}
	exts := map[string]bool{}
	use := false

	for _, d := range defs {
		nLower := strings.ToLower(strings.TrimSpace(d.Name))
		if !reqLower[nLower] {
			continue
		}

		foundLower[nLower] = true
		use = true

		for _, ex := range d.Extensions {
			ex = strings.TrimSpace(ex)
			if ex == "" {
				continue
			}

			if ex[0] != '.' {
				ex = "." + ex
			}

			exts[strings.ToLower(ex)] = true
		}
	}

	for _, orig := range reqOrig {
		if !foundLower[strings.ToLower(orig)] {
			fmt.Fprintln(errOut, "warning: unknown language", orig)
		}
	}

	return exts, use, nil
}
