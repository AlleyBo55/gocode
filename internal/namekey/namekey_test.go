package namekey

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct{ in, want string }{
		{"bash", "bash"},
		{"Bash", "bash"},
		{"  BashTool\t", "bashtool"},
		{"system prompt", "system prompt"},
		{"", ""},
		{"   ", ""},
	}
	for _, c := range cases {
		if got := Normalize(c.in); got != c.want {
			t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestEqual(t *testing.T) {
	if !Equal("Deploy", " deploy ") {
		t.Error("Equal should ignore case and surrounding whitespace")
	}
	if Equal("deploy", "deploys") {
		t.Error("Equal must not conflate distinct names")
	}
	if Equal("system prompt", "systemprompt") {
		t.Error("Equal must preserve inner whitespace")
	}
}
