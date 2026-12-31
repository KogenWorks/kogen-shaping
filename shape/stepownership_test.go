package shape

import "testing"

func TestScopedStepPath(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"features/steps/alpha__steps.js", true},
		{"features/steps/alpha__.js", false},
		{"features/steps/steps.js", false},
		{"features/steps/beta__steps.js", false},
		{"features/steps/nested/alpha__steps.js", false},
	} {
		if got := scopedStepPath("features/steps", "alpha", tc.path); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestScopedStepPathHelperDir(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"features/steps/alpha__driver/main.go", true},
		{"features/steps/alpha__driver/sub/dir/x.txt", true},
		{"features/steps/alpha__driver/", false},
		{"features/steps/alpha__driver", false},
		{"features/steps/alpha__/main.go", false},
		{"features/steps/alpha__driver/../x.go", false},
		{"features/steps/alpha__driver//x.go", false},
		{"features/steps/alpha__driver/./x.go", false},
		{"features/steps/beta__driver/main.go", false},
		{"features/steps/driver/main.go", false},
		{"features/steps/nested/alpha__driver/main.go", false},
		{"features/other/alpha__driver/main.go", false},
		{"alpha__driver/main.go", false},
	} {
		if got := scopedStepPath("features/steps", "alpha", tc.path); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.path, got, tc.want)
		}
	}
	if scopedStepPath("", "alpha", "alpha__driver/main.go") {
		t.Error("a helper without a configured steps folder was accepted")
	}
}
