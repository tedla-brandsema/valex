package validators

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	neturl "net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tedla-brandsema/tagex"
	"github.com/tedla-brandsema/valex"
)

// The tests in this file exercise the catalog through the real struct-tag path
// — register, then ValidateStruct — rather than by calling Validate directly.
// That is the only way to cover a directive's Name, Mode and Handle wiring: a
// unit test on Validate passes even if Name returns the wrong string or Handle
// forgets to propagate the error.
//
// TestCatalogCoversEveryDirective keeps the table honest: it parses the package
// source and fails when a directive exists that no case below drives, so adding
// a directive without a case is a build-time-visible mistake rather than a
// silent coverage hole. TestCatalogIsDocumented extends that to the three
// catalog tables an adopter reads — doc.go, docs/struct-tags.md, and README.md.
//
// Only tag directives are covered here. The programmatic validators
// (CmpRangeValidator, NonZeroValidator, CompositeValidator) have no Handle and
// never reach the "val" tag by design; they are tested in validators_test.go.

// catalogCase drives one directive end to end: register it, tag a field with
// it, then assert good passes and bad fails.
type catalogCase struct {
	register func(*valex.Registry)
	typeName string              // Go type of the directive, for the completeness guard
	name     string              // what Name() reports, for the documentation guard
	mode     tagex.DirectiveMode // what Mode() reports, pinned by TestCatalogIsEvalOnly
	tag      string              // the "val" tag body, params included
	typ      reflect.Type        // type of the field being validated
	good     any                 // must validate
	bad      any                 // must not validate
}

// Every built-in directive also supports direct validation of the same type.
type catalogRule[T any] interface {
	tagex.Directive[T]
	valex.Validator[T]
}

// newCase builds a case for directive d. T — and so the field type — is
// inferred from d's Handle method, which means a case can never be written
// against a type the directive does not actually accept.
func newCase[T any](d catalogRule[T], tag string, good, bad T) catalogCase {
	return catalogCase{
		register: func(r *valex.Registry) { valex.MustRegisterDirectiveTo(r, d) },
		typeName: reflect.TypeOf(d).Elem().Name(),
		name:     d.Name(),
		mode:     d.Mode(),
		tag:      tag,
		typ:      reflect.TypeFor[T](),
		good:     good,
		bad:      bad,
	}
}

func mustParseTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("parsing fixture time %q: %v", s, err)
	}
	return v
}

// catalogCases returns one case per directive in the catalog, in the same order
// as the godoc catalog in doc.go.
func catalogCases(t *testing.T) []catalogCase {
	t.Helper()

	var (
		early  = mustParseTime(t, "2023-06-01T00:00:00Z")
		middle = mustParseTime(t, "2024-06-01T00:00:00Z")
		late   = mustParseTime(t, "2025-06-01T00:00:00Z")
	)

	return []catalogCase{
		// int
		newCase(&IntRangeValidator{}, "rangeint,min=0,max=120", 30, 200),
		newCase(&MinIntValidator{}, "minint,min=5", 5, 4),
		newCase(&MaxIntValidator{}, "maxint,max=5", 5, 6),
		newCase(&NonNegativeIntValidator{}, "posint", 0, -1),
		newCase(&NonPositiveIntValidator{}, "negint", 0, 1),
		newCase(&NonZeroIntValidator{}, "!zeroint", 1, 0),
		newCase(&OneOfIntValidator{}, "oneofint,values=1|2|3", 2, 4),

		// float64
		newCase(&Float64RangeValidator{}, "rangefloat,min=0,max=1", 0.5, 1.5),
		newCase(&MinFloat64Validator{}, "minfloat,min=1.5", 1.5, 1.4),
		newCase(&MaxFloat64Validator{}, "maxfloat,max=1.5", 1.5, 1.6),
		newCase(&NonNegativeFloat64Validator{}, "posfloat", 0, -0.1),
		newCase(&NonPositiveFloat64Validator{}, "negfloat", 0, 0.1),
		newCase(&NonZeroFloat64Validator{}, "!zerofloat", 1.5, 0),
		newCase(&OneOfFloat64Validator{}, "oneoffloat,values=1.5|2.5", 2.5, 3.5),

		// string
		newCase(&UrlValidator{}, "url", "https://example.com/a", "not a url"),
		newCase(&EmailValidator{}, "email", "gopher@example.com", "gopher at example"),
		newCase(&NonEmptyStringValidator{}, "!empty", "x", ""),
		newCase(&MinLengthValidator{}, "min,size=3", "abc", "ab"),
		newCase(&MaxLengthValidator{}, "max,size=3", "abc", "abcd"),
		newCase(&LengthRangeValidator{}, "len,min=2,max=4", "abc", "abcde"),
		newCase(&RegexValidator{}, "regex,pattern='^[a-z]+$'", "abc", "ABC"),
		newCase(&PrefixValidator{}, "prefix,value=go", "gopher", "rustacean"),
		newCase(&SuffixValidator{}, "suffix,value=er", "gopher", "gophers"),
		newCase(&ContainsValidator{}, "contains,value=phe", "gopher", "rustacean"),
		newCase(&OneOfStringValidator{}, "oneof,values=a|b|c", "b", "d"),
		newCase(&AlphaNumericValidator{}, "alphanum", "abc123", "abc-123"),
		newCase(&MACAddressValidator{}, "mac", "00:1b:63:84:45:e6", "00:1b:63"),
		newCase(&IpValidator{}, "ip", "192.0.2.1", "999.0.2.1"),
		newCase(&IPv4Validator{}, "ipv4", "192.0.2.1", "2001:db8::1"),
		newCase(&IPv6Validator{}, "ipv6", "2001:db8::1", "192.0.2.1"),
		newCase(&HostnameValidator{}, "hostname", "example.com", "-bad-.com"),
		newCase(&IPCIDRValidator{}, "cidr", "192.0.2.0/24", "192.0.2.0/33"),
		newCase(&UUIDValidator{}, "uuid", "f81d4fae-7dec-41d0-a765-00a0c91e6bf6", "not-a-uuid"),
		newCase(&Base64Validator{}, "base64", "aGVsbG8=", "!!!not base64!!!"),
		newCase(&HexValidator{}, "hex", "0xdeadbeef", "0xnothex"),
		newCase(&XMLValidator{}, "xml", "<a>b</a>", "<a>b"),
		newCase(&JSONValidator{}, "json", `{"a":1}`, `{"a":`),
		newCase(&TimeValidator{}, "time", "2024-06-01T00:00:00Z", "01/06/2024"),

		// time.Time
		newCase(&NonZeroTimeValidator{}, "!zerotime", middle, time.Time{}),
		newCase(&TimeBeforeValidator{}, "beforetime,before=2024-06-01T00:00:00Z", early, late),
		newCase(&TimeAfterValidator{}, "aftertime,after=2024-06-01T00:00:00Z", late, early),
		newCase(&TimeBetweenValidator{}, "betweentime,start=2023-06-01T00:00:00Z,end=2025-06-01T00:00:00Z", middle, mustParseTime(t, "2026-06-01T00:00:00Z")),

		// time.Duration
		newCase(&PositiveDurationValidator{}, "posduration", time.Second, -time.Second),
		newCase(&NonZeroDurationValidator{}, "!zeroduration", time.Second, 0),

		// net.IP
		newCase(&NonZeroIPValidator{}, "!zeroip", net.ParseIP("192.0.2.1"), net.IPv4zero),
		newCase(&IPRangeValidator{}, "iprange,start=192.0.2.1,end=192.0.2.9", net.ParseIP("192.0.2.5"), net.ParseIP("192.0.2.99")),

		// url.URL
		newCase(&NonZeroURLValidator{}, "!zerourl", neturl.URL{Scheme: "https", Host: "example.com"}, neturl.URL{}),
	}
}

// newCatalogRegistry registers every case into one isolated registry. Using
// NewRegistry rather than the package-level default both keeps these tests off
// the global (which tag_test.go already populates) and proves the whole catalog
// can coexist in a single registry without a name collision.
func newCatalogRegistry(t *testing.T, cases []catalogCase) *valex.Registry {
	t.Helper()
	r := valex.NewRegistry()
	for _, c := range cases {
		c.register(r)
	}
	return r
}

// structFor builds a single-field struct tagged with c.tag, holding val.
func structFor(t *testing.T, c catalogCase, val any) any {
	t.Helper()
	st := reflect.StructOf([]reflect.StructField{{
		Name: "Field",
		Type: c.typ,
		Tag:  reflect.StructTag(`val:"` + c.tag + `"`),
	}})
	p := reflect.New(st)
	p.Elem().Field(0).Set(reflect.ValueOf(val))
	return p.Interface()
}

// TestCatalogTagPath drives every directive through ValidateStruct, which is
// what an adopter actually uses. It covers Name — the tag only resolves if the
// registered name matches — and Handle, including that Handle propagates the
// error Validate returns. Mode is pinned separately by TestCatalogIsEvalOnly,
// because these directives return their input unchanged and so behave the same
// either way here.
func TestCatalogTagPath(t *testing.T) {
	cases := catalogCases(t)
	reg := newCatalogRegistry(t, cases)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := reg.ValidateStruct(structFor(t, c, c.good)); err != nil {
				t.Errorf("val:%q with good value %#v: want nil, got %v", c.tag, c.good, err)
			}

			err := reg.ValidateStruct(structFor(t, c, c.bad))
			if err == nil {
				t.Fatalf("val:%q with bad value %#v: want an error, got nil", c.tag, c.bad)
			}
			// The failure must come from the directive rejecting the value, not
			// from a malformed tag or an unregistered name — those would also be
			// non-nil and would quietly hide a broken directive.
			var unknown *valex.UnknownDirectiveError
			if errors.As(err, &unknown) {
				t.Fatalf("val:%q: directive not registered under that name: %v", c.tag, err)
			}
			var parseErr *valex.DirectiveParseError
			if errors.As(err, &parseErr) {
				t.Fatalf("val:%q: malformed tag, not a validation failure: %v", c.tag, err)
			}
			var paramErr *valex.ParamParseError
			if errors.As(err, &paramErr) {
				t.Fatalf("val:%q: malformed param, not a validation failure: %v", c.tag, err)
			}
		})
	}
}

// TestCatalogTagNameMatchesDirective pins each tag string to the name the
// directive reports, so a rename in Name() cannot silently leave the table (and
// the documentation built from these names) pointing at the old spelling.
func TestCatalogTagNameMatchesDirective(t *testing.T) {
	for _, c := range catalogCases(t) {
		name, _, _ := strings.Cut(c.tag, ",")
		if name != c.name {
			t.Errorf("%s: tag %q starts with %q, but Name() reports %q", c.typeName, c.tag, name, c.name)
		}
	}
}

// catalogParamVariants covers optional parameters that the primary table does
// not reach. Every case above uses the smallest tag that names the directive,
// which leaves an optional param's ConvertParam — where the raw tag text is
// parsed — entirely unexercised.
func catalogParamVariants(t *testing.T) []catalogCase {
	t.Helper()
	return []catalogCase{
		// uuid defaults to version 4; version= selects another.
		newCase(&UUIDValidator{}, "uuid,version=1",
			"c232ab00-9414-11ec-b3c8-9e6bdeced846",  // v1
			"f81d4fae-7dec-41d0-a765-00a0c91e6bf6"), // v4, so wrong version
		// time defaults to RFC3339; format= supplies another layout. The layout
		// is single-quoted because it contains commas.
		newCase(&TimeValidator{}, "time,format='Mon, 02 Jan 2006'",
			"Sat, 01 Jun 2024", "2024-06-01T00:00:00Z"),
	}
}

func TestCatalogParamVariants(t *testing.T) {
	cases := catalogParamVariants(t)
	reg := newCatalogRegistry(t, cases)

	for _, c := range cases {
		t.Run(c.tag, func(t *testing.T) {
			if err := reg.ValidateStruct(structFor(t, c, c.good)); err != nil {
				t.Errorf("val:%q with good value %#v: want nil, got %v", c.tag, c.good, err)
			}
			if err := reg.ValidateStruct(structFor(t, c, c.bad)); err == nil {
				t.Errorf("val:%q with bad value %#v: want an error, got nil", c.tag, c.bad)
			}
		})
	}
}

// timeLayoutNames is the mapping TimeValidator.ConvertParam promises: the
// well-known layout names it accepts for format=, alongside a raw layout. It is
// written out here rather than derived from the switch, so that a name wired to
// the wrong layout fails — formatting with the layout below and parsing with the
// one the switch chose would disagree.
var timeLayoutNames = map[string]string{
	"ANSIC":       time.ANSIC,
	"UnixDate":    time.UnixDate,
	"RubyDate":    time.RubyDate,
	"RFC822":      time.RFC822,
	"RFC822Z":     time.RFC822Z,
	"RFC850":      time.RFC850,
	"RFC1123":     time.RFC1123,
	"RFC1123Z":    time.RFC1123Z,
	"RFC3339":     time.RFC3339,
	"RFC3339Nano": time.RFC3339Nano,
	"Kitchen":     time.Kitchen,
	"Stamp":       time.Stamp,
	"StampMilli":  time.StampMilli,
	"StampMicro":  time.StampMicro,
	"StampNano":   time.StampNano,
}

// TestTimeDirectiveLayoutNames covers every built-in layout name the README and
// the catalog advertise for the time directive's format parameter. Only the
// raw-layout path is reachable from the main table, which leaves the entire name
// mapping — the part a user is most likely to reach for — unexercised.
func TestTimeDirectiveLayoutNames(t *testing.T) {
	reg := valex.NewRegistry()
	valex.MustRegisterDirectiveTo(reg, &TimeValidator{})

	ref := mustParseTime(t, "2024-06-01T15:04:05Z")

	for name, layout := range timeLayoutNames {
		t.Run(name, func(t *testing.T) {
			c := catalogCase{
				tag: "time,format=" + name,
				typ: reflect.TypeFor[string](),
			}
			if err := reg.ValidateStruct(structFor(t, c, ref.Format(layout))); err != nil {
				t.Errorf("format=%s: %q should parse as %s, got %v",
					name, ref.Format(layout), layout, err)
			}
			if err := reg.ValidateStruct(structFor(t, c, "not-a-time")); err == nil {
				t.Errorf("format=%s: %q should not parse, got nil", name, "not-a-time")
			}
		})
	}
}

// TestCatalogParamsDoNotLeak pins the property that makes a single registered
// directive safe to share: parameters are bound per validation, not onto the
// registered instance. If they were bound onto it, the version=1 tag below
// would leave Version at 1 and the following default-version field would be
// judged against the wrong version — and, worse, two goroutines validating
// different tags would race over one struct.
func TestCatalogParamsDoNotLeak(t *testing.T) {
	reg := valex.NewRegistry()
	valex.MustRegisterDirectiveTo(reg, &UUIDValidator{})

	const (
		v1 = "c232ab00-9414-11ec-b3c8-9e6bdeced846"
		v4 = "f81d4fae-7dec-41d0-a765-00a0c91e6bf6"
	)
	data := &struct {
		Explicit string `val:"uuid,version=1"`
		Default  string `val:"uuid"`
	}{Explicit: v1, Default: v4}

	if err := reg.ValidateStruct(data); err != nil {
		t.Fatalf("version=1 and default-version fields sharing one registered directive: %v", err)
	}
}

// TestCatalogIsEvalOnly pins every catalog directive to EvalMode.
//
// docs/struct-tags.md defines the two modes as EvalMode to validate and MutMode
// to write Handle's return value back to the field (normalization). Every
// directive here validates, so EvalMode is the catalog's contract — the README's
// chaining guidance depends on it, since only a MutMode segment feeds a changed
// value to the next one.
//
// The drift is otherwise undetectable from outside: these directives return
// their input unchanged, so a MutMode one writes back an identical value and
// behaves the same — until the field is one tagex cannot set, where the switch
// turns a passing validation into a FieldSetError.
func TestCatalogIsEvalOnly(t *testing.T) {
	for _, c := range catalogCases(t) {
		if c.mode != tagex.EvalMode {
			t.Errorf("%s (%q): Mode() is %v, want tagex.EvalMode — catalog directives validate, they do not mutate",
				c.typeName, c.name, c.mode)
		}
	}
}

// TestCatalogCoversEveryDirective is the guard that keeps this file from
// rotting. It parses the package for types with a Handle method — the method
// that makes a type a tagex.Directive — and requires a case for each.
func TestCatalogCoversEveryDirective(t *testing.T) {
	inSource := directiveTypesInSource(t)

	inTable := make(map[string]bool)
	for _, c := range catalogCases(t) {
		if inTable[c.typeName] {
			t.Errorf("%s appears twice in the catalog table", c.typeName)
		}
		inTable[c.typeName] = true
	}

	for name := range inSource {
		if !inTable[name] {
			t.Errorf("%s is a directive but has no case in catalogCases; add one so its tag path is covered", name)
		}
	}
	for name := range inTable {
		if !inSource[name] {
			t.Errorf("catalogCases has a case for %s, which is no longer a directive in this package", name)
		}
	}
}

// TestCatalogIsDocumented requires every directive name to appear in both
// catalogs an adopter reads. A directive that ships undocumented is unusable in
// practice, since the tag name is the only way to reach it.
func TestCatalogIsDocumented(t *testing.T) {
	docs := map[string]string{
		"doc.go":                 readFile(t, "doc.go"),
		"../docs/struct-tags.md": readFile(t, filepath.Join("..", "docs", "struct-tags.md")),
		"../README.md":           readFile(t, filepath.Join("..", "README.md")),
	}

	for _, c := range catalogCases(t) {
		for path, body := range docs {
			if !mentionsDirective(body, c.name) {
				t.Errorf("directive %q (%s) is not documented in %s", c.name, c.typeName, path)
			}
		}
	}
}

// mentionsDirective reports whether body names the directive as a standalone
// token. It deliberately does not parse either table's layout, so reformatting
// the documentation cannot break the test — only dropping a directive can.
func mentionsDirective(body, name string) bool {
	for i := 0; i+len(name) <= len(body); i++ {
		if body[i:i+len(name)] != name {
			continue
		}
		if i > 0 && isTokenByte(body[i-1]) {
			continue
		}
		if end := i + len(name); end < len(body) && isTokenByte(body[end]) {
			continue
		}
		return true
	}
	return false
}

func isTokenByte(b byte) bool {
	return b == '!' || b == '-' || b == '_' ||
		(b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// directiveTypesInSource returns the names of every type in this package that
// declares a Handle method on a pointer receiver.
func directiveTypesInSource(t *testing.T) map[string]bool {
	t.Helper()

	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("globbing package source: %v", err)
	}

	found := make(map[string]bool)
	fset := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", path, err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "Handle" || fn.Recv == nil || len(fn.Recv.List) != 1 {
				continue
			}
			star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			if ident, ok := star.X.(*ast.Ident); ok {
				found[ident.Name] = true
			}
		}
	}

	if len(found) == 0 {
		t.Fatal("found no directives in the package source; the parser above is broken, not the catalog")
	}
	return found
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(b)
}
