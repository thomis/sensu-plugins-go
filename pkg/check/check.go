package check

import (
	"fmt"
	"os"

	"github.com/spf13/pflag"
)

type CheckStruct struct {
	Name   string
	Option *pflag.FlagSet
	ExitFn func(int)
}

func New(name string) *CheckStruct {
	check := &CheckStruct{
		Name:   name,
		Option: pflag.NewFlagSet(name, 1),
		ExitFn: os.Exit}

	return check
}

func (c CheckStruct) Init() {
	c.Option.Parse(os.Args[1:])
}

// Env fills value from the environment when the option was not given on
// the command line: the first of the named variables that is set and not
// empty wins. Call it after Init. What is given on the command line always
// takes precedence, so a check that passes the option keeps working as
// before.
//
// This is how a check gets a password without it showing up in the process
// list, where the arguments of every command can be read by any user.
func (c CheckStruct) Env(option string, value *string, names ...string) {
	if c.Option.Changed(option) {
		return
	}
	for _, name := range names {
		if v := os.Getenv(name); v != "" {
			*value = v
			return
		}
	}
}

func (c CheckStruct) Ok(output string) {
	fmt.Println(c.Name, "OK:", output)
	c.ExitFn(0)
}

func (c CheckStruct) Warning(output string) {
	fmt.Println(c.Name, "WARNING:", output)
	c.ExitFn(1)
}

func (c CheckStruct) Critical(output string) {
	fmt.Println(c.Name, "CRITICAL:", output)
	c.ExitFn(2)
}

// Error reports that the check could not do its work: no connection, a
// timeout, an argument that makes no sense. That is critical (exit 2), not
// unknown: a service that refuses the connection is down, and a check that
// cannot run wants attention just as much.
func (c CheckStruct) Error(err error) {
	fmt.Println(c.Name, "ERROR:", err)
	c.ExitFn(2)
}
