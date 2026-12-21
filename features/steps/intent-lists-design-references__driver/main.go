package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-shaping/shape"
	"github.com/KogenAI/kogen-verification/verify"
)

func main() {
	project := flag.String("project", "", "checkout")
	slug := flag.String("slug", "", "slug")
	flag.Parse()
	if *project == "" || *slug == "" {
		fmt.Fprintln(os.Stderr, "usage: approve-driver --project <checkout> --slug <slug>")
		os.Exit(2)
	}
	s := sys.New()
	s.Stdout = os.Stdout
	s.Stderr = os.Stderr
	code, err := shape.Approve(context.Background(), s, shape.ApproveInput{
		Project: *project,
		Slug:    *slug,
		Tools: verify.Tools{
			Node:     s.Getenv("KOGEN_NODE"),
			Quint:    s.Getenv("KOGEN_QUINT"),
			Cucumber: s.Getenv("KOGEN_CUCUMBER"),
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}
