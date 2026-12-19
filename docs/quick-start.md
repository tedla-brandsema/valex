# Quickstart

Protect a working setting from an invalid update using a rule you write
in Go. The only Valex package you need is `valex`.

## Introduction

Suppose a service runs 42 workers to process queued jobs. An operator
can change that count while the service is running. A count of zero
would leave the queue unattended, and a negative count makes no sense.
If the service overwrites its setting before checking the new count,
it loses the value it needs to keep working.

You can make the check part of the update itself. Write a function
that accepts positive counts and give it to Valex. Every time you
try to store a count, Valex calls your function first. If the function
returns an error, the previous count stays in place.

The program below simulates two updates in memory. It starts no workers
and needs no validator catalog, struct tags or HTTP form handling.

### Prerequisites

You'll need a plain-text editor, [Go 1.22 or newer](https://go.dev/doc/install)
and internet access to download the library. It helps to recognize a
Go function. The examples run locally on Windows, macOS
and Linux. You can start without a copy of the Valex repository.

#### Prepare a working folder

1. Create an empty folder called `valex-demo` in your file manager. For
   a cookbook example, choose a fresh folder for that example instead.
2. Open a terminal in the folder using the instructions for your system.

   - **Windows**. Open the folder in File Explorer. Click the address
     bar, type `powershell` and press Enter.
   - **macOS**. Press Command-Space, type `Terminal` and press Return.
     Type `cd` followed by a space. Drag the folder from Finder into
     Terminal and press Return.
   - **Linux**. Open the folder in your file manager. Right-click the
     background and choose **Open in Terminal**. If that option is
     missing, open Terminal, type `cd` and a space, drag in the folder
     and press Enter.

3. Run each line below in that terminal.

```sh
pwd
ls
go version
```

Check that `pwd` ends in your new folder's name and `ls` shows no
files. If you see an existing project, open the new folder again before
continuing. If `go` is missing or the version is older than `go1.22`,
[install Go](https://go.dev/doc/install), reopen the terminal in this
folder and repeat the checks.

#### Add Valex to your program

**Step 1.** Create a Go module to record the dependencies for your example.
Then add the published library.

```sh
go mod init example.com/valex-demo
go get github.com/tedla-brandsema/valex@v0.3.0
ls
```

**Step 2.** Check for `go.mod` and `go.sum`. If the download fails,
check your connection and repeat just the `go get` command.

Go also downloads Tagex because the root package includes optional
support for struct tags. You can leave it unused. The program below
doesn't import Tagex or register any rules.

If you came here from another guide, return to it now. Otherwise run the remaining commands from this folder.

## Programmatic validation

The function `positive` returns `nil` to accept a count or an error to
reject it. `valex.ValidatorFunc[int]` lets you use that function anywhere
Valex expects a rule for integers. Here, `valex.ValidatedValue[int]`
uses it to decide whether `Set` may replace the stored count.

### Run the example

**Step 1.** Right-click [main.go on GitHub](https://raw.githubusercontent.com/tedla-brandsema/valex/fd20f65b24dda8318eb92904a502d3724b5f843a/examples/programmatic/main.go)
and choose **Save Link As**, or copy the complete program below into
your editor. Save it as `main.go` beside `go.mod`.

<!-- valex:direct -->
```go
// Programmatic validates values in code with ValidatorFunc and ValidatedValue,
// without any struct tags.
package main

import (
	"errors"
	"fmt"

	"github.com/tedla-brandsema/valex"
)

func main() {
	// A validator from a plain function: a nil return means valid.
	positive := valex.ValidatorFunc[int](func(n int) error {
		if n <= 0 {
			return errors.New("must be positive")
		}
		return nil
	})

	// ValidatedValue only stores values that pass, leaving the previous value
	// in place on failure.
	v := valex.ValidatedValue[int]{Validator: positive}

	if err := v.Set(42); err != nil {
		fmt.Println("rejected 42:", err)
	} else {
		fmt.Println("stored:", v.Get())
	}

	if err := v.Set(-1); err != nil {
		fmt.Println("rejected -1:", err)
	}
	fmt.Println("still:", v.Get())
}
```
<!-- end -->

**Step 2.** In the folder containing `go.mod`, verify the filename and
run the program.

```sh
ls
go run main.go
```

If Go can't find the file, check `pwd` and `ls`. Move the file beside
`go.mod` if it landed in Downloads. Rename `main.go.txt` to `main.go`
if your editor added an extension.

You should see three lines.

<!-- valex:direct-output -->
```text
stored: 42
rejected -1: must be positive
still: 42
```
<!-- end -->

The first call to `Set` stores 42. The second returns the error from
`positive`. The last line is the important one. The program reads
the count back with `Get` after the failed update, and the setting
is still 42.

## Predict the result

Suppose the service needs at least two workers so one can keep processing
jobs while the other waits for a response. What should happen when an
operator requests just one?

1. In `main.go`, change `v.Set(-1)` to `v.Set(1)` and change the message
   `"rejected -1:"` to `"rejected 1:"`. Save and run `go run main.go`.
   The current rule accepts 1. The rejection line disappears and the
   last line reads `still: 1`.
2. Change `n <= 0` to `n < 2` and `"must be positive"` to
   `"need at least two workers"`. Save and run `go run main.go` again.

```text
stored: 42
rejected 1: need at least two workers
still: 42
```

You changed the policy in one place. Both updates now use it. If the
last line still shows 1, check the condition in `positive` and make
sure you saved the file before running it again.

When you're finished, you can remove the demo folder and its files.
Go keeps downloaded modules in its usual cache for reuse.

## Where to go next

The core API works for whole records too. [Protect a booking](cookbook.md#keep-the-last-valid-value)
with a rule that compares two fields. If you only need a check, call
[Validate](programmatic.md#validatorfunc) directly without storing a value.

### Tag-based validation

Curious about the optional features? [Compare two signup programs](validating-records.md).
One calls ready-made validators directly in Go. The other uses struct
tags to apply the same checks to fields.
