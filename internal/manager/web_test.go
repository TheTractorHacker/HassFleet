package manager

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// quotedPlaceholders returns the '…' and "…" strings of a script that hold
// "${": only a `…` string fills that in, so these would be shown as they are.
func quotedPlaceholders(src string) (bad []string, ok bool) {
	// What can come before a regular expression rather than a division.
	beforeRegexp := regexp.MustCompile(`(^|[(,=:\[!&|?{};+\-*<>~^%]|\breturn|\btypeof)\s*$`)
	var open []int // braces open in each ${…} that is being read
	template := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if template {
			switch {
			case c == '\\':
				i++
			case c == '`':
				template = false
			case strings.HasPrefix(src[i:], "${"):
				open, template = append(open, 0), false
				i++
			}
			continue
		}
		switch {
		case strings.HasPrefix(src[i:], "//"):
			if n := strings.IndexByte(src[i:], '\n'); n >= 0 {
				i += n
			} else {
				i = len(src)
			}
		case strings.HasPrefix(src[i:], "/*"):
			n := strings.Index(src[i+2:], "*/")
			if n < 0 {
				return bad, false
			}
			i += n + 3
		case c == '"' || c == '\'':
			j := i + 1
			for j < len(src) && src[j] != c && src[j] != '\n' {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			if j >= len(src) || src[j] != c {
				return bad, false
			}
			if s := src[i : j+1]; strings.Contains(s, "${") {
				bad = append(bad, s)
			}
			i = j
		case c == '/' && beforeRegexp.MatchString(src[max(0, i-12):i]):
			class := false
			for i++; i < len(src) && src[i] != '\n' && (class || src[i] != '/'); i++ {
				switch src[i] {
				case '\\':
					i++
				case '[':
					class = true
				case ']':
					class = false
				}
			}
		case c == '`':
			template = true
		case c == '{' && len(open) > 0:
			open[len(open)-1]++
		case c == '}' && len(open) > 0:
			if open[len(open)-1] == 0 {
				open, template = open[:len(open)-1], true
			} else {
				open[len(open)-1]--
			}
		}
	}
	return bad, !template && len(open) == 0
}

// A "${brandHtml()}" in a quoted string reaches the page as those characters.
func TestScriptsHaveNoQuotedPlaceholders(t *testing.T) {
	if bad, ok := quotedPlaceholders("a(`x ${b ? \"c ${d}\" : `e ${f}`} \"${g}\"`, /[\"`]/, '//'); // \"${h}\""); !ok || len(bad) != 1 || bad[0] != `"c ${d}"` {
		t.Fatalf("the check itself: %v %q", ok, bad)
	}
	names, err := fs.Glob(webFS, "web/*.js")
	if err != nil || len(names) == 0 {
		t.Fatal(names, err)
	}
	for _, name := range names {
		raw, err := webFS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		bad, ok := quotedPlaceholders(string(raw))
		if !ok {
			t.Errorf("%s: the check lost its place; teach it what this script does", name)
		}
		for _, s := range bad {
			t.Errorf("%s: %s is not filled in; write it with backticks", name, s)
		}
	}
}
