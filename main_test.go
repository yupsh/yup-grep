package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"two": "x y\n",
	}, []clitest.Case{
		{Args: []string{"-i", "c", "one"}, Stdin: stdin, Stdout: "C 1\n"},
		{Args: []string{"-v", "a", "one"}, Stdin: stdin, Stdout: "b 2\nC 1\n"},
		{Args: []string{"-n", "a", "one"}, Stdin: stdin, Stdout: "2:a 10\n3:a 10\n"},
		{Args: []string{"-c", "a", "one", "two"}, Stdin: stdin, Stdout: "2\n"},
		{Args: []string{"-w", "1", "one"}, Stdin: stdin, Stdout: "C 1\n"},
		{Args: []string{"-x", "x y", "two", "one"}, Stdin: stdin, Stdout: "x y\n"},
		{Args: []string{"-E", "^(a|C)", "one"}, Stdin: stdin, Stdout: "a 10\na 10\nC 1\n"},
		{Args: []string{"a"}, Stdin: stdin, Stdout: "a\n"},
		{Args: []string{"zz", "one"}, Stdin: stdin, Status: 1},
		{Stdin: stdin, Stderr: "missing operand", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
