package forms_test

import (
	"errors"
	"net/url"
	"reflect"
	"testing"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/forms"
	"github.com/tedla-brandsema/valex/validators"
)

// Age can fail binding while the only validation rule (Name) passes.
type hookProbe struct {
	Age   int    `field:"age"`
	Name  string `field:"name" val:"min,size=3"`
	calls []string
}

func (p *hookProbe) Before() error       { p.calls = append(p.calls, "Before"); return nil }
func (p *hookProbe) Success() error      { p.calls = append(p.calls, "Success"); return nil }
func (p *hookProbe) Failure(error) error { p.calls = append(p.calls, "Failure"); return nil }

func TestFormHookBoundary(t *testing.T) {
	reg := valex.NewRegistry()
	valex.MustRegisterDirectiveTo(reg, &validators.MinLengthValidator{})
	for _, tc := range []struct {
		name, age, user   string
		all               bool
		wantCalls, fields []string
	}{
		{"first stops before hooks", "abc", "Ada", false, nil, []string{"Age"}},
		{"all keeps bind error despite Success", "abc", "Ada", true, []string{"Before", "Success"}, []string{"Age"}},
		{"all combines stages", "abc", "Al", true, []string{"Before", "Failure"}, []string{"Age", "Name"}},
		{"valid submission", "25", "Ada", true, []string{"Before", "Success"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := postForm(url.Values{"age": {tc.age}, "name": {tc.user}})
			var p hookProbe
			validate := forms.ValidateWith
			if tc.all {
				validate = forms.ValidateAllWith
			}
			err := validate(req, &p, reg)
			if !reflect.DeepEqual(p.calls, tc.wantCalls) {
				t.Errorf("calls %v, want %v", p.calls, tc.wantCalls)
			}
			if len(tc.fields) == 0 {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var failure *forms.Error
			if !errors.As(err, &failure) || failure.StatusCode() != 422 {
				t.Fatalf("expected 422, got %v", err)
			}
			fields := forms.FieldErrors(err)
			if len(fields) != len(tc.fields) {
				t.Fatalf("fields %v, want %v", fields, tc.fields)
			}
			for _, name := range tc.fields {
				if fields[name] == nil {
					t.Errorf("missing %s", name)
				}
			}
		})
	}
}
