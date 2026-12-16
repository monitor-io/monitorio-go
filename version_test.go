package monitorio

import (
	"regexp"
	"testing"
)

func TestVersionIsSemver(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(Version) {
		t.Fatalf("Version %q is not MAJOR.MINOR.PATCH", Version)
	}
}

func TestUserAgentCarriesVersion(t *testing.T) {
	re := regexp.MustCompile("^monitorio-go/" + regexp.QuoteMeta(Version) + `\ \(go/[^;]+; [a-z]+/[A-Za-z0-9_]+\)$`)
	if !re.MatchString(userAgent) {
		t.Fatalf("userAgent = %q", userAgent)
	}
}
