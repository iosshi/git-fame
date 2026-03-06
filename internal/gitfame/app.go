package gitfame

import (
	"fmt"
	"io"
)

func Run(o Options, out io.Writer, errOut io.Writer) error {
	if err := validateOrder(o.Order, errOut); err != nil {
		return err
	}

	if err := validateFormat(o.Format, errOut); err != nil {
		return err
	}

	allowedExts := normExtSet(o.Exts)

	allowedLangExts, useLangFilter, err := loadLangExts(o.Langs, errOut)
	if err != nil {
		return err
	}

	files, err := gitLsTree(o.Repo, o.Rev)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return err
	}

	pacani := make(map[string]*pacan)

	for _, fn := range files {
		if fn == "" {
			continue
		}

		if !allowByPatterns(fn, o.Rests, o.Excls) {
			continue
		}

		if !allowByExt(fn, allowedExts, allowedLangExts, useLangFilter) {
			continue
		}

		if err := analyzeFile(o.Repo, o.Rev, fn, o.UseCmtr, pacani, errOut); err != nil {
			return err
		}
	}

	res := make([]authorResult, 0, len(pacani))
	for _, p := range pacani {
		res = append(res, authorResult{
			name:    p.name,
			lines:   p.lines,
			commits: len(p.commits),
			files:   len(p.files),
		})
	}

	sortResults(res, o.Order)

	switch o.Format {
	case "tabular":
		writeTabular(out, res)
	case "csv":
		return writeCSV(out, errOut, res)
	case "json":
		return writeJSON(out, errOut, res)
	case "json-lines":
		return writeJSONLines(out, errOut, res)
	}

	return nil
}
