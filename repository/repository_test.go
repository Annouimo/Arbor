package repository

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Use the system upload-pack behind a test-only SSH transport. No remote
// service, credentials or local-path support in the application are needed.
func TestRemoteLifecycle(t *testing.T) {
	ctx := t.Context()
	root := filepath.Join(t.TempDir(), "中文 工作区")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	remote := filepath.Join(root, "origin")
	if err := os.Mkdir(remote, 0700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = remote
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%q: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-b", "primary")
	git("config", "user.name", "Fixture")
	git("config", "user.email", "dev@example.org")
	commit := func(s string) string {
		if err := os.WriteFile(filepath.Join(remote, "file"), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		git("add", "file")
		git("commit", "-m", s)
		return git("rev-parse", "HEAD")
	}
	first := commit("one")
	second := commit("two")
	git("branch", "obsolete")
	t.Setenv("HOME", root)
	t.Setenv("ARBOR_FIXTURE", filepath.ToSlash(remote))
	// Git for Windows 也通过自带的 sh 执行 core.sshCommand。
	git("config", "--file", filepath.Join(root, ".gitconfig"), "core.sshCommand", `git upload-pack "$ARBOR_FIXTURE" #`)
	git("config", "--file", filepath.Join(root, ".gitconfig"), "ssh.variant", "ssh")
	r, err := Clone(ctx, root, "ssh://git@fixture.test/project.git")
	if err != nil {
		t.Fatal(err)
	}
	read := func(want string, args ...string) {
		t.Helper()
		v, e := r.Run(ctx, args...)
		if e != nil || strings.TrimSpace(v) != want {
			t.Fatalf("%v: %q want %q (%v)", args, v, want, e)
		}
	}
	read("true", "rev-parse", "--is-bare-repository")
	read("false", "rev-parse", "--is-shallow-repository")
	read(second, "rev-parse", "obsolete")
	git("checkout", "-b", "new")
	third := commit("three")
	git("branch", "-f", "primary", first)
	git("branch", "-D", "obsolete")
	if err = r.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	read("new", "symbolic-ref", "--short", "HEAD")
	read("new\nprimary", "for-each-ref", "--format=%(refname:short)", "refs/heads")
	read(first, "rev-parse", "primary")
	read(third, "rev-parse", "new")
	read("two", "show", second+":file")
	t.Setenv("ARBOR_FIXTURE", filepath.Join(root, "missing"))
	if r.Fetch(ctx) == nil {
		t.Fatal("expected a failed fetch")
	}
	read(third, "rev-parse", "new")
	read(first, "rev-parse", "primary")
	t.Setenv("ARBOR_FIXTURE", filepath.ToSlash(remote))
	if err := r.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestGitHubURL(t *testing.T) {
	for _, v := range []struct {
		remote, ref, path string
		dir               bool
		want              string
	}{
		{"https://github.com/Annouimo/Arbor.git", "main", "2026/中文 空格(#).md", false, "https://github.com/Annouimo/Arbor/blob/main/2026/%E4%B8%AD%E6%96%87%20%E7%A9%BA%E6%A0%BC%28%23%29.md"},
		{"git@github.com:Annouimo/Arbor.git", "dev/topic", "folder", true, "https://github.com/Annouimo/Arbor/tree/dev%2Ftopic/folder"},
		{"ssh://git@github.com/Annouimo/Arbor.git", "abc123", "x%y?.md", false, "https://github.com/Annouimo/Arbor/blob/abc123/x%25y%3F.md"},
		{"https://github.com/Annouimo/Arbor", "main", ".", true, "https://github.com/Annouimo/Arbor/tree/main"},
		{"https://gitlab.com/a/b.git", "main", "f", false, ""},
		{"https://github.com.evil.test/a/b", "main", "f", false, ""},
		{"https://github.com/a/b", "", "f", false, ""},
		{"https://person@github.com/a/b", "main", "f", false, ""},
	} {
		if got := GitHubURL(v.remote, v.ref, v.path, v.dir); got != v.want {
			t.Errorf("%s %s %s: got %q want %q", v.remote, v.ref, v.path, got, v.want)
		}
	}
}
