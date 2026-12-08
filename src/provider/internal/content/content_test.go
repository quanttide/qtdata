package content

import (
	"encoding/json"
	"testing"
)

func TestContentJSON(t *testing.T) {
	var payload struct {
		Version int               `json:"version"`
		Recipes []json.RawMessage `json:"recipes"`
	}
	if err := json.Unmarshal(ContentJSON(), &payload); err != nil {
		t.Fatalf("ContentJSON is not valid JSON: %v", err)
	}
	if payload.Version != ContentVersion {
		t.Errorf("version = %d, want %d", payload.Version, ContentVersion)
	}
	if len(payload.Recipes) == 0 {
		t.Fatal("recipes is empty")
	}

	// 每条记录都要能单独解析：slug 是详情路由的唯一键。
	var recipes []struct {
		Slug string `json:"slug"`
	}
	if err := json.Unmarshal(RecipesJSON(), &recipes); err != nil {
		t.Fatalf("RecipesJSON is not a JSON array: %v", err)
	}
	for i, r := range recipes {
		if r.Slug == "" {
			t.Errorf("recipes[%d] has empty slug", i)
		}
	}
}
