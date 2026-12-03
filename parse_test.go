package ezarg_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/SnippetSH/ezarg"
)

func basicTest() *ezarg.Parser {
	return ezarg.New()
}

func TestParseList(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		want []string
	}{
		{"split tokens", []string{"--tags", "a,", "b,", "c"}, []string{"a", "b", "c"}},
		{"single token", []string{"--tags", "a, b,c"}, []string{"a", "b", "c"}},
		{"short + repeated", []string{"-t", "a", "--tags", "b,c"}, []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := basicTest()
			p.Add("--tags", ezarg.Short("-t"), ezarg.List())

			args, err := p.Parse(tt.argv)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.argv, err)
			}

			got, err := args.Strings("tags")
			if err != nil {
				t.Fatalf("Strings error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseListNeedsValue(t *testing.T) {
	p := basic()
	p.Add("--tags", ezarg.List())
	p.Add("--verbose", ezarg.Flag())

	if _, err := p.Parse([]string{"--tags", "--verbose"}); err == nil {
		t.Fatal("expected error for --tags without value, got nil")
	}
}

// Without AllowPositional, behavior must stay exactly as before.
func TestParsePositionalOff(t *testing.T) {
	newParser := func() *ezarg.Parser {
		p := basicTest()
		p.Add("--tags", ezarg.Short("-t"), ezarg.List())
		p.Add("--verbose", ezarg.Short("-v"), ezarg.Flag())
		return p
	}

	for _, argv := range [][]string{
		{"foo"},
		{"-v", "foo"},
		{"--", "foo"},
	} {
		if _, err := newParser().Parse(argv); err == nil {
			t.Errorf("Parse(%q): expected error, got nil", argv)
		}
	}

	// list still takes every following non-option token
	args, err := newParser().Parse([]string{"--tags", "a", "b", "c"})
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	got, _ := args.Strings("tags")
	if want := []string{"a", "b", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tags = %q, want %q", got, want)
	}
	if pos := args.Positional(); len(pos) != 0 {
		t.Errorf("positional = %q, want none", pos)
	}
}

func TestParsePositionalOn(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		tags    []string // nil: --tags not set
		dir     string
		verbose bool
		pos     []string
	}{
		{"only positional", []string{"model", "opus"}, nil, ".", false, []string{"model", "opus"}},
		{"option after positional", []string{"model", "opus", "-v"}, nil, ".", true, []string{"model", "opus"}},
		{"option before positional", []string{"-v", "model"}, nil, ".", true, []string{"model"}},
		{"value option takes one token", []string{"--dir", "out", "build"}, nil, "out", false, []string{"build"}},
		{"list stops without trailing comma", []string{"-t", "go", "version"}, []string{"go"}, ".", false, []string{"version"}},
		{"list continues on trailing comma", []string{"--tags", "a,", "b,", "c", "x"}, []string{"a", "b", "c"}, ".", false, []string{"x"}},
		{"list single token", []string{"--tags", "a, b,c", "x"}, []string{"a", "b", "c"}, ".", false, []string{"x"}},
		{"list repeated", []string{"-t", "a", "x", "--tags", "b,c"}, []string{"a", "b", "c"}, ".", false, []string{"x"}},
		{"double dash", []string{"-v", "--", "-x", "y"}, nil, ".", true, []string{"-x", "y"}},
		{"double dash at end", []string{"a", "--"}, nil, ".", false, []string{"a"}},
		{"no args", []string{}, nil, ".", false, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := basicTest()
			p.AllowPositional()
			p.Add("--tags", ezarg.Short("-t"), ezarg.List())
			p.Add("--dir", ezarg.Short("-d"), ezarg.Default("."))
			p.Add("--verbose", ezarg.Short("-v"), ezarg.Flag())

			args, err := p.Parse(tt.argv)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.argv, err)
			}

			tags, err := args.Strings("tags")
			if tt.tags == nil {
				if !errors.Is(err, ezarg.ErrNotSet) {
					t.Errorf("tags = %q (err %v), want not set", tags, err)
				}
			} else if !reflect.DeepEqual(tags, tt.tags) {
				t.Errorf("tags = %q, want %q", tags, tt.tags)
			}
			if dir, _ := args.String("dir"); dir != tt.dir {
				t.Errorf("dir = %q, want %q", dir, tt.dir)
			}
			if v, _ := args.Bool("verbose"); v != tt.verbose {
				t.Errorf("verbose = %v, want %v", v, tt.verbose)
			}
			if pos := args.Positional(); len(pos) != len(tt.pos) || (len(pos) > 0 && !reflect.DeepEqual(pos, tt.pos)) {
				t.Errorf("positional = %q, want %q", pos, tt.pos)
			}
		})
	}
}

// A list option whose tokens are all empty must not fall through and
// swallow the next token as a plain value.
func TestParseListEmptyValue(t *testing.T) {
	for _, argv := range [][]string{
		{"--tags", "", "x"},
		{"--tags", " ", "x"},
		{"--tags", ","},
	} {
		p := basicTest()
		p.AllowPositional()
		p.Add("--tags", ezarg.List())

		if args, err := p.Parse(argv); err == nil {
			tags, _ := args.Strings("tags")
			t.Errorf("Parse(%q): expected error, got tags=%q positional=%q", argv, tags, args.Positional())
		}
	}
}

func TestParseValueStartingWithDash(t *testing.T) {
	newParser := func() *ezarg.Parser {
		p := basicTest()
		p.AllowPositional()
		p.Add("--context", ezarg.Short("-c"))
		p.Add("--tags", ezarg.Short("-t"), ezarg.List())
		p.Add("--verbose", ezarg.Short("-v"), ezarg.Flag())
		return p
	}

	ok := []struct {
		name string
		argv []string
		want string
	}{
		{"dash value", []string{"-c", "-fix the bug"}, "-fix the bug"},
		{"negative number", []string{"--context", "-5"}, "-5"},
		{"inline long", []string{"--context=-v is not a flag here"}, "-v is not a flag here"},
		{"inline short", []string{"-c=a=b"}, "a=b"},
	}
	for _, tt := range ok {
		t.Run(tt.name, func(t *testing.T) {
			args, err := newParser().Parse(tt.argv)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.argv, err)
			}
			if got, _ := args.String("context"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}

	args, err := newParser().Parse([]string{"--tags=a,b", "-t", "c"})
	if err != nil {
		t.Fatalf("inline list: %v", err)
	}
	if got, _ := args.Strings("tags"); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("inline list: got %q", got)
	}

	for _, argv := range [][]string{
		{"-c", "-v"}, // a known option is not taken as a value
		{"-c", "--"}, // nor is the terminator
		{"-c", "--context=x"},
		{"--context="},     // empty inline value
		{"--verbose=true"}, // flags take no value
		{"--tags="},
		{"--nope=1"}, // unknown option
	} {
		if _, err := newParser().Parse(argv); err == nil {
			t.Errorf("Parse(%q): expected error", argv)
		}
	}
}
