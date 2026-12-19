# Valex examples

Run a complete Go program to see what the caller receives on success
and failure. Each example has its own `main.go` and expected output.

With Go 1.22 or newer and a checkout, open a terminal at the repository
root, where `go.mod` and `examples` appear together. Run
`go run ./examples/programmatic` for a first check. Each folder below gives
its own command. Without a checkout, start with the
[Quickstart](../docs/quick-start.md) or [Cookbook](../docs/cookbook.md).

| Example | Features used | What it shows |
| --- | --- | --- |
| [Keep the last valid value](programmatic/) | Core only | A failed update to -1 leaves the previous count of 42 in place. |
| [Protect a booking](booking/) | Core only | Reject an invalid interval and retain both original hours. |
| [Check a record in Go](untagged/) | Catalog in Go | A function checks three users. The first passes, the second fails on the name and the third fails on age. |
| [Check a record with tags](validate-struct/) | Tags and catalog | Register the three rules used by the User struct. See which tag and directive rejected each invalid record. |
| [Combine checks in Go](seats/) | Catalog in Go | Give a missing seat count a different error from an order above capacity. |
| [Isolate a rule set](registries/) | Tags and catalog | Check the same address twice. Only the importer with the email directive registered accepts it. |
| [Normalize a username](chained/) | Tags and catalog | Trim and lowercase a name before checking its byte length. See why the order affects acceptance. |
| [Add a rule for pairs of seats](custom-directive/) | Tags with a custom directive | Register an even-number rule. Four seats pass and three fail. |
| [Report form errors](signup/) | Forms, tags and catalog | Compare the errors reported by two validation modes on identical requests. Field names print in alphabetical order. |
| [Validate a POST request](forms/) | Forms, tags and catalog | Submit three forms in memory. A short name and a malformed email each yield HTTP 422. |

To refresh the examples in the guides after editing `main.go` and its
expected `Output` comment, run `go test ./docs -run TestPublishedBlocks -update`
from the repository root. Check the result with `go test ./...`.
