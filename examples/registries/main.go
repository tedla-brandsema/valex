// Registries checks whether two importers can use the same directive independently.
package main

import (
	"errors"
	"fmt"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/validators"
)

type Contact struct {
	Email string `val:"email"`
}

func check(source string, reg *valex.Registry) {
	in := Contact{Email: "ada@example.com"}
	err := reg.ValidateStruct(&in)
	var unknown *valex.UnknownDirectiveError
	switch {
	case err == nil:
		fmt.Println(source, "accepted")
	case errors.As(err, &unknown):
		fmt.Println(source, "missing email directive")
	default:
		fmt.Println(source, err)
	}
}

func main() {
	customers := valex.NewRegistry()
	suppliers := valex.NewRegistry()
	valex.MustRegisterDirectiveTo(customers, &validators.EmailValidator{})

	check("customers", customers)
	check("suppliers", suppliers)

	// Output:
	// customers accepted
	// suppliers missing email directive
}
