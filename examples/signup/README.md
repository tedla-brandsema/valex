# Signup

Run `go run ./examples/signup` from the repository root. The same isolated
registry handles three requests in both validation modes. Field paths print
in alphabetical order so map iteration cannot change the output.

See the [walkthrough](../../docs/cookbook.md#report-form-errors) for the
difference between a failed conversion and an out-of-range value.
