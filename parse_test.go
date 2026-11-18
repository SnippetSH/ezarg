package ezarg_test

import (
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
