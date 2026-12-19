// Seats gives a missing count a different message from an out-of-range count.
package main

import (
	"fmt"

	"github.com/tedla-brandsema/valex"
	"github.com/tedla-brandsema/valex/validators"
)

func main() {
	seats := &validators.CompositeValidator[int]{
		Validators: []valex.Validator[int]{
			&validators.NonZeroValidator[int]{},
			&validators.IntRangeValidator{Min: 1, Max: 100},
		},
	}
	for _, n := range []int{0, 100, 101} {
		if err := seats.Validate(n); err != nil {
			fmt.Printf("%d: %v\n", n, err)
			continue
		}
		fmt.Printf("%d: accepted\n", n)
	}

	// Output:
	// 0: value is zero
	// 100: accepted
	// 101: value 101 is out of range [1, 100]
}
