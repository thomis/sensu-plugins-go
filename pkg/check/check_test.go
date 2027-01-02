package check

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInit(t *testing.T) {
	check := New("something")
	check.Init()

	assert.NotNil(t, check.Option)
}

func TestOk(t *testing.T) {
	var value int
	fakeExit := func(code int) {
		value = code
	}

	check := New("something")
	check.ExitFn = fakeExit

	check.Ok("whatever")
	assert.Equal(t, 0, value)
}

func TestWarning(t *testing.T) {
	var value int
	fakeExit := func(code int) {
		value = code
	}

	check := New("something")
	check.ExitFn = fakeExit

	check.Warning("whatever")
	assert.Equal(t, 1, value)
}

func TestCritical(t *testing.T) {
	var value int
	fakeExit := func(code int) {
		value = code
	}

	check := New("something")
	check.ExitFn = fakeExit

	check.Critical("whatever")
	assert.Equal(t, 2, value)
}

func TestEror(t *testing.T) {
	var value int
	fakeExit := func(code int) {
		value = code
	}

	check := New("something")
	check.ExitFn = fakeExit

	check.Error(fmt.Errorf("whatever"))
	assert.Equal(t, 2, value)
}

func TestEnv(t *testing.T) {
	t.Setenv("CHECK_TEST_A", "")
	t.Setenv("CHECK_TEST_B", "from b")
	t.Setenv("CHECK_TEST_C", "from c")

	var password string
	check := New("something")
	check.Option.StringVarP(&password, "password", "p", "the default", "")

	// not on the command line: the first variable that is set and not empty
	assert.NoError(t, check.Option.Parse([]string{}))
	check.Env("password", &password, "CHECK_TEST_A", "CHECK_TEST_B", "CHECK_TEST_C")
	assert.Equal(t, "from b", password)

	// nothing set: the default stays
	password = "the default"
	check.Env("password", &password, "CHECK_TEST_A", "CHECK_TEST_UNSET")
	assert.Equal(t, "the default", password)

	// on the command line: that wins, even when it is empty
	for _, args := range [][]string{{"--password", "given"}, {"-p", "given"}} {
		check = New("something")
		check.Option.StringVarP(&password, "password", "p", "the default", "")
		assert.NoError(t, check.Option.Parse(args))
		check.Env("password", &password, "CHECK_TEST_B")
		assert.Equal(t, "given", password)
	}
	check = New("something")
	check.Option.StringVarP(&password, "password", "p", "the default", "")
	assert.NoError(t, check.Option.Parse([]string{"--password", ""}))
	check.Env("password", &password, "CHECK_TEST_B")
	assert.Equal(t, "", password)
}
