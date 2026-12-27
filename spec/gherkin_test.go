//go:build spec

package spec

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

type scenario struct {
	id, name string
	steps    []step
}

type step struct{ keyword, text string }

type boundStep struct {
	step    step
	binding int
	args    []string
}

var (
	tagLine  = regexp.MustCompile(`^@([A-Z]+-[0-9]+)$`)
	stepLine = regexp.MustCompile(`^(Given|When|Then|And) (.+)$`)
	proseID  = regexp.MustCompile(`@[A-Z]+-[0-9]+`)
)

func parseFeature(path string) ([]scenario, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var out []scenario
	id, feature := "", false
	lines := bufio.NewScanner(file)
	for n := 1; lines.Scan(); n++ {
		line := strings.TrimSpace(lines.Text())
		switch {
		case line == "":
		case strings.HasPrefix(line, "Feature: ") && !feature:
			feature = true
		case tagLine.MatchString(line) && feature && id == "":
			id = tagLine.FindStringSubmatch(line)[1]
		case strings.HasPrefix(line, "Scenario: ") && id != "":
			out = append(out, scenario{id: id, name: strings.TrimPrefix(line, "Scenario: ")})
			id = ""
		case stepLine.MatchString(line) && len(out) > 0 && id == "":
			m := stepLine.FindStringSubmatch(line)
			out[len(out)-1].steps = append(out[len(out)-1].steps, step{m[1], m[2]})
		default:
			return nil, fmt.Errorf("%s:%d: cannot parse %q", path, n, line)
		}
	}
	return out, lines.Err()
}

func loadScenarios() ([]scenario, error) {
	paths, err := filepath.Glob("features/*.feature")
	if err != nil {
		return nil, err
	}
	var all []scenario
	ids := map[string]bool{}
	for _, path := range paths {
		scenarios, err := parseFeature(path)
		if err != nil {
			return nil, err
		}
		for _, sc := range scenarios {
			then := false
			for _, st := range sc.steps {
				then = then || st.keyword == "Then"
			}
			if !then {
				return nil, fmt.Errorf("@%s has no Then step", sc.id)
			}
			if ids[sc.id] {
				return nil, fmt.Errorf("@%s is declared twice", sc.id)
			}
			ids[sc.id] = true
		}
		all = append(all, scenarios...)
	}
	promised, err := filepath.Glob("prose/*.md")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, path := range promised {
		text, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		for _, id := range proseID.FindAllString(string(text), -1) {
			seen[strings.TrimPrefix(id, "@")] = true
		}
	}
	var drift []string
	for id := range ids {
		if !seen[id] {
			drift = append(drift, "scenario without a promise: @"+id)
		}
	}
	for id := range seen {
		if !ids[id] {
			drift = append(drift, "promise without a scenario: @"+id)
		}
	}
	if len(drift) > 0 {
		sort.Strings(drift)
		return nil, fmt.Errorf("%s", strings.Join(drift, "; "))
	}
	return all, nil
}

type binding struct {
	pattern *regexp.Regexp
	run     func(*world, []string)
	starts  bool
}

func bind(pattern string, run func(*world, []string)) binding {
	return binding{pattern: regexp.MustCompile("^" + pattern + "$"), run: run}
}

func start(pattern string, run func(*world, []string)) binding {
	b := bind(pattern, run)
	b.starts = true
	return b
}

func TestSpec(t *testing.T) {
	scenarios, err := loadScenarios()
	if err != nil {
		t.Fatal(err)
	}
	sort.SliceStable(scenarios, func(i, j int) bool {
		return scenarios[i].id == "MOD-1" && scenarios[j].id != "MOD-1"
	})
	all := bindings()
	used := make([]bool, len(all))
	bound := make([][]boundStep, len(scenarios))
	for si, sc := range scenarios {
		steps := make([]boundStep, len(sc.steps))
		for sj, st := range sc.steps {
			found, args := -1, []string(nil)
			for i, b := range all {
				if m := b.pattern.FindStringSubmatch(st.text); m != nil {
					if found >= 0 {
						t.Fatalf("step %q matches two bindings", st.text)
					}
					found, args = i, m[1:]
				}
			}
			if found < 0 {
				t.Fatalf("unbound step: %q", st.text)
			}
			used[found] = true
			steps[sj] = boundStep{step: st, binding: found, args: args}
		}
		bound[si] = steps
	}
	for i, ok := range used {
		if !ok {
			t.Fatalf("unused binding: %s", all[i].pattern)
		}
	}
	for si, sc := range scenarios {
		var parts [][]boundStep
		for _, bs := range bound[si] {
			if len(parts) == 0 || all[bs.binding].starts {
				parts = append(parts, nil)
			}
			parts[len(parts)-1] = append(parts[len(parts)-1], bs)
		}
		t.Run(sc.id, func(t *testing.T) {
			t.Parallel()
			for i, steps := range parts {
				t.Run(fmt.Sprint(i+1), func(t *testing.T) {
					t.Parallel()
					w := &world{t: t}
					for _, bs := range steps {
						all[bs.binding].run(w, bs.args)
						if t.Failed() {
							t.Fatalf("@%s %q failed at: %s %s", sc.id, sc.name, bs.step.keyword, bs.step.text)
						}
					}
				})
			}
		})
	}
}
