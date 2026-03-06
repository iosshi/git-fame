package gitfame

import (
	"fmt"
	"os/exec"
	"strings"
)

func gitLsTree(repo, rev string) ([]string, error) {
	cmd := exec.Command("git", "-C", repo, "ls-tree", "-r", "--name-only", rev)

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	raw := strings.Split(string(out), "\n")

	r := make([]string, 0, len(raw))
	for _, fn := range raw {
		if fn != "" {
			r = append(r, fn)
		}
	}

	return r, nil
}

func gitCatFile(repo, rev, fn string) ([]byte, error) {
	cmd := exec.Command("git", "-C", repo, "cat-file", "-p", fmt.Sprintf("%s:%s", rev, fn))
	return cmd.Output()
}

func gitLogOne(repo, rev, fn string) ([]byte, error) {
	cmd := exec.Command(
		"git",
		"-C",
		repo,
		"log",
		"-1",
		"--format=%H%x00%an%x00%cn",
		rev,
		"--",
		fn,
	)

	return cmd.Output()
}

func gitBlamePorcelain(repo, rev, fn string) ([]byte, error) {
	cmd := exec.Command("git", "-C", repo, "blame", "--line-porcelain", rev, "--", fn)
	return cmd.Output()
}
