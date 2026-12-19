// Signup compares first-error and accumulated validation on identical requests.
package main

import (
	"fmt"
	"net/http/httptest"
	"sort"
	"strings"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/forms"
	"github.com/tedla-brandsema/valex/validators"
)

type Signup struct {
	Name string `field:"name" val:"min,size=3"`
	Age  int    `field:"age" val:"rangeint,min=18,max=120"`
}

func main() {
	reg := valex.NewRegistry()
	valex.MustRegisterDirectiveTo(reg, &validators.MinLengthValidator{})
	valex.MustRegisterDirectiveTo(reg, &validators.IntRangeValidator{})

	for _, query := range []string{"name=Al&age=abc", "name=Al&age=16", "name=Ada&age=25"} {
		for _, mode := range []string{"first", "all"} {
			validate := forms.ValidateWith
			if mode == "all" {
				validate = forms.ValidateAllWith
			}
			req := httptest.NewRequest("GET", "/signup?"+query, nil)
			var in Signup
			err := validate(req, &in, reg)
			if err == nil {
				fmt.Printf("%s %s -> accepted\n", query, mode)
				continue
			}
			var fields []string
			for path := range forms.FieldErrors(err) {
				fields = append(fields, path)
			}
			sort.Strings(fields)
			fmt.Printf("%s %s -> %d [%s]\n", query, mode, forms.Status(err), strings.Join(fields, ", "))
		}
	}

	// Output:
	// name=Al&age=abc first -> 422 [Age]
	// name=Al&age=abc all -> 422 [Age, Name]
	// name=Al&age=16 first -> 422 [Name]
	// name=Al&age=16 all -> 422 [Age, Name]
	// name=Ada&age=25 first -> accepted
	// name=Ada&age=25 all -> accepted
}
