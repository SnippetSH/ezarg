package argparse

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

var ErrNotSet = errors.New("option not set")

type Args struct {
	vals    map[string]string
	defined map[string]bool
}

func (a *Args) lookup(name string) (string, error) {
	if a.vals == nil || a.defined == nil {
		return "", errors.New("there is no arguments")
	}
	if !a.defined[name] {
		return "", fmt.Errorf("undefined option: %s", name)
	}
	v, ok := a.vals[name]
	if !ok {
		return "", fmt.Errorf("%s: %w", name, ErrNotSet)
	}
	return v, nil
}

func (a *Args) String(name string) (string, error) { return a.lookup(name) }

func (a *Args) Int(name string) (int, error) {
	v, err := a.lookup(name)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("--%s: expected int, got %q", name, v) // include option name
	}
	return n, nil
}

func (a *Args) Bool(name string) (bool, error) {
	v, err := a.lookup(name)
	if err != nil {
		return false, err
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("--%s: expected bool, got %q", name, v)
	}
	return b, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(2)
}
