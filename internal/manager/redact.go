package manager

// Home Assistant's error messages, tracebacks and failure reasons quote what
// an integration was doing, often with its password or token in it. Staff and
// customers read them, and they go into the activity log and notifications, so
// what looks like a secret is taken out first. This works on patterns: it
// finds the usual shapes, not every secret there could be.

import (
	"regexp"
	"strings"
	"unicode"
)

const redacted = "[hidden]"

// quoted is a value in quotes, which may hold its own quote after a backslash.
// The plain form is for one that ends in a backslash.
const quoted = `"(?:\\.|[^"\\\n])*"|"[^"\n]*"|'(?:\\.|[^'\\\n])*'|'[^'\n]*'`

// nextField is where an unquoted value ends at a comma: before the next
// "name=" or "name:", or at the end. A comma inside a password goes with it.
var nextField = regexp.MustCompile(`,(?:[A-Za-z0-9_.-]+[=:]|,|$)`)

var (
	privateKeys = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$)`)
	// Bearer and Basic, and the other ways an Authorization header is written.
	authSchemes = regexp.MustCompile(`(?i)\b(bearer|basic|authorization["']?\s*[:=]\s*["']?(?:token|apikey))([ \t]+)([A-Za-z0-9._~+/=-]{6,})`)
	// A password in a URL may hold / ? and #, as cameras' stream addresses often
	// do. It takes a colon after the user name, see urlPort.
	urlPasswords = regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*://)([^\s/?#"'<>@:\[\]]*):([^\s"'<>]*)@`)
	// What follows that colon in an address with a port and no user.
	urlPort = regexp.MustCompile(`^[0-9]{1,5}([/?#,;)\]}]|$)`)
	// A user name, with or without password, in front of a host in a URL.
	urlUsers = regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*://)[^\s/?#"'<>]*@`)
	// The same without "scheme://": admin:hunter2@nas.lan.
	bareUsers = regexp.MustCompile(`(^|[\s("'=,\[])([A-Za-z0-9._%+-]+):([^\s:@/"'<>\[\]]+)@([A-Za-z0-9])`)
	// A name that says it holds a secret, and what is given to it.
	namedSecrets = regexp.MustCompile(`(?i)([A-Za-z0-9_.-]*(?:password|passwd|passphrase|pwd|psk|secret|token|api[_-]?key|access[_-]?key|private[_-]?key|authorization|webhook[_-]?id|cookie|credential|session[_-]?id)s?)` +
		`(["']?[ \t]*(?:=>|=|:)[ \t]*)` +
		`(` + quoted + `|[^\s"';&<>(){}\[\]]+)`)
	// "pass=" and "pw=" as written in commands and settings.
	shortSecrets = regexp.MustCompile(`(?i)((?:^|[^A-Za-z0-9])(?:pass|pw)=)(` + quoted + `|[^\s"',;&<>(){}\[\]]+)`)
	// Short names that only mean a secret as a key of a dictionary.
	quotedSecrets = regexp.MustCompile(`(?i)(["'](?:pass|pw|pin|sig|auth)["'][ \t]*:[ \t]*)(` + quoted + `|[0-9]+)`)
	// And as a parameter of an address.
	querySecrets = regexp.MustCompile(`(?i)([?&](?:pass|pw|pin|key|sig|signature|auth|code)=)([^&\s"'#)\[\]<>]+)`)
	jwtTokens    = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}(?:\.[A-Za-z0-9_-]*){0,4}`)
	// Addresses that are a secret by themselves.
	secretPaths = regexp.MustCompile(`(?i)(/(?:api/)?webhooks?/|hooks\.slack\.com/services/)([^\s"'<>?#)\[\]]{8,})`)
	botTokens   = regexp.MustCompile(`(bot)[0-9]{6,}:[A-Za-z0-9_-]{30,}`)
	fleetKeys   = regexp.MustCompile(`\bhfk1_[A-Za-z0-9_-]{8,}`)
)

// passwordNames are those whose value is a secret however it looks.
var passwordNames = []string{"password", "passwd", "passphrase", "pwd", "psk", "secret", "cookie", "credential"}

// notSecrets are words that stand where a secret would be in a sentence.
var notSecrets = map[string]bool{"none": true, "null": true, "true": true, "false": true, "required": true, "missing": true, "invalid": true, "incorrect": true,
	"wrong": true, "expired": true, "empty": true, "not": true, "bearer": true, "basic": true, "token": true, "apikey": true}

// secretLike tells a token from a word of a sentence: digits, or a mix of
// letters and signs that words do not have.
func secretLike(v string) bool {
	if len(v) >= 20 {
		return true
	}
	upper := 0
	for i, r := range v {
		if unicode.IsDigit(r) || strings.ContainsRune("_+/=~", r) {
			return true
		}
		if i > 0 && unicode.IsUpper(r) {
			upper++
		}
	}
	return upper > 1
}

// replaceGroups calls f for every match with its groups.
func replaceGroups(re *regexp.Regexp, s string, f func(g []string) string) string {
	all := re.FindAllStringSubmatchIndex(s, -1)
	if all == nil {
		return s
	}
	var b strings.Builder
	at := 0
	for _, m := range all {
		g := make([]string, len(m)/2)
		for i := range g {
			if m[2*i] >= 0 {
				g[i] = s[m[2*i]:m[2*i+1]]
			}
		}
		b.WriteString(s[at:m[0]])
		b.WriteString(f(g))
		at = m[1]
	}
	b.WriteString(s[at:])
	return b.String()
}

// hideValue is v, which may be quoted, with what it holds replaced.
func hideValue(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') {
		if len(v) == 2 || strings.HasPrefix(v[1:], "[hidden") {
			return v
		}
		return v[:1] + redacted + v[len(v)-1:]
	}
	return redacted
}

// redact takes what looks like a secret out of text that others wrote.
func redact(s string) string {
	if s == "" {
		return s
	}
	s = privateKeys.ReplaceAllString(s, redacted)
	s = replaceGroups(authSchemes, s, func(g []string) string {
		// "Basic authentication" is not one.
		if !strings.HasPrefix(strings.ToLower(g[1]), "authorization") && !secretLike(g[3]) {
			return g[0]
		}
		return g[1] + g[2] + redacted
	})
	s = replaceGroups(urlPasswords, s, func(g []string) string {
		// http://nas.lan:8123/?to=a@b has a port there, not a password.
		if urlPort.MatchString(g[3]) && (g[2] == "localhost" || strings.Contains(g[2], ".")) {
			return g[0]
		}
		return g[1] + redacted + "@"
	})
	s = urlUsers.ReplaceAllString(s, "${1}"+redacted+"@")
	s = replaceGroups(bareUsers, s, func(g []string) string {
		if strings.EqualFold(g[2], "mailto") || strings.EqualFold(g[2], "sip") {
			return g[0]
		}
		return g[1] + redacted + "@" + g[4]
	})
	s = secretPaths.ReplaceAllString(s, "${1}"+redacted)
	s = botTokens.ReplaceAllString(s, "${1}"+redacted)
	s = querySecrets.ReplaceAllString(s, "${1}"+redacted)
	s = hideNamed(s)
	s = replaceGroups(shortSecrets, s, func(g []string) string {
		if notSecrets[strings.ToLower(strings.Trim(g[2], `"'.,!?:`))] {
			return g[0]
		}
		return g[1] + hideValue(g[2])
	})
	s = replaceGroups(quotedSecrets, s, func(g []string) string { return g[1] + hideValue(g[2]) })
	s = jwtTokens.ReplaceAllString(s, redacted)
	return fleetKeys.ReplaceAllString(s, redacted)
}

// hideNamed hides what is given to a name that says it holds a secret.
func hideNamed(s string) string {
	var b strings.Builder
	for {
		at := namedSecrets.FindStringSubmatchIndex(s)
		if at == nil {
			b.WriteString(s)
			return b.String()
		}
		name, sep, v, end := s[at[2]:at[3]], s[at[4]:at[5]], s[at[6]:at[7]], at[1]
		if !strings.HasPrefix(v, `"`) && !strings.HasPrefix(v, "'") {
			if next := nextField.FindStringIndex(v); next != nil {
				// What follows may name a secret too: it is looked at next.
				v, end = v[:next[0]], at[6]+next[0]
			}
		}
		b.WriteString(s[:at[0]])
		b.WriteString(name + sep + hiddenNamed(name, sep, v))
		s = s[end:]
	}
}

// hiddenNamed is v, given to name after sep, hidden when it looks like a secret.
func hiddenNamed(name, sep, v string) string {
	bare := strings.Trim(v, `"'`)
	if bare == "" || notSecrets[strings.ToLower(strings.TrimRight(bare, ".!?:"))] {
		return v
	}
	// After a colon a sentence may just go on, as in "token: expired".
	if quoted := bare != v; !quoted && !strings.Contains(sep, "=") {
		lower := strings.ToLower(name)
		password := false
		for _, p := range passwordNames {
			password = password || strings.Contains(lower, p)
		}
		if !password && (len(v) < 6 || !secretLike(v)) || len(v) < 3 {
			return v
		}
	}
	return hideValue(v)
}

// redactHead is redact for a text that is cut to n bytes after: what lies far
// beyond that is left out, so that a huge one costs no time.
func redactHead(s string, n int) string {
	if len(s) > n+4096 {
		s = s[:runeStart(s, n+4096)]
	}
	return redact(s)
}
