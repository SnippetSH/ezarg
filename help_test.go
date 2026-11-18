package ezarg_test

import (
	"github.com/SnippetSH/ezarg"
)

func basic() *ezarg.Parser {
	return ezarg.New(ezarg.NewHelpArg())
}

func ExampleHelpArg_PrintArgs() {
	p := basic()

	p.Add("--dir",
		ezarg.Help("Specify the path"),
		ezarg.Default("./"),
		ezarg.Short("-d"),
		ezarg.Arg("<dir_path>"),
	)

	p.Helper.PrintArgs()

	// Output: -d,  --dir <dir_path>  Specify the path
}
