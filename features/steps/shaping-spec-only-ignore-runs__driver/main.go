package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-shaping/shape"
)

func main() {
	root, command := os.Args[1], os.Args[2]
	s := &sys.Session{Stdout: os.Stdout, Stderr: os.Stderr, Env: os.Environ(), Cwd: root}
	switch command {
	case "preflight":
		if _, err := shape.Preflight(context.Background(), s, shape.PreflightInput{Project: root, Slug: "fixture", JSON: true}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	case "approve":
		_, err := shape.Approve(context.Background(), s, shape.ApproveInput{Project: root, Slug: "fixture"})
		var e *sys.Error
		if !errors.As(err, &e) {
			fmt.Fprintln(os.Stderr, "got", err, "want a refusal")
			os.Exit(2)
		}
		fmt.Println(strings.Join(e.Lines, "\n"))
	default:
		os.Exit(2)
	}
}
