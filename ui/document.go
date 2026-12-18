package ui

import (
	"context"
	"github.com/Annouimo/Arbor/reading"
	"github.com/Annouimo/Arbor/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"path"
	"strings"
	"time"
)

// A branch link is a moving path, not an identity for a historical object.
// Check existence and object kind at the last synchronized head; never
// manufacture a branch link for a deleted path or a file/directory swap.
func hasLinkPath(files map[string]repository.Entry, p string, dir bool) bool {
	if !dir {
		return files[p].ID != ""
	}
	if p == "." {
		return files != nil
	}
	for name := range files {
		if strings.HasPrefix(name, p+"/") {
			return true
		}
	}
	return false
}

func markdownLink(name, p, link string, dir bool) string {
	if name == "" {
		name = path.Base(p)
		if !dir && (strings.EqualFold(path.Ext(p), ".md") || strings.EqualFold(path.Ext(p), ".markdown")) {
			name = strings.TrimSuffix(name, path.Ext(p))
		}
	}
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		name = path.Base(p)
	}
	name = strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]", "*", "\\*", "_", "\\_", "`", "\\`", "<", "\\<", ">", "\\>").Replace(name)
	return "[" + name + "](" + link + ")"
}

func (a *App) pathMenu(m *ui.Menu, p, name string, old, dir bool) {
	id := a.tree.ID
	if old {
		id = a.tree.Before
	}
	fixed := repository.GitHubURL(a.project.URL, id, p, dir)
	head := a.history.Heads[a.branch.Name]
	latest := !old && id == head && head != ""
	branch := ""
	if head != "" && hasLinkPath(a.headFiles, p, dir) {
		branch = repository.GitHubURL(a.project.URL, a.branch.Name, p, dir)
	}
	if fixed != "" {
		openLabel, openURL := "在 GitHub 打开此版本", fixed
		versionLabel := "复制此版本链接"
		if latest {
			openLabel = "在 GitHub 打开"
			versionLabel = "复制固定版本链接"
			if branch != "" {
				openURL = branch
			}
		} else if old {
			openLabel = "在 GitHub 打开原文件"
			versionLabel = "复制原版本链接"
		}
		m.Item(openLabel).OnClick(func() { a.ctx.OpenURL(openURL) })
		addPair := func(label, link string) {
			if link == "" {
				return
			}
			m.Separator()
			m.Item(label).OnClick(func() { a.copy(link) })
			m.Item(label + "（Markdown）").OnClick(func() { a.copy(markdownLink(name, p, link, dir)) })
		}
		if latest {
			addPair("复制分支链接", branch)
			addPair(versionLabel, fixed)
		} else {
			addPair(versionLabel, fixed)
			addPair("复制分支链接", branch)
		}
		m.Separator()
	}
	m.Item("复制路径").OnClick(func() { a.copy(p) })
}

// 保留首版已具备的原生 Markdown、源码及左右 Diff 阅读体验，不重做通用阅读设施。
// 验证进入/返回、差异折叠展开、选择复制和跨阶段滚动位置恢复，保证连续阅读。
func (a *App) document(c palette) {
	b, d := a.branch, a.doc
	diff := d != nil && d.Diff && b.Mode == "diff"
	ui.Row().Style(s.Padding(5, 14), s.Align(s.Center), s.Gap(9), s.Height(46)).Children(func() {
		small("‹  工程结构", a.back, c)
		label(b.File, 14, c.ink).Style(a.sceneMotion(), s.Grow(1), s.MaxLines(1), s.FontWeight(600)).Tooltip(b.File).ContextMenu(func(m *ui.Menu) {
			old := a.previous || d != nil && d.ID == a.tree.Before
			name := ""
			if n := a.tree.Nodes[b.File]; n != nil && !n.Dir {
				if old {
					name = n.Prior.Name
				} else {
					name = n.Name
				}
			}
			a.pathMenu(m, b.File, name, old, false)
		})
		if d == nil {
			return
		}
		switch d.Kind {
		case "D":
			label("已删除 · 上一阶段", 12, c.red)
		case "A":
			label("新增", 12, c.green)
		case "R":
			label("原路径 "+d.From, 12, c.amber).Style(s.MaxWidth(220), s.MaxLines(1))
		case "上一阶段":
			label(d.Kind, 12, c.amber)
		}
		set := func(mode string) {
			a.remember()
			a.detach()
			b.Y = 0
			b.Mode = mode
			a.anchor = ""
			a.render()
		}
		if diff {
			small("收起上下文", func() {
				if a.source != nil && a.source.Diff != nil {
					a.source.Diff.CollapseAll()
				}
			}, c)
			label(a.tree.Before[:8]+"  →  "+a.tree.ID[:8], 12, c.muted)
			for _, v := range []struct {
				name string
				dir  int
			}{{"上一处", -1}, {"下一处", 1}} {
				small(v.name, func() {
					if a.source != nil {
						ds := a.source.Diff
						i, inside := ds.CurrentHunk()
						if !inside && v.dir < 0 {
							i++
						}
						if n := len(ds.Hunks()); n > 0 {
							ds.GoToHunk((i + v.dir + n) % n)
						}
					}
				}, c)
			}
		}
		if d.Diff {
			if diff {
				small("完整正文", func() { set("full") }, c)
			} else {
				small("左右差异", func() { set("diff") }, c)
			}
		}
		if d.Markdown && !diff {
			if b.Mode == "source" {
				small("预览", func() { set("full") }, c)
			} else {
				small("源码", func() { set("source") }, c)
			}
		}
		small("复制路径", func() { a.copy(b.File) }, c)
	})
	if d == nil {
		label("无法读取当前文件", 15, c.muted).Style(s.Padding(28))
		return
	}
	if d.Image == nil && (!d.Markdown || b.Mode == "source" || diff) {
		v := reading.ViewSource(d, diff)
		a.source = v
		y := b.Y
		a.ctx.After(time.Millisecond, func() {
			if a.source == v {
				v.Restore(y)
			}
		})
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	sc := ui.NewScrollState()
	a.paper = sc
	ui.ScrollView().Focusable().AutoFocus().TrackScroll(sc).Style(s.Grow(1), s.Align(s.Center), s.Padding(32, 26, 60), s.Background(c.paper)).Children(func() {
		if d.Image != nil {
			ui.Image(func() ui.ImageSource { return d.Image }).Style(s.MaxWidth(s.Fill))
			return
		}
		ui.Column().Style(s.MaxWidth(780), s.Width(s.Fill)).Children(func() {
			d.View(ctx, a.anchor, func(p, h string, old bool) { a.read(p, h, old) }, d.ID == a.tree.Before)
		})
	})
	if a.anchor == "" && b.Y > 0 {
		restorePaper(sc, float32(b.Y))
	}
}

// Images resolve after initial layout. Keep a clamped restoration pending
// until it fits, but never fight a reader who has started scrolling.
func restorePaper(sc *ui.ScrollState, y float32) {
	var last float32
	done := false
	ui.Watch(sc.MaxY, func(limit, _ float32) {
		if done || limit <= 0 {
			return
		}
		if sc.Scrolling() || last > 0 && (sc.Y() < last-1 || sc.Y() > last+1) {
			done = true
			return
		}
		last = min(y, limit)
		sc.ScrollTo(0, last)
		done = last == y
	})
}
