package gitfame

import (
	"fmt"
	"io"
	"strings"
)

func getPacan(m map[string]*pacan, name string) *pacan {
	p := m[name]
	if p == nil {
		p = &pacan{
			name:    name,
			commits: make(map[string]struct{}),
			files:   make(map[string]struct{}),
		}
		m[name] = p
	}

	return p
}

func addEmptyFileStat(
	repo, rev, fn string,
	useCmtr bool,
	pacani map[string]*pacan,
	errOut io.Writer,
) error {
	logOut, err := gitLogOne(repo, rev, fn)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return err
	}

	parts := strings.Split(strings.TrimSpace(string(logOut)), "\x00")
	if len(parts) != 3 {
		return nil
	}

	h := parts[0]
	au := parts[1]
	cm := parts[2]

	name := au
	if useCmtr {
		name = cm
	}

	if name == "" || h == "" {
		return nil
	}

	p := getPacan(pacani, name)
	p.commits[h] = struct{}{}
	p.files[fn] = struct{}{}

	return nil
}

func addBlameStat(
	repo, rev, fn string,
	useCmtr bool,
	pacani map[string]*pacan,
	errOut io.Writer,
) error {
	otherOut, err := gitBlamePorcelain(repo, rev, fn)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return err
	}

	curHash := ""
	curAu := ""
	curCm := ""
	curLines := 0

	add := func() {
		if curHash == "" || curLines == 0 {
			return
		}

		name := curAu
		if useCmtr {
			name = curCm
		}

		if name == "" {
			return
		}

		p := getPacan(pacani, name)
		p.lines += curLines
		p.commits[curHash] = struct{}{}
		p.files[fn] = struct{}{}
	}

	lines := strings.Split(string(otherOut), "\n")
	for _, ln := range lines {
		if len(ln) == 0 {
			continue
		}

		if ln[0] == '\t' {
			curLines++
			continue
		}

		s := strings.SplitN(ln, " ", 4)
		if len(s) >= 3 && ishash(s[0]) {
			if curHash != "" {
				add()
			}

			curHash = s[0]
			curAu = ""
			curCm = ""
			curLines = 0

			continue
		}

		s = strings.SplitN(ln, " ", 2)
		k := s[0]

		val := ""
		if len(s) > 1 {
			val = s[1]
		}

		switch k {
		case "author":
			curAu = val
		case "committer":
			curCm = val
		}
	}

	if curHash != "" {
		add()
	}

	return nil
}

func analyzeFile(
	repo, rev, fn string,
	useCmtr bool,
	pacani map[string]*pacan,
	errOut io.Writer,
) error {
	content, err := gitCatFile(repo, rev, fn)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return err
	}

	if len(content) == 0 {
		return addEmptyFileStat(repo, rev, fn, useCmtr, pacani, errOut)
	}

	return addBlameStat(repo, rev, fn, useCmtr, pacani, errOut)
}
