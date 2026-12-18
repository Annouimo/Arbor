package ui

import (
	"github.com/Annouimo/Arbor/navigation"
	"github.com/Annouimo/Arbor/reading"
	"github.com/Annouimo/Arbor/repository"
	"github.com/Annouimo/Arbor/workspace"
	"github.com/egoist/mygo/ui"
	"slices"
	"testing"
	"time"
)

func TestPathMenu(t *testing.T) {
	const remote = "https://github.com/Annouimo/Arbor.git"
	const base = "https://github.com/Annouimo/Arbor/"
	const p = "2026/12/2026-12-16-AI 协作.md"
	const enc = "2026/12/2026-12-16-AI%20%E5%8D%8F%E4%BD%9C.md"
	const head = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const historic = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const prior = "cccccccccccccccccccccccccccccccccccccccc"
	const branchLabel = "复制分支链接"
	const fixedLabel = "复制固定版本链接"
	const historicalLabel = "复制此版本链接"
	const oldLabel = "复制原版本链接"
	const md = "（Markdown）"
	file := map[string]repository.Entry{p: {ID: "blob"}}
	dir := map[string]repository.Entry{p + "/child": {ID: "blob"}}
	for _, tc := range []struct {
		name, remote, id   string
		old, dir, document bool
		headFiles          map[string]repository.Entry
		menu               []string
		clipboard          map[string]string
	}{
		{"latest-tree", remote, head, false, false, false, file,
			[]string{"在 GitHub 打开", "-", branchLabel, branchLabel + md, "-", fixedLabel, fixedLabel + md, "-", "复制路径"},
			map[string]string{branchLabel: base + "blob/main/" + enc, branchLabel + md: "[2026-12-16-AI 协作](" + base + "blob/main/" + enc + ")", fixedLabel: base + "blob/" + head + "/" + enc, fixedLabel + md: "[2026-12-16-AI 协作](" + base + "blob/" + head + "/" + enc + ")", "复制路径": p}},
		{"historical-document", remote, historic, false, false, true, file,
			[]string{"在 GitHub 打开此版本", "-", historicalLabel, historicalLabel + md, "-", branchLabel, branchLabel + md, "-", "复制路径"},
			map[string]string{historicalLabel: base + "blob/" + historic + "/" + enc, historicalLabel + md: "[2026-12-16-AI 协作](" + base + "blob/" + historic + "/" + enc + ")", branchLabel: base + "blob/main/" + enc}},
		{"deleted-document", remote, head, true, false, true, nil,
			[]string{"在 GitHub 打开原文件", "-", oldLabel, oldLabel + md, "-", "复制路径"},
			map[string]string{oldLabel: base + "blob/" + prior + "/" + enc}},
		{"historical-file-replaced-by-directory", remote, historic, false, false, false, dir,
			[]string{"在 GitHub 打开此版本", "-", historicalLabel, historicalLabel + md, "-", "复制路径"}, nil},
		{"historical-directory-replaced-by-file", remote, historic, false, true, false, file,
			[]string{"在 GitHub 打开此版本", "-", historicalLabel, historicalLabel + md, "-", "复制路径"}, map[string]string{historicalLabel: base + "tree/" + historic + "/" + enc}},
		{"historical-directory-still-present", remote, historic, false, true, false, dir,
			[]string{"在 GitHub 打开此版本", "-", historicalLabel, historicalLabel + md, "-", branchLabel, branchLabel + md, "-", "复制路径"}, map[string]string{branchLabel: base + "tree/main/" + enc}},
		{"non-github", "https://example.org/a/b", head, false, false, false, file, []string{"复制路径"}, map[string]string{"复制路径": p}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := New()
			a.project = &workspace.Project{URL: tc.remote}
			a.history = &workspace.History{Heads: map[string]string{"main": head}, ByID: map[string]*workspace.Commit{tc.id: {ID: tc.id}}}
			a.branch = &workspace.Branch{Name: "main", Scene: workspace.NewScene()}
			a.branch.ID = tc.id
			a.branch.Stages = []string{tc.id}
			a.branch.Tip = head
			a.tree = &navigation.Snapshot{ID: tc.id, Before: prior, Nodes: map[string]*navigation.Node{p: {Path: p, Dir: tc.dir, Deleted: tc.old}}}
			root := &navigation.Node{Path: ".", Dir: true, Children: []*navigation.Node{a.tree.Nodes[p]}}
			a.tree.Nodes["."] = root
			a.tree.Columns = []*navigation.Node{root}
			a.headFiles = tc.headFiles
			a.previous = tc.old
			if tc.document {
				a.branch.File = p
				id := tc.id
				if tc.old {
					id = prior
				}
				a.doc = &reading.Document{Path: p, ID: id, Text: "# 文档", Markdown: true}
			}
			tt := ui.NewTester(func() {
				a.ctx = ui.Current()
				if tc.document {
					a.document(colors(false))
				} else {
					a.overview(colors(false))
				}
			}, 1100, 700)
			tt.SetSystemMenus(true)
			tt.Advance(time.Second)
			target := p
			if err := tt.RightClick(target); err != nil {
				t.Fatal(err)
			}
			if got := tt.Menu(); !slices.Equal(got, tc.menu) {
				t.Fatalf("menu %q want %q", got, tc.menu)
			}
			tt.CloseMenu()
			for label, want := range tc.clipboard {
				if err := tt.RightClick(target); err != nil {
					t.Fatal(err)
				}
				if err := tt.ChooseMenuItem(label); err != nil {
					t.Fatal(err)
				}
				if got := tt.Clipboard(); got != want {
					t.Errorf("%s: %q want %q", label, got, want)
				}
			}
		})
	}
}

func TestMarkdownLinkName(t *testing.T) {
	if got := markdownLink("分组 [A]", "file.md", "https://example.org/x", false); got != "[分组 \\[A\\]](https://example.org/x)" {
		t.Fatal(got)
	}
	if got := markdownLink("", "notes/file.markdown", "https://example.org/x", false); got != "[file](https://example.org/x)" {
		t.Fatal(got)
	}
	if got := markdownLink("", "folder.md", "https://example.org/x", true); got != "[folder.md](https://example.org/x)" {
		t.Fatal(got)
	}
}
