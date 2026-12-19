// Booking checks a proposed change as a whole before replacing a reservation.
package main

import (
	"errors"
	"fmt"

	"github.com/tedla-brandsema/valex"
)

type Booking struct {
	Start, End int
}

func main() {
	ordered := valex.ValidatorFunc[Booking](func(b Booking) error {
		if b.End <= b.Start {
			return errors.New("end must be after start")
		}
		return nil
	})

	room := valex.ValidatedValue[Booking]{Validator: ordered}
	if err := room.Set(Booking{Start: 9, End: 11}); err != nil {
		fmt.Println(err)
		return
	}
	if err := room.Set(Booking{Start: 14, End: 13}); err != nil {
		fmt.Println("change rejected:", err)
	}
	current := room.Get()
	fmt.Printf("reserved: %02d:00 to %02d:00\n", current.Start, current.End)

	// Output:
	// change rejected: end must be after start
	// reserved: 09:00 to 11:00
}
