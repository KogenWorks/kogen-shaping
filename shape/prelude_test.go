package shape

import "testing"

func TestPreludeText(t *testing.T) {
	const head = "# Repository prelude\n\nTracked files, already listed for you: root files by name, then directories to depth 2 with their file counts.\n"
	for _, tc := range []struct {
		name    string
		tracked []string
		want    string
	}{
		{"empty", nil, head},
		{"root files sorted", []string{"b", "a"}, head + "a\nb\n"},
		{"deep directories folded", []string{"z.go", "src/a/b/c.go", "src/d.go"}, head + "z.go\nsrc/ 2\nsrc/a/ 1\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := preludeText(tc.tracked); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
