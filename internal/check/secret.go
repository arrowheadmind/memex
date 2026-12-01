package check

import (
	"regexp"
	"strings"

	"github.com/arrowheadmind/memex/internal/entry"
)

// allowSecret is the body line that suppresses W-SECRET (SPEC §7); allow_secret = true in the
// frontmatter does too, and is checked by the caller.
const allowSecret = "<!-- memex: allow-secret -->"

var (
	pemKey     = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)
	assignment = regexp.MustCompile(`(password|token|secret)=("[^"]*"|'[^']*'|\S*)`)
	base64Run  = regexp.MustCompile(`[A-Za-z0-9+/]{40,}`)
	// secretWord must precede a base64 run on the same line for the run to count (SPEC §7);
	// without it the pattern matched every nix cache key and content hash.
	secretWord = regexp.MustCompile(`(?i)token|secret|password|passwd|bearer|authorization|api_key|api-key|apikey|private`)
	// tokenPrefix is a token whose issuer marks it with a prefix: GitHub's, every prefix GitLab
	// documents, Slack's, and sk- (OpenAI's sk- and sk-proj-, Anthropic's sk-ant-), at the
	// start of a word and followed by 20 or more token characters (SPEC §7). The prefix is
	// enough, no credential word is needed; an sk- token must also mix uppercase, lowercase
	// and digits, since sk- also starts words and slugs (sk-learn-…).
	tokenPrefix = regexp.MustCompile(`\b(ghp_|gho_|ghu_|ghs_|ghr_|github_pat_|` +
		`glpat-|gldt-|glrt-|glrtr-|glcbt-|glptt-|glft-|glimt-|glagent-|gloas-|glsoat-|glffct-|glwt-|` +
		`xoxb-|xoxp-|sk-)([A-Za-z0-9_-]{20,})`)
)

type secretLine struct {
	line int
	what string
}

// secrets returns the body lines that look like credentials (SPEC §7, W-SECRET), unless the
// body holds the allow-secret line.
func secrets(body string) []secretLine {
	lines := entry.Lines(body)
	for _, l := range lines {
		if l == allowSecret {
			return nil
		}
	}
	var out []secretLine
	for i, l := range lines {
		what := ""
		switch {
		case pemKey.MatchString(l):
			what = "a private key header"
		case hasSecretAssignment(l):
			what = "a password, token or secret assignment"
		case hasPrefixedToken(l):
			what = "a known token prefix"
		case hasMixedRun(l):
			what = "a run of 40 or more base64 characters"
		}
		if what != "" {
			out = append(out, secretLine{i + 1, what})
		}
	}
	return out
}

// hasPrefixedToken reports a token with a known issuer prefix (tokenPrefix).
func hasPrefixedToken(line string) bool {
	for _, m := range tokenPrefix.FindAllStringSubmatch(line, -1) {
		if m[1] != "sk-" || mixed(m[2]) {
			return true
		}
	}
	return false
}

// mixed reports whether s holds at least one uppercase letter, one lowercase letter and one
// digit.
func mixed(s string) bool {
	return strings.ContainsAny(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") &&
		strings.ContainsAny(s, "abcdefghijklmnopqrstuvwxyz") &&
		strings.ContainsAny(s, "0123456789")
}

// hasMixedRun reports a run of 40 or more base64 characters holding at least one uppercase
// letter, one lowercase letter and one digit (which excludes hex digests and nix store hashes
// by construction), that is not a path, preceded on the same line by a word that says it is a
// credential.
func hasMixedRun(line string) bool {
	for _, loc := range base64Run.FindAllStringIndex(line, -1) {
		run := line[loc[0]:loc[1]]
		if mixed(run) && !isPath(run) && secretWord.MatchString(line[:loc[0]]) {
			return true
		}
	}
	return false
}

// isPath reports whether a base64 run is a URL or file path such as
// /api/v1beta1/repos/Owner/repo/actions/runs/1234, judged from the whole run: it holds a / and
// has fewer than one class change per five characters, where a class change is two adjacent
// characters of which one is an uppercase letter, a lowercase letter or a digit and the other
// is of another of the three (+ and / belong to none and change nothing). Words and numbers
// change class rarely (v1beta1 three times, Owner once); a random key about every other
// character, so a key that holds /, such as an AWS secret key, stays a credential (SPEC §7).
func isPath(run string) bool {
	if !strings.Contains(run, "/") {
		return false
	}
	changes, prev := 0, 0
	for i := 0; i < len(run); i++ {
		c := charClass(run[i])
		if c != 0 && prev != 0 && c != prev {
			changes++
		}
		prev = c
	}
	return changes*5 < len(run)
}

// charClass is 1 for an uppercase letter, 2 for a lowercase letter, 3 for a digit, 0 otherwise.
func charClass(b byte) int {
	switch {
	case b >= 'A' && b <= 'Z':
		return 1
	case b >= 'a' && b <= 'z':
		return 2
	case b >= '0' && b <= '9':
		return 3
	}
	return 0
}

func hasSecretAssignment(line string) bool {
	for _, m := range assignment.FindAllStringSubmatch(line, -1) {
		if !isPlaceholder(m[2]) {
			return true
		}
	}
	return false
}

// isPlaceholder reports whether an assigned value is a placeholder rather than a credential:
// empty (after removing quotes), a variable or template reference (starting with $, <, { or
// %), or a mask made only of *, x, X, . and ….
func isPlaceholder(v string) bool {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		v = v[1 : len(v)-1]
	}
	if v == "" || strings.ContainsAny(v[:1], "$<{%") {
		return true
	}
	return strings.Trim(v, "*xX.…") == ""
}
