// 内容导入：把本地的配方注册表 JSON 写进持久层（content/recipes）。
//
// 上线一条配方 = 改这份 JSON、跑这个命令，不发版、不重启 provider：
//
//	qtdata-content -file recipes.json
//	qtdata-content -file recipes.json -dry-run   # 只校验不写
//	qtdata-content                              # 从持久层导出到 stdout，核对用
//
// 校验：整体是 JSON 数组（null 不算）、slug 非空且不重复、status 只取 wip/live、
// steps 非空、验收标准 id 非空且每条配方内不重复。
//
// 落点由 QTDATA_STORE_DRIVER / QTDATA_STORE_PATH 决定：file 驱动写本地目录，
// oss 驱动写桶（另需 QTDATA_OSS_ENDPOINT / QTDATA_OSS_ACCESS_KEY_ID / QTDATA_OSS_ACCESS_KEY_SECRET）。
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/quanttide/qtdata-provider/internal/config"
	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/store"
)

func main() {
	file := flag.String("file", "", "配方注册表 JSON 文件；省略则从持久层导出")
	dryRun := flag.Bool("dry-run", false, "只校验不写")
	flag.Parse()

	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		fail("读取配置失败: %v", err)
	}
	st, err := store.New(cfg.Store)
	if err != nil {
		fail("初始化持久层失败: %v", err)
	}
	defer st.Close()

	if *file == "" {
		raw, err := content.Load(st)
		if err != nil {
			fail("导出失败: %v", err)
		}
		os.Stdout.Write(append(raw, '\n'))
		return
	}

	raw, err := os.ReadFile(*file)
	if err != nil {
		fail("读取 %s 失败: %v", *file, err)
	}
	rows, err := content.Parse(raw)
	if err != nil {
		fail("%s: %v", *file, err)
	}

	seen := make(map[string]bool, len(rows))
	slugs := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Slug == "" {
			fail("有配方缺 slug，拒绝写入")
		}
		if seen[r.Slug] {
			fail("slug 重复: %s，拒绝写入", r.Slug)
		}
		seen[r.Slug] = true
		slugs = append(slugs, r.Slug)

		if r.Status != content.StatusWIP && r.Status != content.StatusLive {
			fail("%s 的 status 是 %q，只能是 %s 或 %s", r.Slug, r.Status, content.StatusWIP, content.StatusLive)
		}
		if len(r.Steps) == 0 {
			fail("%s 缺 steps，拒绝写入", r.Slug)
		}
		ids := make(map[string]bool, len(r.Acceptance))
		for _, a := range r.Acceptance {
			if a.ID == "" {
				fail("%s 有验收标准缺 id，拒绝写入", r.Slug)
			}
			if ids[a.ID] {
				fail("%s 的验收标准 id 重复: %s", r.Slug, a.ID)
			}
			ids[a.ID] = true
		}
	}

	fmt.Fprintf(os.Stderr, "驱动 %s，%d 条配方：%v\n", cfg.Store.Driver, len(slugs), slugs)
	if *dryRun {
		fmt.Fprintln(os.Stderr, "dry-run：未写入")
		return
	}

	if err := st.Put(content.Collection, content.RecipesID, raw); err != nil {
		fail("写入失败: %v", err)
	}
	fmt.Fprintf(os.Stderr, "已写入 %s/%s\n", content.Collection, content.RecipesID)
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
