package docs_test

import (
	"encoding/xml"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/validators"
)

var update = flag.Bool("update", false, "refresh marked documentation blocks")

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Treat the Output comment as an independently authored expectation.
// Updating Markdown must never bless whatever a broken program printed.
func example(t *testing.T, name string) (string, string) {
	t.Helper()
	src := read(t, filepath.Join("..", "examples", name, "main.go"))
	before, comment, ok := strings.Cut(src, "\n\t// Output:\n")
	if !ok || !strings.HasSuffix(comment, "\n}\n") {
		t.Fatalf("%s: expected Output comment at end of main", name)
	}
	lines := strings.Split(strings.TrimSuffix(comment, "\n}\n"), "\n")
	for i, line := range lines {
		value, ok := strings.CutPrefix(line, "\t// ")
		if !ok {
			t.Fatalf("%s: malformed output line %q", name, line)
		}
		lines[i] = value
	}
	want := strings.Join(lines, "\n")
	cmd := exec.Command("go", "run", "./examples/"+name)
	cmd.Dir = ".."
	got, err := cmd.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		t.Fatalf("%s: %v: %s", name, exit, exit.Stderr)
	}
	if err != nil || string(got) != want+"\n" {
		t.Fatalf("%s: got %q (%v), want %q", name, got, err, want)
	}
	code := strings.TrimRight(before, "\n") + "\n}"
	return "```go\n" + code + "\n```", "```text\n" + want + "\n```"
}

func TestPublishedBlocks(t *testing.T) {
	_, tables, ok := strings.Cut(read(t, "struct-tags.md"), "\n### int\n")
	tables, _, end := strings.Cut(tables, "\n## Custom directives")
	if !ok || !end || !strings.Contains(tables, "| `rangeint`") {
		t.Fatal("missing directive catalog")
	}
	user, userOutput := example(t, "validate-struct")
	signup, signupOutput := example(t, "signup")
	untagged, untaggedOutput := example(t, "untagged")
	direct, programmatic := example(t, "programmatic")
	_, chained := example(t, "chained")
	_, custom := example(t, "custom-directive")
	_, forms := example(t, "forms")
	pages := map[string]map[string]string{
		"../README.md":   {"direct": direct, "catalog": "### int\n" + strings.TrimRight(tables, "\n")},
		"quick-start.md": {"untagged": untagged, "untagged-output": untaggedOutput, "struct": user, "struct-output": userOutput},
		"cookbook.md":    {"signup": signup, "signup-output": signupOutput, "programmatic": programmatic, "chained": chained, "custom": custom, "forms": forms},
	}
	for path, blocks := range pages {
		src := read(t, path)
		if strings.Count(src, "<!-- valex:") != len(blocks) || strings.Count(src, "<!-- end -->") != len(blocks) {
			t.Fatalf("%s: unexpected block count", path)
		}
		want := src
		for id, body := range blocks {
			start := "<!-- valex:" + id + " -->\n"
			head, rest, found := strings.Cut(want, start)
			old, tail, closed := strings.Cut(rest, "<!-- end -->")
			if !found || !closed || strings.Contains(old, "<!-- valex:") {
				t.Fatalf("%s: invalid block %s", path, id)
			}
			want = head + start + body + "\n<!-- end -->" + tail
		}
		if src == want {
			continue
		}
		if !*update {
			t.Errorf("%s is stale: run go test ./docs -run TestPublishedBlocks -update", path)
			continue
		}
		if err := os.WriteFile(path, []byte(want), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

// The project uses relative inline Markdown links and simple heading anchors.
func TestLocalLinks(t *testing.T) {
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	pages, err := filepath.Glob(filepath.Join(root, "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatal("no documentation pages")
	}
	link := regexp.MustCompile(`\]\(([^ )]+)\)`)
	heading := regexp.MustCompile(`(?m)^#+ (.+)$`)
	punctuation := regexp.MustCompile("[^a-z0-9 -]")
	seen := map[string]bool{}
	count := 0
	examplePages, err := filepath.Glob(filepath.Join(root, "..", "examples", "*", "README.md"))
	if err != nil || len(examplePages) == 0 {
		t.Fatal("missing example pages")
	}
	pages = append(pages, filepath.Join(root, "..", "examples", "README.md"))
	pages = append(pages, examplePages...)
	for _, page := range append(pages, filepath.Join(root, "..", "README.md")) {
		for _, m := range link.FindAllStringSubmatch(read(t, page), -1) {
			if strings.Contains(m[1], "://") {
				continue
			}
			path, anchor, _ := strings.Cut(m[1], "#")
			if path == "" {
				path = page
			} else {
				path = filepath.Join(filepath.Dir(page), path)
			}
			count++
			seen[path] = true
			if stat, err := os.Stat(path); err == nil && stat.IsDir() {
				seen[filepath.Join(path, "README.md")] = true
			}
			if _, err := os.Stat(path); err != nil {
				t.Errorf("%s: %v", page, err)
				continue
			}
			if anchor == "" {
				continue
			}
			found := false
			for _, h := range heading.FindAllStringSubmatch(read(t, path), -1) {
				id := punctuation.ReplaceAllString(strings.ToLower(h[1]), "")
				if strings.ReplaceAll(id, " ", "-") == anchor {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: unknown anchor %s", page, m[1])
			}
		}
	}
	for _, page := range pages {
		if !seen[page] {
			t.Errorf("unlinked page %s", page)
		}
	}
	t.Logf("%d relative links across %d pages including README", count, len(pages)+1)
	for _, file := range []string{"assets/dependencies.svg", "assets/packages.svg", "assets/execution.svg", "assets/signup.svg"} {
		if !seen[filepath.Join(root, file)] {
			t.Errorf("unlinked diagram %s", file)
		}
		var svg struct {
			XMLName xml.Name `xml:"svg"`
			Title   string   `xml:"title"`
			ViewBox string   `xml:"viewBox,attr"`
		}
		if err := xml.Unmarshal([]byte(read(t, file)), &svg); err != nil || svg.Title == "" || svg.ViewBox == "" {
			t.Errorf("invalid diagram %s: %v", file, err)
		}
	}
}

func TestDocumentedStringLength(t *testing.T) {
	const name = "Zoë"
	if (&validators.MinLengthValidator{Size: 4}).Validate(name) != nil ||
		(&validators.MaxLengthValidator{Size: 3}).Validate(name) == nil ||
		(&validators.LengthRangeValidator{Min: 4, Max: 4}).Validate(name) != nil {
		t.Fatal("min, max and len should measure the four UTF-8 bytes in Zoë")
	}
}

func TestSeatChecks(t *testing.T) {
	seats := &validators.CompositeValidator[int]{
		Validators: []valex.Validator[int]{
			&validators.NonZeroValidator[int]{},
			&validators.IntRangeValidator{Min: 1, Max: 100},
		},
	}
	for n, want := range map[int]string{0: "value is zero", -1: "value -1 is out of range [1, 100]", 1: "", 100: "", 101: "value 101 is out of range [1, 100]"} {
		var got string
		if err := seats.Validate(n); err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("seats.Validate(%d) returned %q, want %q", n, got, want)
		}
	}
}
