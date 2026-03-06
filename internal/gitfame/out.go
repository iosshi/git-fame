package gitfame

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"
)

func writeTabular(out io.Writer, res []authorResult) {
	w := tabwriter.NewWriter(out, 0, 0, 1, ' ', 0)
	fmt.Fprintln(w, "Name\tLines\tCommits\tFiles")

	for _, i := range res {
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\n", i.name, i.lines, i.commits, i.files)
	}

	w.Flush()
}

func writeCSV(out io.Writer, errOut io.Writer, res []authorResult) error {
	w := csv.NewWriter(out)

	_ = w.Write([]string{"Name", "Lines", "Commits", "Files"})
	for _, i := range res {
		_ = w.Write([]string{
			i.name,
			strconv.Itoa(i.lines),
			strconv.Itoa(i.commits),
			strconv.Itoa(i.files),
		})
	}

	w.Flush()

	if err := w.Error(); err != nil {
		fmt.Fprintln(errOut, err)
		return err
	}

	return nil
}

func writeJSON(out io.Writer, errOut io.Writer, res []authorResult) error {
	j := make([]jsonAuthor, 0, len(res))
	for _, i := range res {
		j = append(j, jsonAuthor{
			Name:    i.name,
			Lines:   i.lines,
			Commits: i.commits,
			Files:   i.files,
		})
	}

	b, err := json.Marshal(j)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return err
	}

	if _, err = out.Write(append(b, '\n')); err != nil {
		return err
	}

	return nil
}

func writeJSONLines(out io.Writer, errOut io.Writer, res []authorResult) error {
	for _, i := range res {
		j := jsonAuthor{
			Name:    i.name,
			Lines:   i.lines,
			Commits: i.commits,
			Files:   i.files,
		}

		b, err := json.Marshal(j)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return err
		}

		fmt.Fprintln(out, string(b))
	}

	return nil
}
