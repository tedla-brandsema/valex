package forms

import (
	"testing"

	"github.com/tedla-brandsema/tagex"
)

// FuzzSplitFormTag exercises the field-tag parser and its parameter handoff.
// Tags are trusted source-code configuration in normal use, but malformed input
// must still return an error rather than panic during application startup or a
// request.
func FuzzSplitFormTag(f *testing.F) {
	for _, tag := range []string{
		"",
		"name",
		",max=2",
		"name,required=true,default=x",
		"name,,max=2,",
		"name,max",
		"name,=1",
		"name,max=",
		"name,default=a=b",
	} {
		f.Add(tag)
	}

	f.Fuzz(func(t *testing.T, tag string) {
		args, err := splitFormTag(tag)
		if err != nil {
			return
		}
		if _, ok := args["key"]; !ok {
			t.Fatal("successful parse omitted positional key")
		}

		var directive fieldDirective
		_ = tagex.ProcessParams(&directive, args) // must not panic
	})
}
