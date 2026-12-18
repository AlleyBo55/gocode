package setup

import (
	"strings"
	"testing"
)

// RunSetup must report deferred init through the shared deferred package:
// no step runs for an untrusted workspace. (Setup's old local copy of
// RunDeferredInit reported every step true regardless of trust.)
func TestRunSetupDeferredInitGatesOnTrust(t *testing.T) {
	untrusted := RunSetup(".", false)
	if untrusted.Trusted {
		t.Error("RunSetup(., false).Trusted = true, want false")
	}
	d := untrusted.DeferredInit
	if d.Trusted || d.PluginInit || d.SkillInit || d.MCPPrefetch || d.SessionHooks {
		t.Errorf("untrusted DeferredInit = %+v, want every step false", d)
	}

	trusted := RunSetup(".", true)
	d = trusted.DeferredInit
	if !d.Trusted || !d.PluginInit || !d.SkillInit || !d.MCPPrefetch || !d.SessionHooks {
		t.Errorf("trusted DeferredInit = %+v, want every step true", d)
	}
}

func TestRenderDeferredInitSection(t *testing.T) {
	rendered := RunSetup(".", false).Render()
	for _, want := range []string{
		"## Deferred Init",
		"- plugin_init=false",
		"- skill_init=false",
		"- mcp_prefetch=false",
		"- session_hooks=false",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("Render() missing %q:\n%s", want, rendered)
		}
	}
	if strings.Contains(rendered, "- - ") {
		t.Errorf("Render() has a doubled bullet:\n%s", rendered)
	}
}
