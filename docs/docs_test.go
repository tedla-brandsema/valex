package docs_test

import (
	"encoding/xml"
	"flag"
	"fmt"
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
	direct, directOutput := example(t, "programmatic")
	booking, bookingOutput := example(t, "booking")
	_, chained := example(t, "chained")
	_, custom := example(t, "custom-directive")
	_, forms := example(t, "forms")
	seats, seatsOutput := example(t, "seats")
	registries, registriesOutput := example(t, "registries")
	pages := map[string]map[string]string{
		"../README.md":          {"direct": direct, "catalog": "### int\n" + strings.TrimRight(tables, "\n")},
		"quick-start.md":        {"direct": direct, "direct-output": directOutput},
		"validating-records.md": {"untagged": untagged, "untagged-output": untaggedOutput, "struct": user, "struct-output": userOutput},
		"cookbook.md": {
			"signup": signup, "signup-output": signupOutput,
			"booking": booking, "booking-output": bookingOutput,
			"chained": chained, "custom": custom, "forms": forms,
			"seats": seats, "seats-output": seatsOutput,
			"registries": registries, "registries-output": registriesOutput,
		},
	}
	for path, blocks := range pages {
		src := read(t, path)
		if strings.Count(src, "<!-- valex:") != len(blocks) || strings.Count(src, "<!-- end -->") != len(blocks) {
			t.Fatalf("%s: unexpected block count", path)
		}
		want := src
		if path == "cookbook.md" {
			want = numberRecipes(t, src)
		}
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

func numberRecipes(t *testing.T, src string) string {
	t.Helper()
	intro, rest, ok := strings.Cut(src, "<!-- recipes -->")
	_, rest, end := strings.Cut(rest, "<!-- /recipes -->")
	if !ok || !end {
		t.Fatal("missing cookbook contents marker")
	}
	number := regexp.MustCompile("(?m)^---\n\n[*][*]Example [0-9]+ of [0-9]+[*][*]\n\n")
	rest = number.ReplaceAllString(rest, "")
	recipes := strings.Split(rest, "\n## ")
	if len(recipes) < 2 || strings.TrimSpace(recipes[0]) != "" {
		t.Fatal("expected recipe headings")
	}
	recipes = recipes[1:]
	var out strings.Builder
	out.WriteString(intro + "<!-- recipes -->\n## Find an example\n\n")
	for i, recipe := range recipes {
		title, _, _ := strings.Cut(recipe, "\n")
		fmt.Fprintf(&out, "%d. [%s](#%s)\n", i+1, title, headingID(title))
	}
	out.WriteString("<!-- /recipes -->")
	for i, recipe := range recipes {
		fmt.Fprintf(&out, "\n\n---\n\n**Example %d of %d**\n\n## %s", i+1, len(recipes), strings.TrimSpace(recipe))
	}
	return out.String() + "\n"
}

func headingID(title string) string {
	return strings.ReplaceAll(regexp.MustCompile("[^a-z0-9 -]").ReplaceAllString(strings.ToLower(title), ""), " ", "-")
}

// The quickstart and first recipe use only the core API and standard library.
func TestCoreExamples(t *testing.T) {
	for _, name := range []string{"programmatic", "booking"} {
		cmd := exec.Command("go", "list", "-f", "{{range .Imports}}{{println .}}{{end}}", "./examples/"+name)
		cmd.Dir = ".."
		imports, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range strings.Fields(string(imports)) {
			if strings.Contains(path, ".") && path != "github.com/tedla-brandsema/valex" {
				t.Errorf("%s: unexpected import %s", name, path)
			}
		}
	}
}

// Keep each download and its checked output in the intended exercise.
func TestLessonInputs(t *testing.T) {
	const base = "https://raw.githubusercontent.com/tedla-brandsema/valex/fd20f65b24dda8318eb92904a502d3724b5f843a/examples/"
	for _, tc := range []struct{ page, heading, download, output string }{
		{"quick-start.md", "Programmatic validation", "programmatic", "direct-output"},
		{"validating-records.md", "Programmatic validation", "untagged", "untagged-output"},
		{"validating-records.md", "Tag-based validation", "validate-struct", "struct-output"},
		{"cookbook.md", "Keep the last valid value", "", "booking-output"},
		{"cookbook.md", "Combine checks in Go", "", "seats-output"},
		{"cookbook.md", "Isolate a rule set", "", "registries-output"},
		{"cookbook.md", "Normalize a username", "chained", "chained"},
		{"cookbook.md", "Add a rule for pairs of seats", "custom-directive", "custom"},
		{"cookbook.md", "Report form errors", "signup", "signup-output"},
		{"cookbook.md", "Validate a POST request", "forms", "forms"},
	} {
		_, rest, found := strings.Cut(read(t, tc.page), "\n## "+tc.heading+"\n")
		body, _, _ := strings.Cut(rest, "\n## ")
		if !found || !strings.Contains(body, "<!-- valex:"+tc.output+" -->") {
			t.Errorf("%s: missing exercise or wrong output", tc.heading)
		}
		if tc.download != "" && strings.Count(body, "]("+base+tc.download+"/main.go)") != 1 {
			t.Errorf("%s: expected one download for %s", tc.heading, tc.download)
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
				if headingID(h[1]) == anchor {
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
