package content

import (
	"encoding/json"
	"testing"

	"github.com/quanttide/qtdata-provider/internal/store"
)

// 测试用假数据：字段形状照契约，值一律是编的，不拿线上配方当夹具。
const sample = `[{"slug":"demo-a","name":"示例配方 A"},{"slug":"demo-b","name":"示例配方 B"}]`

func newStore(t *testing.T) store.Store {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestPayload(t *testing.T) {
	var payload struct {
		Version int               `json:"version"`
		Recipes []json.RawMessage `json:"recipes"`
	}
	if err := json.Unmarshal(Payload([]byte(sample)), &payload); err != nil {
		t.Fatalf("Payload 不是合法 JSON: %v", err)
	}
	if payload.Version != ContentVersion {
		t.Errorf("version = %d, want %d", payload.Version, ContentVersion)
	}
	if len(payload.Recipes) != 2 {
		t.Fatalf("recipes = %d 条, want 2", len(payload.Recipes))
	}
}

func TestSlugs(t *testing.T) {
	slugs, err := Slugs([]byte(sample))
	if err != nil {
		t.Fatalf("Slugs: %v", err)
	}
	if len(slugs) != 2 || slugs[0] != "demo-a" || slugs[1] != "demo-b" {
		t.Fatalf("slugs = %v", slugs)
	}
}

// 内容不在持久层里是故障，不能当「零条配方」糊过去。
func TestLoadMissingIsError(t *testing.T) {
	if _, err := Load(newStore(t)); err == nil {
		t.Fatal("持久层没有内容时 Load 应报错")
	}
}

func TestLoadFromStore(t *testing.T) {
	st := newStore(t)
	if err := st.Put(Collection, RecipesID, []byte(sample)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	raw, err := Load(st)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	slugs, err := Slugs(raw)
	if err != nil || len(slugs) != 2 {
		t.Fatalf("slugs = %v, err = %v", slugs, err)
	}
}
