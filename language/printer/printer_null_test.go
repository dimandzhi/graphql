package printer_test

// Tests of the fork's null literal.

import (
	"testing"

	"github.com/dimandzhi/graphql/language/printer"
)

func TestPrinter_PrintsNullValue(t *testing.T) {
	query := `query ($v: String = null) {
  f(a: null, l: [1, null], o: {x: null})
}
`
	printed := printer.Print(parse(t, query))
	if printed != query {
		t.Fatalf("want\n%s\ngot\n%s", query, printed)
	}
	// What is printed parses to the same document.
	if again := printer.Print(parse(t, printed.(string))); again != printed {
		t.Fatalf("printed again:\n%s\nwant\n%s", again, printed)
	}
}
