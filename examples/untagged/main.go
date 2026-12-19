// Untagged checks a whole User in Go without registering directives.
package main

import (
	"fmt"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/validators"
)

type User struct {
	Name  string
	Email string
	Age   int
}

func main() {
	name := &validators.MinLengthValidator{Size: 3}
	email := &validators.EmailValidator{}
	age := &validators.IntRangeValidator{Min: 0, Max: 120}

	check := valex.ValidatorFunc[User](func(u User) error {
		if err := name.Validate(u.Name); err != nil {
			return fmt.Errorf("Name: %w", err)
		}
		if err := email.Validate(u.Email); err != nil {
			return fmt.Errorf("Email: %w", err)
		}
		if err := age.Validate(u.Age); err != nil {
			return fmt.Errorf("Age: %w", err)
		}
		return nil
	})

	users := []User{
		{Name: "Gopher", Email: "gopher@example.com", Age: 30},
		{Name: "Al", Email: "gopher@example.com", Age: 30},
		{Name: "Gopher", Email: "gopher@example.com", Age: 200},
	}
	for _, u := range users {
		if err := check.Validate(u); err != nil {
			fmt.Printf("%q invalid: %v\n", u.Name, err)
			continue
		}
		fmt.Printf("%q valid\n", u.Name)
	}

	// Output:
	// "Gopher" valid
	// "Al" invalid: Name: value Al is shorter than minimum length 3
	// "Gopher" invalid: Age: value 200 is out of range [0, 120]
}
