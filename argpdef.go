package ezarg

import (
	"fmt"
)

type argDef struct {
	name     string
	short    string
	help     string
	def      string
	arg      string
	optional bool
	hasShort bool
	hasDef   bool
	required bool
	isFlag   bool
	isList   bool
}

type Option func(*argDef)

func Help(s string) Option  { return func(a *argDef) { a.help = s } }
func Required() Option      { return func(a *argDef) { a.required = true } }
func Short(s string) Option { return func(a *argDef) { a.short, a.hasShort = s, true } }
func Arg(s string) Option   { return func(a *argDef) { a.arg = s } }
func List() Option          { return func(a *argDef) { a.isList = true } }
func Optional() Option      { return func(a *argDef) { a.optional = true } }

// store any values as a string; conversion happens in getters.
func Default(v any) Option {
	return func(a *argDef) {
		a.def, a.hasDef = fmt.Sprint(v), true
	}
}

// flags marks boolean switch that defaults to false.
func Flag() Option {
	return func(a *argDef) {
		a.isFlag = true
		a.def, a.hasDef = "false", true
	}
}
