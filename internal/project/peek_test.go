package project

import "testing"

func TestSameRepo(t *testing.T) {
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"https://github.com/Polarity-Dev/mestiere.git", "git@github.com:polarity-dev/mestiere", true},
		{"ssh://git@github.com/polarity-dev/mestiere.git", "https://github.com/polarity-dev/mestiere/", true},
		{"/srv/registry/", "/srv/registry.git", true},
		{"https://github.com/polarity-dev/mestiere", "https://github.com/polarity-dev/other", false},
		{"/srv/Registry", "/srv/registry", false},
	} {
		if got := sameRepo(c.a, c.b); got != c.same {
			t.Errorf("sameRepo(%q, %q) = %v", c.a, c.b, got)
		}
	}
}
