package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseTag(t *testing.T) {
	tests := []struct {
		tag  string
		want version
		ok   bool
	}{
		{"v1.2.3", version{"v", []int{1, 2, 3}, ""}, true},
		{"18.24.2-1", version{"", []int{18, 24, 2}, "-1"}, true},
		{"1.27", version{"", []int{1, 27}, ""}, true},
		{"14-vectorchord0.4.3-pgvectors0.2.0", version{"", []int{14}, "-vectorchord0.4.3-pgvectors0.2.0"}, true},
		{"latest", version{}, false},
		{"v", version{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			got, ok := parseTag(tt.tag)
			if ok != tt.ok {
				t.Fatalf("parseTag(%q) ok = %v, want %v", tt.tag, ok, tt.ok)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseTag(%q) = %#v, want %#v", tt.tag, got, tt.want)
			}
		})
	}
}

func TestVersionComparison(t *testing.T) {
	v123 := version{"v", []int{1, 2, 3}, ""}
	v130 := version{"v", []int{1, 3, 0}, ""}
	equal := version{"v", []int{1, 2, 3}, ""}

	if !v123.sameShape(v130) || !v123.sameShape(equal) {
		t.Error("versions with the same prefix/suffix/component count should share a shape")
	}
	if !v123.less(v130) {
		t.Error("v1.2.3 should be less than v1.3.0")
	}
	if v130.less(v123) || equal.less(v123) {
		t.Error("comparison must not report a greater or equal version as less")
	}
	if v123.sameShape(version{"", []int{1, 2, 3}, ""}) ||
		v123.sameShape(version{"v", []int{1, 2}, ""}) ||
		v123.sameShape(version{"v", []int{1, 2, 3}, "-alpine"}) {
		t.Error("versions differing in prefix, component count or suffix must not share a shape")
	}
}

func TestSplitName(t *testing.T) {
	tests := []struct {
		name, host, repo string
	}{
		{"alpine", "docker.io", "alpine"},
		{"library/nginx", "docker.io", "library/nginx"},
		{"ghcr.io/foo/bar", "ghcr.io", "foo/bar"},
		{"quay.io/foo", "quay.io", "foo"},
		{"localhost:5000/foo/bar", "localhost:5000", "foo/bar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, repo := splitName(tt.name)
			if host != tt.host || repo != tt.repo {
				t.Errorf("splitName(%q) = (%q, %q), want (%q, %q)", tt.name, host, repo, tt.host, tt.repo)
			}
		})
	}
}

func TestParseTime(t *testing.T) {
	for _, s := range []string{"2026-01-01T00:00:00Z", "2026-01-01T00:00:00.123456789Z"} {
		if _, ok := parseTime(s); !ok {
			t.Errorf("parseTime(%q) should succeed", s)
		}
	}
	for _, s := range []string{"", "not-a-time", "1999-01-01T00:00:00Z"} {
		if _, ok := parseTime(s); ok {
			t.Errorf("parseTime(%q) should fail", s)
		}
	}
}

func TestSplitList(t *testing.T) {
	got := splitList(" docker.io/redis, ,postgres ,, ghcr.io/foo ")
	want := map[string]bool{"docker.io/redis": true, "postgres": true, "ghcr.io/foo": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("splitList() = %#v, want %#v", got, want)
	}
}

type fakeLister struct {
	available []string
	releases  map[string]time.Time
	err       error
}

func (f *fakeLister) tags(string) ([]string, error) { return f.available, f.err }
func (f *fakeLister) released(tag string) time.Time { return f.releases[tag] }

func TestResolve(t *testing.T) {
	now := time.Date(2026, 1, 30, 0, 0, 0, 0, time.UTC)
	minAge := 7 * 24 * time.Hour
	old := now.Add(-30 * 24 * time.Hour)
	recent := now.Add(-24 * time.Hour)

	tests := []struct {
		name      string
		tag       string
		lister    *fakeLister
		wantTag   string
		wantNote  string
		wantError bool
	}{
		{
			name:     "picks highest eligible version and reports held back ones",
			tag:      "v1.2.3",
			lister:   &fakeLister{available: []string{"v1.2.3", "v1.2.4", "v1.3.0"}, releases: map[string]time.Time{"v1.2.4": old, "v1.3.0": recent}},
			wantTag:  "v1.2.4",
			wantNote: "held back: v1.3.0 (1d old)",
		},
		{
			name:     "holds back every candidate that is too new",
			tag:      "v1.2.3",
			lister:   &fakeLister{available: []string{"v1.2.3", "v1.3.0"}, releases: map[string]time.Time{"v1.3.0": recent}},
			wantNote: "held back: v1.3.0 (1d old)",
		},
		{
			name:     "never selects a tag with unknown age",
			tag:      "v1.2.3",
			lister:   &fakeLister{available: []string{"v1.2.3", "v1.3.0"}, releases: map[string]time.Time{}},
			wantNote: "unknown age",
		},
		{
			name:   "no newer tag",
			tag:    "v1.2.3",
			lister: &fakeLister{available: []string{"v1.2.2", "v1.2.3"}, releases: map[string]time.Time{"v1.2.3": old}},
		},
		{
			name:   "different tag shape is ignored",
			tag:    "v1.2.3",
			lister: &fakeLister{available: []string{"v1.2.3", "v1.2.4-alpha"}, releases: map[string]time.Time{"v1.2.4-alpha": old}},
		},
		{
			name:     "unversioned current tag",
			tag:      "latest",
			lister:   &fakeLister{available: []string{"latest"}, releases: map[string]time.Time{}},
			wantNote: "unversioned tag",
		},
		{
			name:      "tag listing failure is propagated",
			tag:       "v1.2.3",
			lister:    &fakeLister{err: os.ErrPermission},
			wantError: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolve("example/image", tt.tag, minAge, now, tt.lister)
			if got.name != "example/image" || got.tag != tt.tag {
				t.Fatalf("result identity = (%q, %q)", got.name, got.tag)
			}
			if (got.err != nil) != tt.wantError {
				t.Fatalf("error = %v, wantError %v", got.err, tt.wantError)
			}
			if got.newTag != tt.wantTag {
				t.Errorf("newTag = %q, want %q", got.newTag, tt.wantTag)
			}
			if tt.wantNote != "" && !strings.Contains(got.note, tt.wantNote) {
				t.Errorf("note = %q, want to contain %q", got.note, tt.wantNote)
			}
			if tt.wantNote == "" && got.note != "" {
				t.Errorf("note = %q, want empty", got.note)
			}
		})
	}
}

func TestApplyUpdates(t *testing.T) {
	contents := map[string][]string{
		"a.yaml": {
			"services:\n",
			"    image: ghcr.io/foo/bar:v1.2.3\n",
			"    image: ghcr.io/foo/bar:v1.2.3 # second occurrence, not recorded\n",
		},
		"b.yaml": {"    image: docker.io/foo/baz:v2.0.0\n"},
	}
	occurrences := map[ref][]occurrence{
		{"ghcr.io/foo/bar", "v1.2.3"}: {{"a.yaml", 1}},
	}
	results := []result{
		{name: "ghcr.io/foo/bar", tag: "v1.2.3", newTag: "v1.3.0"},
		{name: "docker.io/foo/baz", tag: "v2.0.0", note: "held back"},
	}

	changed, updates := applyUpdates(contents, occurrences, results)
	if updates != 1 || !changed["a.yaml"] || len(changed) != 1 {
		t.Fatalf("changed = %#v, updates = %d; want only a.yaml with 1 update", changed, updates)
	}
	if want := "    image: ghcr.io/foo/bar:v1.3.0\n"; contents["a.yaml"][1] != want {
		t.Errorf("line 1 = %q, want %q", contents["a.yaml"][1], want)
	}
	if contents["a.yaml"][0] != "services:\n" || !strings.Contains(contents["a.yaml"][2], ":v1.2.3") {
		t.Error("applyUpdates must not touch lines that were not recorded")
	}
	if contents["b.yaml"][0] != "    image: docker.io/foo/baz:v2.0.0\n" {
		t.Error("a result without newTag must not change any file")
	}
}

func TestDependabotIgnores(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".github"), 0o755); err != nil {
		t.Fatal(err)
	}
	data := "version: 2\nupdates:\n  - ignore:\n      - dependency-name: \"redis\"\n      - dependency-name: postgres\n"
	if err := os.WriteFile(filepath.Join(root, ".github", "dependabot.yaml"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	got := dependabotIgnores(root)
	want := map[string]bool{"redis": true, "postgres": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("dependabotIgnores() = %#v, want %#v", got, want)
	}
}

func TestComposeFiles(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "docker-compose")
	if err := os.MkdirAll(filepath.Join(base, "nginx"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		filepath.Join(base, "docker-compose.yaml"),
		filepath.Join(base, "nginx", "docker-compose.yaml"),
		filepath.Join(base, "README.md"),
		filepath.Join(base, "nginx", "notes.txt"),
	} {
		if err := os.WriteFile(name, []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := composeFiles(base)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(base, "docker-compose.yaml"), filepath.Join(base, "nginx", "docker-compose.yaml")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("composeFiles() = %#v, want %#v", got, want)
	}
}
