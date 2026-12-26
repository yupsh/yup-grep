// Command yup-grep selects the lines that match a pattern.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-grep"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `grep [OPTION]... PATTERN [FILE]...

Search for PATTERN in the FILEs, and write the matching lines.
PATTERN is a fixed string by default. The FILEs are one input.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "grep",
		Summary:  "print lines that match patterns",
		Synopsis: synopsis,
		Build:    build,
		Outcome:  cli.OutcomeLines,
		Least:    1,
		Flags: []cli.Flag[command.Settings]{
			cli.Bool("ignore-case", "i", "ignore case distinctions", command.GrepIgnoreCase),
			cli.Bool("invert-match", "v", "select non-matching lines", command.GrepInvert),
			cli.Bool("line-number", "n", "prefix each line with its line number", command.GrepLineNumbers),
			cli.Bool("count", "c", "print only a count of matching lines", command.GrepCount),
			cli.Bool("word-regexp", "w", "match only whole words", command.GrepWord),
			cli.Bool("line-regexp", "x", "match only whole lines", command.GrepWholeLine),
			cli.Bool("extended-regexp", "E", "PATTERN is an extended regular expression", command.GrepExtended),
		},
	}
}

// build searches the files after the pattern.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	pattern := command.GrepPattern(inv.Operands[0])
	inv.Operands = inv.Operands[1:]
	return inv.Input(), command.Grep(pattern, inv.Options...), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
