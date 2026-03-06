package gitfame

import "sort"

func sortResults(res []authorResult, order string) {
	sort.Slice(res, func(i, j int) bool {
		a := res[i]
		b := res[j]

		if order == "lines" {
			if a.lines != b.lines {
				return a.lines > b.lines
			}

			if a.commits != b.commits {
				return a.commits > b.commits
			}

			if a.files != b.files {
				return a.files > b.files
			}

			return a.name < b.name
		}

		if order == "commits" {
			if a.commits != b.commits {
				return a.commits > b.commits
			}

			if a.lines != b.lines {
				return a.lines > b.lines
			}

			if a.files != b.files {
				return a.files > b.files
			}

			return a.name < b.name
		}

		if order == "files" {
			if a.files != b.files {
				return a.files > b.files
			}

			if a.lines != b.lines {
				return a.lines > b.lines
			}

			if a.commits != b.commits {
				return a.commits > b.commits
			}

			return a.name < b.name
		}

		return a.name < b.name
	})
}
