// Command driver prints what the resolved kogen-verification redactor makes of a text.
package main

import (
	"fmt"
	"os"

	"github.com/KogenAI/kogen-verification/verify"
)

// main takes one environment entry and one text, and gives the redactor no home directory.
func main() {
	fmt.Print(verify.NewRedactor([]string{os.Args[1]}, "").Redact(os.Args[2]))
}
