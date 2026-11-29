package redactor

import (
	"strings"
	"testing"
)

func TestRedactsOpenAIKey(t *testing.T) {
	r := New()
	in := "Authorization: Bearer sk-abcdefghijklmnopqrstuv"
	out := r.Apply(in)
	if out == in {
		t.Fatalf("expected redaction; got same: %q", out)
	}
}

func TestRedactsBearer(t *testing.T) {
	r := New()
	in := "Authorization: Bearer abcdefghijklmnop1234"
	out := r.Apply(in)
	if out == in {
		t.Fatalf("expected redaction")
	}
}

func TestPreservesPlainText(t *testing.T) {
	r := New()
	in := "the quick brown fox jumps over the lazy dog"
	if out := r.Apply(in); out != in {
		t.Fatalf("expected unchanged; got %q", out)
	}
}

func TestMaskHeaderAuth(t *testing.T) {
	r := New()
	got := r.MaskHeader("Authorization", "Bearer sk-abc123")
	if got != "***" {
		t.Fatalf("authorization: want ***, got %q", got)
	}
	got = r.MaskHeader("X-Custom", "value")
	if got != "value" {
		t.Fatalf("custom: want unchanged, got %q", got)
	}
}

func TestNilRedactorSafe(t *testing.T) {
	var r *Redactor
	if out := r.Apply("sk-abc"); out != "sk-abc" {
		t.Fatalf("nil should passthrough, got %q", out)
	}
}

func TestRedactsOpenAIProjectKeyFormat(t *testing.T) {
	// Current OpenAI keys are sk-proj-<random with - and _>. The old
	// sk-[A-Za-z0-9]{20,} pattern stopped at the first dash and missed
	// them entirely, leaving live keys in the ring buffer and SQLite dump.
	r := New()
	key := "sk-proj-" + strings.Repeat("A", 24)
	out := r.Apply("Authorization: Bearer " + key)
	if strings.Contains(out, key) {
		t.Errorf("project-format key not redacted: %q", out)
	}
	// svcacct / EU-residency key formats too.
	for _, prefix := range []string{"sk-svcacct-", "sk-eu-"} {
		k := prefix + strings.Repeat("B", 24)
		if out := r.Apply("key " + k + " end"); strings.Contains(out, k) {
			t.Errorf("key with prefix %q not redacted: %q", prefix, out)
		}
	}
}

func TestRedactsAnthropicKeyKeepsMarker(t *testing.T) {
	// sk-ant- keys must redact through the anthropic pattern (keeping the
	// sk-ant-*** marker), not get swallowed by the generic sk- rule.
	r := New()
	key := "sk-ant-" + strings.Repeat("A", 24)
	out := r.Apply(key)
	if strings.Contains(out, key) {
		t.Errorf("anthropic key not redacted: %q", out)
	}
	if !strings.Contains(out, "sk-ant-***") {
		t.Errorf("anthropic marker lost: %q", out)
	}
}

func TestRedactsFineGrainedGitHubPAT(t *testing.T) {
	// Current GitHub tokens are fine-grained github_pat_<id>_<secret>,
	// not just classic ghp_.
	r := New()
	key := "github_pat_" + strings.Repeat("A", 22) + "_" + strings.Repeat("B", 12)
	out := r.Apply("token " + key)
	if strings.Contains(out, key) {
		t.Errorf("fine-grained PAT not redacted: %q", out)
	}
	gho := "gho_" + strings.Repeat("C", 24)
	if out := r.Apply(gho); strings.Contains(out, gho) {
		t.Errorf("gho_ token not redacted: %q", out)
	}
}

func TestRedactsPasswordPairs(t *testing.T) {
	// README promises generic password=… pairs are scrubbed before anything
	// hits the ring buffer or SQLite dump.
	r := New()
	for _, in := range []string{
		"password=hunter2hunter2",
		"password: hunter2hunter2",
		"PASSWD=hunter2hunter2",
		`{"password": "hunter2hunter2"}`,
		`{"passwd":"hunter2hunter2"}`,
	} {
		out := r.Apply(in)
		if strings.Contains(out, "hunter2hunter2") {
			t.Errorf("password value not redacted in %q: %q", in, out)
		}
	}
	// Key name survives so the capture stays readable.
	if out := r.Apply("password=hunter2hunter2"); !strings.Contains(out, "password=") {
		t.Errorf("key name lost: %q", out)
	}
}

func TestRedactWordBoundaryNoFalsePositive(t *testing.T) {
	// "disk-222…" embeds the literal sk- but must not be treated as a key.
	r := New()
	in := "flask-" + strings.Repeat("2", 24) + " and disk-" + strings.Repeat("3", 24)
	if out := r.Apply(in); out != in {
		t.Errorf("non-key text mangled: %q", out)
	}
	// A prose word like "mypassword=x" is not a password pair.
	in = "mypassword=x"
	if out := r.Apply(in); out != in {
		t.Errorf("embedded word mangled: %q", out)
	}
}
