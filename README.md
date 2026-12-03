# ezarg

English | [한국어](README.ko.md)

A lightweight command-line argument parser for Go. Declare options, parse, and read values back with typed getters.

## Installation

```sh
go get github.com/SnippetSH/ezarg
```

## Quick start

```go
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/SnippetSH/ezarg"
)

func main() {
	p := ezarg.New(ezarg.NewHelpArg())

	p.Add("--dir", ezarg.Short("-d"), ezarg.Arg("<path>"), ezarg.Default("./"), ezarg.Help("working directory"))
	p.Add("--count", ezarg.Short("-n"), ezarg.Arg("<n>"), ezarg.Required(), ezarg.Help("repeat count"))
	p.Add("--tags", ezarg.Short("-t"), ezarg.Arg("<a,b,...>"), ezarg.List(), ezarg.Help("tag list"))
	p.Add("--verbose", ezarg.Short("-v"), ezarg.Flag(), ezarg.Help("verbose output"))

	args, err := p.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		p.Helper.PrintArgs()
		os.Exit(2)
	}

	dir, _ := args.String("dir")
	count, err := args.Int("count")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	verbose, _ := args.Bool("verbose")

	tags, err := args.Strings("tags")
	if errors.Is(err, ezarg.ErrNotSet) {
		tags = nil // --tags was not given
	}

	fmt.Printf("dir=%s count=%d verbose=%v tags=%q\n", dir, count, verbose, tags)
}
```

```console
$ app -n 3 --tags a, b, c -v
dir=./ count=3 verbose=true tags=["a" "b" "c"]

$ app --dir x
error: missing required option: --count
  -d,  --dir <path>      working directory
  -n,  --count <n>       repeat count
  -t,  --tags <a,b,...>  tag list
  -v,  --verbose         verbose output
```

## Declaring options

Register options with `p.Add(name, opts...)`. `name` must start with `-` (e.g. `--dir`). Registering the same name twice panics.

| Option | Description |
| --- | --- |
| `Short("-d")` | Short name, including the `-`. |
| `Help("...")` | Description shown in the help output. |
| `Arg("<path>")` | Value placeholder shown after the option name in the help output. |
| `Default(v)` | Default value. Any type is accepted and stored as a string via `fmt.Sprint`. |
| `Required()` | Required option. `Parse` returns an error if it is missing. |
| `Flag()` | Boolean switch that takes no value. `true` when given, `false` by default. |
| `List()` | Accepts multiple comma-separated values. See below. |

### List options

An option declared with `List()` collects every token up to the next option and splits them on commas. Whitespace and empty items are dropped. (The rules change when `AllowPositional()` is enabled; see [Positional arguments](#positional-arguments).)

```sh
app --tags a, b, c        # ["a" "b" "c"]
app --tags "a, b,c"       # ["a" "b" "c"]
app -t a --tags b,c       # ["a" "b" "c"]  (repeating appends)
```

For a default value, pass a comma-joined string, not a slice. `Default([]string{"a","b"})` is stored as `"[a b]"`.

```go
p.Add("--tags", ezarg.List(), ezarg.Default("a,b"))
```

## Positional arguments

By default, a token that is not an option is an `unexpected argument` error. If you need positional arguments (for subcommands like `app model opus`), call `AllowPositional()` before parsing. Non-option tokens are collected in order and returned by `args.Positional()`.

```go
p := ezarg.New()
p.AllowPositional()
p.Add("--verbose", ezarg.Short("-v"), ezarg.Flag())
p.Add("--ext", ezarg.Short("-e"), ezarg.List())

args, err := p.Parse(os.Args[1:])
// ...
cmd := args.Positional() // []string, length 0 if none
```

```sh
app model opus -v        # positional=["model" "opus"]  verbose=true (options can appear anywhere)
app -e go version        # ext=["go"]  positional=["version"]
app -e a, b, c x         # ext=["a" "b" "c"]  positional=["x"]
app -v -- -x y           # verbose=true  positional=["-x" "y"]
```

What changes when it is enabled:

- **List options:** the first token is always taken, and the next token is taken only if the current one ends with a comma. So in `-e go version`, `version` is not part of the list. A space-separated `--tags a b c` gives `tags=["a"]`, `positional=["b" "c"]`, so write `a,b,c` or `a, b, c`.
- **`--`:** every token after it is treated as positional, even if it starts with `-`. When disabled, `--` is an `unknown option` error.
- **Typos:** a mistyped word becomes a positional argument instead of an error. If you don't expect positional arguments, check `len(args.Positional()) > 0` yourself.

## Passing values

Pass a value as the next token (`--dir x`) or attach it with `=` (`--dir=x`). Short names work the same way (`-d=x`).

```sh
app --dir=./out -n=3
app --tags=a,b,c          # ["a" "b" "c"]
app --tags=a --tags b     # ["a" "b"]  (lists append even when forms are mixed)
app --dir=                # error: empty value
app --verbose=true        # error: Flag() takes no value
```

Only the first `=` splits, so the value of `--opt=a=b` is `a=b`.

### Values starting with `-`

A regular option (neither Flag nor List) accepts the next token as its value even if it starts with `-`, **as long as it is not a registered option**. This lets you pass negative numbers or `-` (the stdin convention) as-is.

```sh
app -n -1                 # count=-1
app --dir -               # dir="-"
app --dir -v              # error if -v is registered: option --dir needs a value
app --dir=-v              # with =, even a registered option name is taken as the value
```

List options stop at a token starting with `-`. If you need items starting with `-`, use `=`, as in `--tags=-a,-b`.

## Parsing

- `p.Parse(argv []string) (*ezarg.Args, error)`: usually pass `os.Args[1:]`.
- `p.MustParse() *ezarg.Args`: parses `os.Args`; on error, prints the message to stderr and exits with code 2.

`Parse` returns an error when:

- An option is not registered: `unknown option: --foo`
- A non-option argument is given: `unexpected argument: foo` (when `AllowPositional()` is not enabled)
- An option that needs a value has none: `option --dir needs a value ...` (including an empty value like `--dir=`)
- A `Flag()` option is given a value with `=`: `option --verbose does not take a value`
- A required option is missing: `missing required option: --count`

## Reading values

Pass the long name without the leading `-` to the getters (`"dir"`, `"tags"`).

| Method | Return type |
| --- | --- |
| `String(name)` | `string` |
| `Int(name)` | `int` |
| `Bool(name)` | `bool` |
| `Strings(name)` | `[]string` (for `List()` options) |
| `Ints(name)` | `[]int` (for `List()` options) |

- An option with neither a value nor a default returns an error wrapping `ezarg.ErrNotSet`. Check it with `errors.Is(err, ezarg.ErrNotSet)`.
- An unregistered name returns an `undefined option` error.
- A failed type conversion returns an error that includes the option name, such as `--count: expected int, got "abc"`.

## Help

Passing `NewHelpArg()` to `New` records the registered options, and `p.Helper.PrintArgs()` prints them to stdout. `-h`/`--help` is not handled automatically; register it yourself with `Flag()` if you need it.

```go
p.Add("--help", ezarg.Short("-h"), ezarg.Flag(), ezarg.Help("show help"))
// ...
if h, _ := args.Bool("help"); h {
	p.Helper.PrintArgs()
	os.Exit(0)
}
```

You can call `New()` with no arguments, but then `p.Helper` is `nil` and `PrintArgs()` prints nothing.

## Limitations

- Positional arguments are not accepted by default. Enable them with `AllowPositional()`.
- A value equal to a registered option name (e.g. `--dir -v`) is parsed as that option. Write `--dir=-v` instead.
- List options do not accept space-separated items starting with `-`. Write `--tags=-a,-b` instead.
- Combined short options (`-abc`) and attached values (`-n3`) are not supported.
- List items cannot contain commas.

## License

See [LICENSE](LICENSE).
