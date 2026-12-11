package codex

import (
	"testing"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/thinking"
)

func TestAstra63EffortBodyAndSuffix(t *testing.T) {
	reg := registry.GetGlobalRegistry()
	reg.RegisterClient("test-astra63-effort", "codex", registry.GetCodexProModels())
	t.Cleanup(func() { reg.UnregisterClient("test-astra63-effort") })
	for _, effort := range []string{"low", "medium", "high", "xhigh", "max", "ultra", "persistent"} {
		for _, suffix := range []bool{false, true} {
			model := "gpt-6.3-astra"
			doc := ojson.NewDoc([]byte(`{"model":"gpt-6.3-astra","reasoning":{"effort":"low"}}`))
			if suffix {
				model += "(" + effort + ")"
			} else if err := doc.Set("reasoning.effort", effort); err != nil {
				t.Fatal(err)
			}
			if err := thinking.ApplyThinkingDoc(doc, model, "openai-response", "codex", "codex"); err != nil {
				t.Fatalf("%s suffix=%v: %v", effort, suffix, err)
			}
			if got := ojson.GetBytes(doc.Bytes(), "reasoning.effort").String(); got != effort {
				t.Fatalf("%s suffix=%v got %s", effort, suffix, got)
			}
		}
	}
}
