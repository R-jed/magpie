package agent

import (
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
)

// A model given to the subagents at an effort is handed Claude Code as
// CLAUDE_CODE_SUBAGENT_MODEL=<model>:high, and Claude Code looks up its
// modelSettings entry by that id, effort and all. magpie wrote the entry
// under the bare id only (it is offered in /model), so a 204800 local model
// with a 128000 threshold, picked for the subagents at high, was told no
// window and ran to the 1M Claude Code takes a model it doesn't know for:
// its context reached 199K and never compacted. It gets its own entry, as
// a tier fixed at an effort does.
func TestClaudeSubagentAtAnEffortHasItsWindow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(provider.Save(provider.Provider{ID: "zp", Name: "ZP", Chat: "http://127.0.0.1:1/v1", Key: "k", Models: []string{"glm-5"}}))
	must(catalog.SaveLive("zp", "http://127.0.0.1:1/v1", []catalog.Model{{ID: "glm-5", Context: 1000000}}))
	must(provider.Save(provider.Provider{ID: "studio", Name: "Studio", Chat: "http://127.0.0.1:2/v1", Key: "k", Models: []string{"qwen"}}))
	must(catalog.SaveLive("studio", "http://127.0.0.1:2/v1", []catalog.Model{{ID: "qwen", Context: 204800, Efforts: []string{"low", "medium", "high"}}}))
	must(provider.SetModelCompacts("studio", map[string]int{"qwen": 128000}))
	path := filepath.Join(home, ".claude", "settings.json")
	writeFile(t, path, `{}`)
	a := claude(home)

	must(a.Field("model").Set("zp/glm-5[1m]"))
	must(a.Field("subagent").Set("studio/qwen"))
	must(a.Field("subagent_effort").Set("high"))
	if v := claudeRunsAt(path, "studio/qwen:high"); v != "128000" {
		t.Fatalf("the subagents' model at high compacts at %q; want its 128000: %s", v, readFile(path))
	}
	if v := claudeRunsAt(path, "studio/qwen"); v != "128000" {
		t.Fatalf("the same model picked in /model compacts at %q; want its 128000: %s", v, readFile(path))
	}

	// back to Claude Code's pick: the entry goes with the model
	must(a.Field("subagent").Set(""))
	if v := claudeRunsAt(path, "studio/qwen:high"); v == "128000" {
		t.Fatalf("an entry stayed for the subagents' old model: %s", readFile(path))
	}
}
