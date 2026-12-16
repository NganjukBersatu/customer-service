package ticket

import "testing"

func TestInitialPriority(t *testing.T) {
	cases := map[string]string{
		"app_unusable":           "urgent",
		"partial_issue":          "medium",
		"question_or_suggestion": "low",
		"lainnya":                "",
	}
	for impact, want := range cases {
		if got, _ := initialPriority(impact); got != want {
			t.Errorf("initialPriority(%q) = %q, want %q", impact, got, want)
		}
	}
}