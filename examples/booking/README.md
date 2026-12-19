# Protect a room booking

Use the core API to compare the start and end of a proposed reservation.
An invalid change leaves the previous booking in place.

With Go 1.22 or later, run this command from the Valex repository root.

```sh
go run ./examples/booking
```

See the [cookbook](../../docs/cookbook.md#keep-the-last-valid-value)
for setup, expected output and a change to try.
