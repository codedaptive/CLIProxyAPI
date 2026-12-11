package registry

import (
	"github.com/MoeForge/moego/json"
	"github.com/MoeForge/moego/ojson"
)

const astra63ModelID = "gpt-6.3-astra"

// Temporary bridge until router-for-me/models publishes Astra 6.3. Only extend
// catalogs that already offer Astra 6.2; intentionally restricted catalogs stay
// restricted. Incoming definitions always win. OAuth exclusions still apply
// later, when each credential registers its models.
func bridgeAstra63Catalog(catalog *staticModelsJSON) error {
	var embedded staticModelsJSON
	if err := json.Unmarshal(embeddedModelsJSON, &embedded); err != nil {
		return err
	}
	for _, tier := range []struct {
		models   *[]*ModelInfo
		fallback []*ModelInfo
	}{
		{&catalog.CodexTeam, embedded.CodexTeam},
		{&catalog.CodexPlus, embedded.CodexPlus},
		{&catalog.CodexPro, embedded.CodexPro},
	} {
		if findStaticModel(*tier.models, astra63ModelID) != nil || findStaticModel(*tier.models, "gpt-6.2-astra") == nil {
			continue
		}
		if model := findStaticModel(tier.fallback, astra63ModelID); model != nil {
			*tier.models = append(*tier.models, cloneModelInfo(model))
		}
	}
	return nil
}

func bridgeAstra63ClientCatalog(data []byte) ([]byte, error) {
	var catalog codexClientModelsPayload
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, err
	}
	hasPredecessor := false
	for _, model := range catalog.Models {
		if model["slug"] == astra63ModelID {
			return data, nil
		}
		hasPredecessor = hasPredecessor || model["slug"] == "gpt-6.2-astra"
	}
	if !hasPredecessor {
		return data, nil
	}
	var embedded codexClientModelsPayload
	if err := json.Unmarshal(embeddedCodexClientModelsJSON, &embedded); err != nil {
		return nil, err
	}
	for _, model := range embedded.Models {
		if model["slug"] == astra63ModelID {
			catalog.Models = append(catalog.Models, model)
			doc := ojson.NewDoc(data)
			if err := doc.Set("models", catalog.Models); err != nil {
				return nil, err
			}
			return doc.Bytes(), nil
		}
	}
	return data, nil
}
