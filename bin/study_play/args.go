package main

import (
	"fmt"
	"os"
	"strings"
)

const playProg = "study_play"

// playLongOpts is every long option this drill CLI accepts. Anything else that
// starts with "--" is reported as an error instead of being silently ignored.
var playLongOpts = []string{
	"help", "version",
	"drill", "solution", "run",
	"show", "problems", "missed", "got",
	"catalog", "brief", "weak", "setup", "reset",
	"fn", "hint", "recognize",
	"write", // consumed by the root runner when picking a side
}

// playAliases rewrites retired spellings to the current option. None remain.
var playAliases = map[string][]string{}

func playSpec() gnuSpec {
	return gnuSpec{prog: playProg, canonical: playLongOpts, aliases: playAliases}
}

func isRunKind(s string) bool {
	return s == "reflex"
}

// topicFiles maps a topic word to the drill file it runs, so any day's
// drill can be graded: --run array, --run map, --run tree, --run graph.
var topicFiles = map[string]string{
	"array": "01_arrays_reflex", "arrays": "01_arrays_reflex",
	"hash": "02_hashing_reflex", "hashing": "02_hashing_reflex",
	"map": "02_hashing_reflex", "maps": "02_hashing_reflex",
	"pointers": "03_two_pointers_reflex", "two-pointers": "03_two_pointers_reflex",
	"window": "03_two_pointers_reflex",
	"binary": "04_binary_search_reflex", "binary-search": "04_binary_search_reflex",
	"search": "04_binary_search_reflex",
	"tree":   "05_trees_stacks_reflex", "trees": "05_trees_stacks_reflex",
	"stack": "05_trees_stacks_reflex", "stacks": "05_trees_stacks_reflex",
	"dp":    "06_dp_reflex",
	"graph": "07_graphs_reflex", "graphs": "07_graphs_reflex",
}

// topicDrill returns the drill a topic word names.
func topicDrill(s string) (drill, bool) {
	file, ok := topicFiles[strings.ToLower(s)]
	if !ok {
		return drill{}, false
	}
	for _, d := range drills {
		if d.file == file {
			return d, true
		}
	}
	return drill{}, false
}

func isDrillKind(s string) bool {
	return isRunKind(s)
}

func printHelp() {
	fmt.Print(`Usage: go run . -- [OPTION]...

Reflex writing drills: today's weekday specialty. With no option
it prints today's plan.

Long options may be abbreviated while unambiguous, and every value-taking
option also accepts the --option=value form.

  -h, --help            display this help and exit
  -V, --version         display version information and exit

      --drill=KIND      show a drill plan (KIND: reflex)
      --solution=KIND   show the solution file path (KIND: reflex)
      --run[=KIND]      grade drill functions and log the result
                          reflex  today's specialty tests (the default)
                          TOPIC   any day's drill: array, map, two-pointers,
                                  binary-search, tree, dp, graph
                        each function's test runs on its own, so a blank
                        stub shows as todo instead of failing the rest
      --fn=A,B          blank just these functions (any drill file);
                        with --run, grade only these
      --hint=A,B        show the pattern and technique for a function
      --catalog         list the weekday write drills
      --brief           one-line output for the unified daily runner

Session views (writing track):
      --problems        the curated primary problem per function
      --weak            the weakest functions in the drill log
      --recognize       name the pattern for 5 unlabeled problems (reads stdin)

Small skills (the SMALL SKILLS block of the daily plan):
      --show            reveal the answers (with the plan)
      --missed=A,B      mark skills you missed; they return as "redo" questions
      --got=A           mark a skill recovered (removes one miss)

Maintenance:
      --setup           scaffold every drill from the blank templates
      --reset[=TOPIC]   reset today's drill (or TOPIC's, e.g. tree) to its
                        blank template

Exit status: 0 success, 1 a drill failed, 2 a command-line usage error.
`)
}

func printDrillArgError(missing bool, unknown string) {
	printKindArgError("--drill", "drill kind", missing, unknown)
}

func printSolutionArgError(missing bool, unknown string) {
	printKindArgError("--solution", "solution kind", missing, unknown)
}

func printKindArgError(flag, label string, missing bool, unknown string) {
	if missing {
		fmt.Fprintf(os.Stderr, "%s: option '%s' requires an argument\n", playProg, flag)
	} else {
		fmt.Fprintf(os.Stderr, "%s: unknown %s %q\n", playProg, label, unknown)
	}
	fmt.Fprintln(os.Stderr, "valid arguments: reflex")
	fmt.Fprintln(os.Stderr, gnuTryHelp(playProg))
}

// playOpts is the fully parsed command line for the write-drill CLI.
type playOpts struct {
	brief        bool
	drillKind    string // "reflex" | ""
	solutionKind string // "reflex" | ""
	runMode      string // "reflex" | "all" | ""
	runTopic     string // topic word after --run, e.g. "array"
	show         bool
	problems     bool
	catalog      bool
	weak         bool
	missed       string
	got          string
	setup        bool
	reset        bool
	resetTopic   string // topic word after --reset, e.g. "tree"
	fns          string // --fn value, comma-separated
	hint         string // --hint value, comma-separated
	recognize    bool
}

// parsePlay applies the GNU front-end, then reads the normalised tokens. The
// returned gnuCtl tells main whether to print help/version or exit on a usage
// error; parseErr covers a bad KIND value caught here.
func parsePlay(args []string) (opts playOpts, ctl gnuCtl, parseErr bool) {
	norm, ctl := gnuPre(args, playSpec())
	if ctl != gnuOK {
		return opts, ctl, false
	}
	for i := 0; i < len(norm); i++ {
		switch norm[i] {
		case "--brief":
			opts.brief = true
		case "--write", "-w":
			// selected by the root runner; nothing to do here
		case "--show":
			opts.show = true
		case "--problems":
			opts.problems = true
		case "--catalog":
			opts.catalog = true
		case "--weak":
			opts.weak = true
		case "--recognize":
			opts.recognize = true
		case "--fn", "--hint":
			if i+1 >= len(norm) {
				fmt.Fprintf(os.Stderr, "%s: option '%s' requires an argument\n", playProg, norm[i])
				fmt.Fprintln(os.Stderr, gnuTryHelp(playProg))
				return opts, gnuOK, true
			}
			i++
			if norm[i-1] == "--fn" {
				opts.fns = norm[i]
			} else {
				opts.hint = norm[i]
			}
		case "--missed", "--got":
			if i+1 >= len(norm) {
				fmt.Fprintf(os.Stderr, "%s: option '%s' requires an argument\n", playProg, norm[i])
				fmt.Fprintln(os.Stderr, gnuTryHelp(playProg))
				return opts, gnuOK, true
			}
			i++
			if norm[i-1] == "--missed" {
				opts.missed = norm[i]
			} else {
				opts.got = norm[i]
			}
		case "--setup":
			opts.setup = true
		case "--reset":
			opts.reset = true
			if i+1 < len(norm) {
				if _, ok := topicDrill(norm[i+1]); ok {
					i++
					opts.resetTopic = norm[i]
				}
			}
		case "--drill":
			kind, ok := takeKind(norm, &i)
			if !ok {
				printDrillArgError(true, "")
				return opts, gnuOK, true
			}
			if !isDrillKind(kind) {
				printDrillArgError(false, kind)
				return opts, gnuOK, true
			}
			opts.drillKind = kind
		case "--solution":
			kind, ok := takeKind(norm, &i)
			if !ok {
				printSolutionArgError(true, "")
				return opts, gnuOK, true
			}
			if !isDrillKind(kind) {
				printSolutionArgError(false, kind)
				return opts, gnuOK, true
			}
			opts.solutionKind = kind
		case "--run":
			if i+1 < len(norm) && isRunKind(norm[i+1]) {
				i++
				opts.runMode = norm[i]
			} else if i+1 < len(norm) {
				if _, ok := topicDrill(norm[i+1]); ok {
					i++
					opts.runMode = "topic"
					opts.runTopic = norm[i]
				} else {
					opts.runMode = "all"
				}
			} else {
				opts.runMode = "all"
			}
		}
	}
	return opts, gnuOK, false
}

// takeKind consumes the token after a value-taking option, if present.
func takeKind(args []string, i *int) (string, bool) {
	if *i+1 >= len(args) {
		return "", false
	}
	*i++
	return args[*i], true
}
