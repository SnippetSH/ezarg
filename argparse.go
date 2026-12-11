package ezarg

import (
	"fmt"
	"os"
	"strings"
)

type Parser struct {
	byName          map[string]*argDef
	byShort         map[string]*argDef
	reqVec          []*argDef
	allowPositional bool

	Helper *HelpArg
}

func New(helps ...*HelpArg) *Parser {
	p := &Parser{byName: map[string]*argDef{}, byShort: map[string]*argDef{}}
	if len(helps) == 1 {
		p.Helper = helps[0]
	}
	return p
}

func (p *Parser) AllowPositional() { p.allowPositional = true }

func isOption(tok string) bool {
	return strings.HasPrefix(tok, "-") && len(tok) > 1
}

func splitInline(tok string) (name, val string, ok bool) {
	if i := strings.IndexByte(tok, '='); i > 0 {
		return tok[:i], tok[i+1:], true
	}
	return tok, "", false
}

func (p *Parser) isKnownOption(tok string) bool {
	if tok == "--" {
		return true
	}
	if !isOption(tok) {
		return false
	}

	name, _, _ := splitInline(tok)
	_, err := p.getArgDef(name)
	return err == nil
}

func splitItems(s string) []string {
	var items []string
	for _, it := range strings.Split(s, ",") {
		if it = strings.TrimSpace(it); it != "" {
			items = append(items, it)
		}
	}

	return items
}

func (p *Parser) getArgDef(s string) (*argDef, error) {
	a, o := p.byName[s]
	if o {
		return a, nil
	}

	b, o := p.byShort[s]
	if o {
		return b, nil
	}

	return nil, fmt.Errorf("unknown option: %s", s)
}

func usageLine(v *argDef) string {
	short := ""
	if v.short != "" {
		short = v.short + ","
	}
	arg := v.arg
	if arg == "" {
		arg = "<value>"
	}
	return fmt.Sprintf("  %-4s --%s %s  %s", short, v.name, arg, v.help)
}

func (p *Parser) Parse(argv []string) (*Args, error) {
	vals := map[string]string{}
	defined := make(map[string]bool, len(p.byName))
	var positional []string

	for i := 0; i < len(argv); i++ {
		tok := argv[i]

		if p.allowPositional && tok == "--" {
			positional = append(positional, argv[i+1:]...)
			break
		}

		if !isOption(tok) {
			if p.allowPositional {
				positional = append(positional, tok)
				continue
			}
			return nil, fmt.Errorf("unexpected argument: %s", tok)
		}

		name, inline, hasInline := splitInline(tok)
		v, err := p.getArgDef(name)

		if err != nil {
			return nil, err
		}

		if hasInline {
			switch {
			case v.isFlag:
				return nil, fmt.Errorf("option %s does not take a value", name)
			case v.isList:
				items := splitItems(inline)
				if len(items) == 0 {
					return nil, fmt.Errorf("option %s needs a value (usage: %s)", name, usageLine(v))
				}
				if prev := vals[v.name]; prev != "" {
					items = append([]string{prev}, items...)
				}
				vals[v.name] = strings.Join(items, ",")
			default:
				if inline == "" {
					return nil, fmt.Errorf("option %s needs a value (usage: %s)", name, usageLine(v))
				}
				vals[v.name] = inline
			}
			continue
		}

		if v.isFlag {
			vals[v.name] = "true"
			continue
		}

		if v.isList {
			var items []string
			more := true
			for more && i+1 < len(argv) && !isOption(argv[i+1]) {
				i++
				items = append(items, splitItems(argv[i])...)
				if p.allowPositional {
					more = strings.HasSuffix(strings.TrimSpace(argv[i]), ",")
				}
			}

			if len(items) == 0 && !v.optional {
				return nil, fmt.Errorf("option %s needs a value (usage: %s)", tok, usageLine(v))
			}
			if prev := vals[v.name]; prev != "" {
				items = append([]string{prev}, items...)
			}
			vals[v.name] = strings.Join(items, ",")
			continue
		}

		if v.optional && (i+1 >= len(argv) || isOption(argv[i+1])) {
			vals[v.name] = ""
			continue
		}
		if i+1 < len(argv) && !p.isKnownOption(argv[i+1]) {
			i++
			vals[v.name] = argv[i]
			continue
		}

		return nil, fmt.Errorf("option %s needs a value (usage: %s)", tok, usageLine(v))
	}

	for _, a := range p.byName {
		defined[a.name] = true
		if _, ok := vals[a.name]; !ok && a.hasDef {
			vals[a.name] = a.def
		}
	}

	for _, req := range p.reqVec {
		if _, ok := vals[req.name]; !ok {
			return nil, fmt.Errorf("missing required option: --%s", req.name)
		}
	}

	return &Args{vals: vals, defined: defined, positional: positional}, nil
}

func (p *Parser) Add(name string, opts ...Option) {
	if !strings.HasPrefix(name, "-") {
		panic("argparse: option name must start with '-': " + name) // programmer error
	}
	if _, dup := p.byName[name]; dup {
		panic("argparse: duplicate option: " + name)
	}

	a := &argDef{}
	for _, o := range opts {
		o(a)
	}
	a.name = strings.TrimLeft(name, "-")
	if a.required {
		p.reqVec = append(p.reqVec, a)
	}

	if a.hasShort {
		p.byShort[a.short] = a
	}

	p.byName[name] = a
	p.Helper.addArgList(name, a)
}

func (p *Parser) MustParse() *Args {
	args, err := p.Parse(os.Args[1:])
	if err != nil {
		fail(err)
	}
	return args
}
