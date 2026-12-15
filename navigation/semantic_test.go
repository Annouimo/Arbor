package navigation

import (
	"testing"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

func TestDescriptionCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name, fields, want string
	}{
		{"legacy", `method = "old"`, "old"},
		{"new", `description = "new"`, "new"},
		{"both", `method = "old", description = "new"`, "new"},
		{"explicit empty", `method = "old", description = ""`, ""},
		{"absent", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := semantics{}
			// Inline tables exercise both directory and file declarations.
			data := "[\".\"]\ncolumns = [\"dir\"]\nfiles.\"f.md\" = {" + tc.fields + "}\n"
			data += "[dir]\nname = \"Folder\"\nleaf = true\n"
			if tc.fields != "" {
				for _, field := range strings.Split(tc.fields, ", ") {
					data += field + "\n"
				}
			}
			if err := toml.Unmarshal([]byte(data), &s); err != nil {
				t.Fatal(err)
			}
			if got := s.info("dir", true); got != (Info{Name: "Folder", Description: tc.want, Leaf: true}) {
				t.Fatalf("directory: %+v", got)
			}
			if got := s.info("f.md", false); got != (Info{Description: tc.want}) {
				t.Fatalf("file: %+v", got)
			}
			if len(s["."].Columns) != 1 || s["."].Columns[0] != "dir" {
				t.Fatal("columns changed")
			}
		})
	}
}


func TestDescriptionSpellingDoesNotChangeEffectiveInfo(t *testing.T) {
	old, current := semantics{}, semantics{}
	if err := toml.Unmarshal([]byte("[dir]\nmethod = \"same\"\nfiles.\"f.md\" = {method = \"same\"}"), &old); err != nil {
		t.Fatal(err)
	}
	if err := toml.Unmarshal([]byte("[dir]\ndescription = \"same\"\nfiles.\"f.md\" = {description = \"same\"}"), &current); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"dir", "dir/f.md"} {
		if old.info(p, p == "dir") != current.info(p, p == "dir") {
			t.Fatalf("spelling changed effective annotation: %s", p)
		}
	}
}
