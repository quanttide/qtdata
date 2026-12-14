package content

import (
	"encoding/json"
	"testing"

	"github.com/quanttide/qtdata-provider/internal/store"
)

// 测试用假数据：字段形状照契约，值一律是编的，不拿线上配方当夹具。
const sample = `[{"slug":"demo-a","status":"live","steps":["示例步骤一"]},{"slug":"demo-b","status":"wip","steps":["示例步骤二"]}]`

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

func TestParse(t *testing.T) {
	rows, err := Parse([]byte(sample))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(rows) != 2 || rows[0].Slug != "demo-a" || rows[1].Slug != "demo-b" {
		t.Fatalf("rows = %+v", rows)
	}
}

// null 与对象都不是注册表：json.Unmarshal 不报错也不能当「零条配方」。
func TestParseRejectsNonArray(t *testing.T) {
	for _, in := range []string{"null", "{}", "", "  "} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("输入 %q 应报错", in)
		}
	}
}

// 认领只看 live：wip 在注册表里但不算上架。
func TestValidate(t *testing.T) {
	rows, err := Validate([]byte(sample))
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if len(rows) != 2 || rows[0].Slug != "demo-a" {
		t.Fatalf("rows = %+v", rows)
	}
}

// 写入规矩逐条拒：校验不过就不落盘，错误要能定位到是哪条配方。
func TestValidateRejects(t *testing.T) {
	cases := map[string]string{
		"不是数组":   `null`,
		"缺 slug":  `[{"status":"live","steps":["x"]}]`,
		"slug 重复": `[{"slug":"demo-a","status":"live","steps":["x"]},{"slug":"demo-a","status":"wip","steps":["y"]}]`,
		"status 不合法": `[{"slug":"demo-a","status":"draft","steps":["x"]}]`,
		"缺 steps":  `[{"slug":"demo-a","status":"live"}]`,
		"验收缺 id":  `[{"slug":"demo-a","status":"live","steps":["x"],"acceptance":[{"standard":"判定句"}]}]`,
		"验收 id 重复": `[{"slug":"demo-a","status":"live","steps":["x"],"acceptance":[{"id":"a"},{"id":"a"}]}]`,
	}
	for name, in := range cases {
		if _, err := Validate([]byte(in)); err == nil {
			t.Errorf("%s 应报错", name)
		}
	}
}

func TestLiveSlugs(t *testing.T) {
	slugs, err := LiveSlugs([]byte(sample))
	if err != nil {
		t.Fatalf("LiveSlugs: %v", err)
	}
	if len(slugs) != 1 || slugs[0] != "demo-a" {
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
	rows, err := Parse(raw)
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows = %v, err = %v", rows, err)
	}
}

// 持久层里存成 null 也算内容损坏：Load 要报错，不能把 null 当「零条配方」下发。
func TestLoadRejectsNull(t *testing.T) {
	st := newStore(t)
	if err := st.Put(Collection, RecipesID, []byte(`null`)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := Load(st); err == nil {
		t.Fatal("注册表是 null 时 Load 应报错")
	}
}
