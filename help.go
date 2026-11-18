package ezarg

import (
	"fmt"
	"os"
	"text/tabwriter"
)

type ArgElement struct {
	Name        string
	Description string
	Acronym     string
	Arg         string
}

type HelpArg struct {
	ArgList []ArgElement
}

func NewHelpArg() *HelpArg {
	return &HelpArg{ArgList: []ArgElement{}}
}

func (h *HelpArg) addArgList(n string, a *argDef) {
	if h == nil {
		return
	}

	h.ArgList = append(h.ArgList, ArgElement{
		Name:        n,
		Description: a.help,
		Acronym:     a.short,
		Arg:         a.arg,
	})

}

func (h *HelpArg) PrintArgs() {
	if h == nil {
		return
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	for _, c := range h.ArgList {
		short := ""
		if c.Acronym != "" {
			short = c.Acronym + ","
		}

		// [추가] Name + Arg 조립: Arg가 있을 때만 공백과 함께 붙임
		name := c.Name
		if c.Arg != "" {
			name += " " + c.Arg
		}

		// [변경] "%s %s" → "%s" (조립된 name 한 셀로 출력)
		fmt.Fprintf(w, "  %s\t%s\t%s\n", short, name, c.Description)
	}
	w.Flush()
}
