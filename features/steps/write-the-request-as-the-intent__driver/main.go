// Command driver calls the public Shape and Approve API for the acceptance of
// write-the-request-as-the-intent. It prints one JSON object on stdout.
package main

import (
	"context"
	"encoding/json"
	"os"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-shaping/shape"
	"github.com/KogenAI/kogen-verification/verify"
)

type outcome struct {
	Exit  int    `json:"exit"`
	Error string `json:"error"`
	Hash  string `json:"hash"`
}

func hash(root, slug string) (string, error) {
	cfg, err := project.LoadConfig(root)
	if err != nil {
		return "", err
	}
	baseline, err := project.Baseline(root, slug, cfg)
	if err != nil {
		return "", err
	}
	return project.Hash(root, baseline), nil
}

func run(op, root, slug, arg string) outcome {
	s := sys.New()
	// As kogen-shape does: the variable stays only in the session, so a child that still receives
	// it got it from Session.Env.
	if err := os.Unsetenv("KOGEN_SHAPE_REQUEST_INTENT"); err != nil {
		return outcome{Exit: 2, Error: err.Error()}
	}
	s.Stdout = os.Stderr
	tools := verify.Tools{Node: s.Getenv("KOGEN_NODE"), Quint: s.Getenv("KOGEN_QUINT"), Cucumber: s.Getenv("KOGEN_CUCUMBER")}
	var res outcome
	var err error
	switch op {
	case "hash":
		res.Hash, err = hash(root, slug)
	case "shape":
		res.Exit, err = shape.Shape(context.Background(), s, shape.ShapeInput{Project: root, Slug: slug, Request: arg, Tools: tools})
	case "approve":
		res.Exit, err = shape.Approve(context.Background(), s, shape.ApproveInput{Project: root, Slug: slug, Hash: arg, By: "Fixture <fixture@example.invalid>", Tools: tools})
	default:
		return outcome{Exit: 2, Error: "unknown operation " + op}
	}
	if err != nil {
		res.Error = err.Error()
	}
	return res
}

func main() {
	if len(os.Args) != 5 {
		os.Stderr.WriteString("usage: driver <operation> <project> <slug> <argument>\n")
		os.Exit(2)
	}
	if err := json.NewEncoder(os.Stdout).Encode(run(os.Args[1], os.Args[2], os.Args[3], os.Args[4])); err != nil {
		os.Exit(1)
	}
}
