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
