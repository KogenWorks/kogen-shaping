package shape

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestShapePhaseKnowledgeReachesProvider(t *testing.T) {
	parallel(t)
	for _, present := range []bool{false, true} {
		name := "absent"
		if present {
			name = "present"
		}
		t.Run(name, func(t *testing.T) {
			parallel(t)
			f := newShpFx(t, shpSubmit("c1", shpFiles()), shpAck("c2"))
			const request = "Add calc.is_even(n)."
			const knowledge = "Constitution: Keep the user in control.\nRoadmap: Ship the small calculator first.\nBrand: Clear, calm language — café.\nEnd of Shape knowledge.\n"
			const heading = "# Knowledge for the Shape phase\n\n"
			f.write(".kogen/local/knowledge/build.md", "BUILD-ONLY-KNOWLEDGE")
			f.write(".kogen/local/knowledge/review.md", "REVIEW-ONLY-KNOWLEDGE")
			if present {
				f.write(".kogen/local/knowledge/shape.md", knowledge)
			}
			if exit, err := f.shape(request); err != nil || exit != 0 {
				t.Fatalf("exit %d, err %v\nstdout: %s\nstderr: %s", exit, err, f.Stdout, f.Stderr)
			}
			shpEq(t, "published intent", f.read(".kogen/intents/is-even/intent.md"), shpScopedIntentMD)
			body := shpBody(f.Prov.requests()[0])
			shpContains(t, "request", body, "# Request\n\n"+request)
			if present {
				shpContains(t, "full knowledge followed by separate request section", body, heading+knowledge+"\n\n# Request\n\n"+request)
			} else if strings.Contains(body, heading) {
				t.Fatal("absent knowledge must not add a heading")
			}
			for _, other := range []string{"BUILD-ONLY-KNOWLEDGE", "REVIEW-ONLY-KNOWLEDGE"} {
				if strings.Contains(body, other) {
					t.Fatalf("provider received neighboring phase knowledge %q", other)
				}
			}
		})
	}
}

func TestRetiredStudioRulesIgnoredAndKnowledgeDelivered(t *testing.T) {
	parallel(t)
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)

	rulesYAML := "version: 1\nurl: " + srv.URL + "\nworkspace_id: w\nproduct_id: p\nrepo: r\ntoken_env: KOGEN_TEST_STUDIO_TOKEN\non_unavailable: unavailable\n"
	const knowledge = "r1\n"

	writeRulesAndKnowledge := func(t *testing.T, f *shpFx) {
		t.Helper()
		f.write(".kogen/studio-rules.yaml", rulesYAML)
		f.git("add", ".kogen/studio-rules.yaml")
		f.git("commit", "-qm", "studio rules")
		f.write(".kogen/local/knowledge/shape.md", knowledge)
	}
	assertNoCache := func(t *testing.T, root string) {
		t.Helper()
		if _, err := os.Lstat(filepath.Join(root, ".kogen/local/studio-rules")); !os.IsNotExist(err) {
			t.Fatalf("studio-rules cache state = %v, want not exist", err)
		}
	}

	t.Run("initial shape and pending answers", func(t *testing.T) {
		f := newShpFx(t,
			shpSubmit("q1", map[string]any{"questions": []any{shpQuestion("What should is_even do?", "raise", "return false")}}),
			shpUI(1),
			shpSubmit("c1", shpFiles()),
			shpAck("c2"),
		)
		writeRulesAndKnowledge(t, f)
		f.Env = append(f.Env, "KOGEN_TEST_STUDIO_TOKEN=tok")
		if exit, err := f.shape("Add calc.is_even(n)."); err != nil || exit != 5 {
			t.Fatalf("initial shape: got exit %d, err %v, want exit 5, err nil", exit, err)
		}
		if exit, err := f.shape("1: a\n"); err != nil || exit != 0 {
			t.Fatalf("pending answers: got exit %d, err %v, want exit 0, err nil", exit, err)
		}
		assertNoCache(t, f.Root)
		reqs := f.Prov.requests()
		if len(reqs) < 2 {
			t.Fatalf("provider requests: got %d, want at least 2", len(reqs))
		}
		shpContains(t, "initial shape knowledge", shpBody(reqs[0]), "r1")
		sawAnswer := false
		for _, req := range reqs[1:] {
			body := shpBody(req)
			if strings.Contains(body, "1: raise") && strings.Contains(body, "r1") {
				sawAnswer = true
				break
			}
		}
		if !sawAnswer {
			t.Fatal("pending answers request did not carry r1 from shape.md")
		}
		if got := hits.Load(); got != 0 {
			t.Fatalf("studio rules HTTP requests: got %d, want 0", got)
		}
	})

	t.Run("refine", func(t *testing.T) {
		f := newRefFx(t, refOpts{approved: true, source: true}, refSubmit("same", refFeaturePath, shpFeature))
		writeRulesAndKnowledge(t, f.shpFx)
		f.Env = append(f.Env, "KOGEN_TEST_STUDIO_TOKEN=tok")
		f.newSession()
		exit, err := Shape(context.Background(), f.S, ShapeInput{
			Project: f.Root, Slug: shpSlug, Revise: f.hash0, Request: "Keep the existing package.",
			Tools: fixtureTools(f.S), Client: f.Client,
		})
		if exit != 0 || err != nil {
			t.Fatalf("refine: got exit %d, err %v, want exit 0, err nil", exit, err)
		}
		assertNoCache(t, f.Root)
		shpContains(t, "refine knowledge", shpBody(f.Prov.requests()[0]), "r1")
		if got := hits.Load(); got != 0 {
			t.Fatalf("studio rules HTTP requests: got %d, want 0", got)
		}
	})

	t.Run("prose request intent", func(t *testing.T) {
		f := newShpFx(t)
		writeRulesAndKnowledge(t, f)
		f.Env = append(f.Env, "KOGEN_TEST_STUDIO_TOKEN=tok")
		exit, err := f.shape(shapedRequest("Add calc.is_even(n)."))
		if exit != 0 || err != nil {
			t.Fatalf("prose request intent: got exit %d, err %v, want exit 0, err nil", exit, err)
		}
		assertNoCache(t, f.Root)
		if got := len(f.Prov.requests()); got != 0 {
			t.Fatalf("provider requests: got %d, want 0", got)
		}
		if got := hits.Load(); got != 0 {
			t.Fatalf("studio rules HTTP requests: got %d, want 0", got)
		}
	})
}
