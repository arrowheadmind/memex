package check

import (
	"fmt"
	"testing"
)

func TestSecrets(t *testing.T) {
	body := "-----BEGIN OPENSSH PRIVATE KEY-----\n" +
		"password=hunter2\n" +
		"password= token=$TOKEN secret=<redacted> password=\"\" token=*** secret=xxxx\n" +
		"aws token AKIAabcdefghijklmnopqrstuvwxyz0123456789ABCD and bare AKIAabcdefghijklmnopqrstuvwxyz0123456789ABCD\n" +
		"short abcDEF123+/\n" +
		"sha 0123456789abcdef0123456789abcdef01234567 /nix/store/0123456789abcdfghijklmnpqrsvwxyz-x\n" +
		"no digit ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnop\n"
	got := fmt.Sprint(secrets(body))
	want := "[{1 a private key header} {2 a password, token or secret assignment} {4 a run of 40 or more base64 characters}]"
	if got != want {
		t.Errorf("secrets:\n got %s\nwant %s", got, want)
	}
	if s := secrets(body + "<!-- memex: allow-secret -->\n"); s != nil {
		t.Errorf("allowed: %v", s)
	}
}

// TestSecretsPathsAndPrefixes covers the W-146 change (SPEC §7): a URL path is not a base64
// run, a token with a known issuer prefix is reported without a credential word, and the
// assignment rule of 0.5.2 is unchanged. Token-shaped values are built at run time, so that
// no literal token sits in the source for a secret scanner to stop.
func TestSecretsPathsAndPrefixes(t *testing.T) {
	rnd := "Ab3dEf6hIj9kLm2nOp5qRs8tUv1wXy4zAb7dEf0h" // 40 mixed characters
	lines := []struct {
		line string
		want string // "" for no finding
	}{
		{"CI logs without a token: GET /api/v1/repos/Owner/repository/actions/runs/1234/jobs/5678/logs", ""},
		{"token-free: /api/v1beta1/repos/Owner/repository/actions/tasks/limit/AbcDef", ""},
		{"aws secret wJalrXUt" + "nFEMI/K7MDENG/" + rnd[:30], "a run of 40 or more base64 characters"},
		{"the token " + rnd, "a run of 40 or more base64 characters"},
		{"use " + "gh" + "p_" + rnd[:36] + " for the API", "a known token prefix"},
		{"github" + "_pat_" + rnd[:22] + "_" + rnd[:30], "a known token prefix"},
		{"gl" + "pat-" + rnd[:20], "a known token prefix"},
		{"glr" + "t-" + rnd[:20], "a known token prefix"},
		{"xo" + "xb-" + "1234567890-" + rnd[:24], "a known token prefix"},
		{"s" + "k-proj-" + rnd, "a known token prefix"},
		{"s" + "k-ant-api03-" + rnd, "a known token prefix"},
		{"see 2026-01-10-s" + "k-learn-tips-for-cross-validation-2024", ""}, // an sk- slug, not mixed
		{"ta" + "sk-runner-and-de" + "sk-booking-no" + "tes-for-the-team", ""},
		{"gh" + "p_short", ""},
		{"xghp_" + rnd[:36], ""}, // not at the start of a word
		{"password=hunter2", "a password, token or secret assignment"},
		{"Minimum password: 12 characters.", ""},
		{"password=lowercase", "a password, token or secret assignment"}, // 0.5.2's rule kept
	}
	for _, c := range lines {
		got := ""
		if s := secrets(c.line + "\n"); len(s) > 0 {
			got = s[0].what
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.line, got, c.want)
		}
	}
}

func TestIsPath(t *testing.T) {
	for run, want := range map[string]bool{
		"/api/v1/repos/Owner/repository/actions/runs/1234": true,
		"/api/v1beta1/repos/Owner/repo/actions/runs/1234":  true,
		"wJalrXUt" + "nFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY":    false,
		"Ab3dEf6hIj9kLm2nOp5qRs8tUv1wXy4zAb7dEf0h":         false, // no /
	} {
		if got := isPath(run); got != want {
			t.Errorf("isPath(%q) = %v, want %v", run, got, want)
		}
	}
}
