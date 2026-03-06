package gitfame

import (
	"fmt"
	"io"
)

func validateOrder(order string, errOut io.Writer) error {
	if order != "lines" && order != "commits" && order != "files" {
		fmt.Fprintln(errOut, "invalid value for --order-by")
		return fmt.Errorf("invalid value for --order-by")
	}

	return nil
}

func validateFormat(frmt string, errOut io.Writer) error {
	if frmt != "tabular" && frmt != "csv" && frmt != "json" && frmt != "json-lines" {
		fmt.Fprintln(errOut, "invalid value for --format")
		return fmt.Errorf("invalid value for --format")
	}

	return nil
}
