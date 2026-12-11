package registry

import (
	"bytes"
	"slices"
	"testing"

	"github.com/MoeForge/moego/json"
	"github.com/MoeForge/moego/ojson"
)

func TestAstra63CatalogRefreshBridge(t *testing.T) {
	original := getModels()
	t.Cleanup(func() {
		modelsCatalogStore.mu.Lock()
		modelsCatalogStore.data = original
		modelsCatalogStore.mu.Unlock()
	})
	var incoming map[string][]map[string]any
	if err := json.Unmarshal(embeddedModelsJSON, &incoming); err != nil {
		t.Fatal(err)
	}
	for _, tier := range []string{"codex-team", "codex-plus", "codex-pro"} {
		incoming[tier] = slices.DeleteFunc(incoming[tier], func(m map[string]any) bool {
			return m["id"] == astra63ModelID || m["id"] == "gpt-6.2-sol"
		})
	}
	raw, err := json.Marshal(incoming)
	if err != nil {
		t.Fatal(err)
	}
	for _, load := range []func([]byte) error{
		func(b []byte) error { return loadModelsFromBytes(b, "test") },
		func(b []byte) error { _, err := publishCatalogBytes(b); return err },
	} {
		for range 2 {
			if err := load(raw); err != nil {
				t.Fatal(err)
			}
			for _, models := range [][]*ModelInfo{getModels().CodexTeam, getModels().CodexPlus, getModels().CodexPro} {
				model := findStaticModel(models, astra63ModelID)
				if model == nil || !slices.Contains(model.Thinking.Levels, "persistent") {
					t.Fatal("missing Astra 6.3 capabilities")
				}
				if findStaticModel(models, "gpt-6.2-sol") != nil {
					t.Fatal("restored an unrelated removed model")
				}
				count := 0
				for _, m := range models {
					if m.ID == astra63ModelID {
						count++
					}
				}
				if count != 1 {
					t.Fatalf("Astra entries = %d", count)
				}
			}
			for _, models := range [][]*ModelInfo{getModels().CodexFree, getModels().Claude, getModels().Antigravity} {
				if findStaticModel(models, astra63ModelID) != nil {
					t.Fatal("expanded an unrelated provider/tier")
				}
			}
		}
	}
}

func TestAstra63CatalogRespectsIncomingAndRestrictedTiers(t *testing.T) {
	upstream := &ModelInfo{ID: astra63ModelID, ContextLength: 999999}
	catalog := &staticModelsJSON{
		CodexPlus: []*ModelInfo{{ID: "gpt-6.2-astra"}, upstream},
		CodexPro:  []*ModelInfo{{ID: "only-custom"}},
	}
	if err := bridgeAstra63Catalog(catalog); err != nil {
		t.Fatal(err)
	}
	if findStaticModel(catalog.CodexPlus, astra63ModelID) != upstream {
		t.Fatal("overrode upstream entry")
	}
	if len(catalog.CodexTeam) != 0 || len(catalog.CodexPro) != 1 {
		t.Fatal("expanded restricted tier")
	}
}

func TestAstra63ClientRefreshBridge(t *testing.T) {
	original := GetCodexClientModelsJSON()
	t.Cleanup(func() { _, _ = loadCodexClientModelsFromBytes(original, "cleanup") })
	predecessor := testCodexClientModel("gpt-6.2-astra", 1)
	raw := testCodexClientCatalog(t, predecessor)
	doc := ojson.NewDoc(raw)
	if err := doc.Set("future_field", "preserved"); err != nil {
		t.Fatal(err)
	}
	raw = doc.Bytes()
	if _, err := loadCodexClientModelsFromBytes(raw, "test"); err != nil {
		t.Fatal(err)
	}
	if !CodexClientModelUsesResponsesLite(astra63ModelID) || !slices.Contains(CodexClientModelThinkingLevels(astra63ModelID), "persistent") {
		t.Fatal("missing live capabilities")
	}
	first, revision := GetCodexClientModelsSnapshot()
	if ojson.GetBytes(first, "future_field").String() != "preserved" {
		t.Fatal("lost unknown catalog fields")
	}
	if changed, err := loadCodexClientModelsFromBytes(raw, "repeat"); err != nil || changed {
		t.Fatalf("unstable refresh: %v %v", changed, err)
	}
	if GetCodexClientModelsRevision() != revision {
		t.Fatal("revision changed on identical refresh")
	}
	upstream := testCodexClientModel(astra63ModelID, 2)
	upstream["description"] = "upstream wins"
	raw = testCodexClientCatalog(t, predecessor, upstream)
	if _, err := loadCodexClientModelsFromBytes(raw, "upstream"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(GetCodexClientModelsJSON(), raw) {
		t.Fatal("modified incoming definition")
	}
	duplicate := testCodexClientCatalog(t, predecessor, upstream, upstream)
	if _, err := loadCodexClientModelsFromBytes(duplicate, "invalid"); err == nil {
		t.Fatal("accepted duplicate")
	}
	if !bytes.Equal(GetCodexClientModelsJSON(), raw) {
		t.Fatal("invalid refresh replaced snapshot")
	}
	restricted := testCodexClientCatalog(t, testCodexClientModel("custom-model", 1))
	if _, err := loadCodexClientModelsFromBytes(restricted, "restricted"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(GetCodexClientModelsJSON(), restricted) {
		t.Fatal("expanded restricted catalog")
	}
}
