package graphql_test

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// .version holds the fork's own version, added to the upstream version to give
// the release tag (scripts/release.sh, which also checks the tag).
func TestForkVersion(t *testing.T) {
	data, err := os.ReadFile(".version")
	if err != nil {
		t.Fatal(err)
	}
	version := strings.TrimSpace(string(data))
	match := regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`).FindStringSubmatch(version)
	if match == nil {
		t.Fatalf(".version: %q is not MAJOR.MINOR.PATCH", version)
	}
	major, _ := strconv.Atoi(match[1])
	minor, _ := strconv.Atoi(match[2])
	if major == 0 && minor == 0 {
		t.Fatalf(".version: %q is below 0.1.0", version)
	}
}
