package scule

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SplitByCase splits a string by the provided splitters
// (default: "-", "_", "/", ".", " "). It also splits on
// upper-to-lower and lower-to-upper case boundaries.
// Numbers are ignored for case changes.
//
// Case is preserved in the returned slice; splitter characters
// are omitted.
//
// Examples:
//
//	SplitByCase("foo-bar_baz") // ["foo", "bar", "baz"]
//	SplitByCase("fooBarBaz")   // ["foo", "Bar", "Baz"]
//	SplitByCase("FOOBar")      // ["FOO", "Bar"]
//	SplitByCase("foo123-bar")  // ["foo123", "bar"]
//
// Example with custom splitters:
//
//	SplitByCase("foo//Bar.fizBaz", "//", ".") // ["foo", "Bar", "fiz", "Baz"]
func SplitByCase(str string, splitters ...string) []string {
	if len(splitters) == 0 {
		splitters = []string{"-", "_", "/", ".", " "}
	}

	if len(str) == 0 {
		return nil
	}

	var parts []string
	builder := strings.Builder{}

	var previousWasUpper bool
	var previousWasSplitter bool

	// Try longer splitters first, so that "//" wins over "/"
	splitters = slices.Clone(splitters)
	slices.SortStableFunc(splitters, func(a, b string) int { return len(b) - len(a) })

	first := true
	for i := 0; i < len(str); {
		c, size := utf8.DecodeRuneInString(str[i:])
		isUpper := unicode.IsUpper(c)

		var splitter string
		for _, s := range splitters {
			if s != "" && strings.HasPrefix(str[i:], s) {
				splitter = s
				break
			}
		}

		atStart := first
		first = false

		// Splitter case
		if splitter != "" {
			i += len(splitter)
			parts = append(parts, builder.String())
			builder.Reset()

			previousWasUpper = false
			previousWasSplitter = true
			continue
		}

		i += size

		if !previousWasSplitter {
			// Rising edge case
			if !previousWasUpper && isUpper && !atStart {
				parts = append(parts, builder.String())

				builder.Reset()
				builder.WriteRune(c)

				previousWasUpper = isUpper
				previousWasSplitter = false
				continue
			}

			// Falling edge case
			if previousWasUpper && !isUpper && utf8.RuneCountInString(builder.String()) > 1 {
				s := []rune(builder.String())
				lastRune := s[len(s)-1]

				parts = append(parts, string(s[:len(s)-1]))

				builder.Reset()
				builder.WriteRune(lastRune)
				builder.WriteRune(c)

				previousWasUpper = isUpper
				previousWasSplitter = false
				continue
			}
		}

		// Normal character
		builder.WriteRune(c)
		previousWasUpper = isUpper
		previousWasSplitter = false
	}

	parts = append(parts, builder.String())
	return parts
}
