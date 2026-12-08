package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var commandRunner = runIn

var weekdayNames = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

func todayName() string {
	return weekdayNames[time.Now().Weekday()]
}

func withBrief(args []string) []string {
	if hasArg(args, "--brief") {
		return args
	}
	return append(args, "--brief")
}

func printTrackList() {
	for _, t := range availableTracks {
		fmt.Printf("  %-10s%s\n", t.name, t.description)
	}
}

func printNeedsArg(opt string) {
	fmt.Fprintf(os.Stderr, "%s: option '%s' requires an argument\n", dailyProg, opt)
	fmt.Fprintln(os.Stderr, gnuTryHelp(dailyProg))
}

func printHelp() {
	fmt.Print(`Usage: go run . -- [OPTION]...

Run the daily DSA practice session from the repo root. With no options it
prints today's plan for the default track.

Long options may be abbreviated while unambiguous, and any option that takes
a value also accepts the --option=value form.

  -h, --help               display this help and exit
  -V, --version            display version information and exit
      --list-tracks        list the practice tracks and exit

  -t, --track=NAME         select the practice track (default: dsa)
                             dsa       today's reflex writing specialty
                             write     writing drills only
                             leetcode  daily 10-question practice set
      --drill[=KIND]       show a drill plan (KIND: reflex)
      --solution[=KIND]    show the matching solution file (KIND: reflex)
      --run[=KIND]         grade drill functions and log the result
                             (KIND: reflex or leetcode)
      --reset[=TOPIC]      restore today's (or TOPIC's) reflex drill to its blank template
      --catalog            list every drill in the active track

Writing track (dsa / write):
      --fn=A,B             blank just these functions (any drill file);
                           with --run, grade only these
      --hint=A,B           show a function's pattern and technique
      --recognize          name the pattern for 5 unlabeled problems
      --show               reveal the small-skill answers and warm-up pattern
      --problems           the curated primary problem per function
      --weak               the weakest functions in the drill log
      --missed=A,B         mark small skills you missed; they return as "redo"
      --got=A              mark a small skill recovered

LeetCode track (--track=leetcode):
      --run                fetch and show today's 10 problems
      --refresh            re-fetch from the LeetCode API and rewrite daily.json
      --answers            also show topic tags and reflex links (hidden by default)
      --catalog            list every weekday practice set

LeetCode review log (any track):
      --log=SLUG           record or review a solved problem: your pattern guess,
                           the signal, the one-line insight; schedules a re-solve
      --gaps               patterns in that log that no reflex drill covers yet

Deprecated (still accepted): --write, --leetcode as run-side selectors
(-w, -l) are superseded by --track.

Exit status: 0 success, 1 a drill failed, 2 a command-line usage error.
`)
}

func printUnknownTrack(track drillTrack) {
	fmt.Fprintf(os.Stderr, "unknown track %q\n", track)
	fmt.Fprint(os.Stderr, "Valid tracks: dsa, write, leetcode\n")
	fmt.Fprint(os.Stderr, "Try 'go run . -- --help' for more information.\n")
}

func printDrillArgError(track drillTrack, missing bool, unknown string) {
	if missing {
		fmt.Fprintln(os.Stderr, "option '--drill' requires an argument")
	} else {
		fmt.Fprintf(os.Stderr, "unknown drill kind %q\n", unknown)
	}
	fmt.Fprintf(os.Stderr, "Valid arguments: %s\n", formatDrillKinds(track))
	fmt.Fprintln(os.Stderr, "Try 'go run . -- --help' for more information.")
}

func printRunSideConflict() {
	fmt.Fprintln(os.Stderr, "cannot combine -w/--write and -l/--leetcode on the same --run")
	fmt.Fprintln(os.Stderr, "Try 'go run . -- --help' for more information.")
}

func printSolutionArgError(track drillTrack, missing bool, unknown string) {
	if missing {
		fmt.Fprintln(os.Stderr, "option '--solution' requires an argument")
	} else {
		fmt.Fprintf(os.Stderr, "unknown solution kind %q\n", unknown)
	}
	fmt.Fprintf(os.Stderr, "Valid arguments: %s\n", formatDrillKinds(track))
	fmt.Fprintln(os.Stderr, "Try 'go run . -- --help' for more information.")
}

func printUnifiedHeader(track drillTrack) {
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║              DAILY PRACTICE — UNIFIED                    ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()
	switch track {
	case trackDSA:
		fmt.Println("Track: DSA — reflex writing specialty")
	case trackWrite:
		fmt.Println("Track: DSA writing — today's reflex specialty")
	case trackLeetcode:
		fmt.Println("Track: LeetCode — 10 full problems matching today's reflex topic")
	}
	fmt.Println()
}

func runModule(root, module string, passArgs []string, run bool) int {
	if err := commandRunner(filepath.Join(root, "bin", module), passArgs...); err != nil && run {
		return 1
	}
	return 0
}

// catalogModule maps a track to the drill module that owns its --catalog listing.
func catalogModule(track drillTrack) string {
	switch track {
	case trackLeetcode:
		return "study_leetcode"
	default:
		return "study_play"
	}
}

func runUnified(root string, opts dailyOptions) int {
	if !isKnownTrack(opts.track) {
		printUnknownTrack(opts.track)
		return 1
	}

	// --catalog is a terminal listing: delegate straight to the active track's
	// module with no other args, skipping the daily header/footer scaffolding.
	if opts.catalog {
		return runModule(root, catalogModule(opts.track), []string{"--catalog"}, true)
	}

	// --reset rewrites today's drill file, so it skips the daily header and
	// goes straight to the writing module.
	if opts.reset {
		resetArgs := []string{"--reset"}
		if opts.resetTopic != "" {
			resetArgs = append(resetArgs, opts.resetTopic)
		}
		return runModule(root, "study_play", resetArgs, true)
	}

	// LeetCode cards live in study_leetcode whichever track is active.
	if hasArg(opts.passArgs, "--log") || hasArg(opts.passArgs, "--gaps") {
		return runModule(root, "study_leetcode", filterLeetcodePassArgs(opts.passArgs), true)
	}

	drillKind := opts.drillKind
	solutionKind := opts.solutionKind
	briefArgs := withBrief(opts.passArgs)

	switch opts.track {
	case trackDSA:
		if opts.run {
			if opts.runSide == "conflict" {
				printRunSideConflict()
				return 1
			}
			if opts.runSide == "leetcode" {
				if code := runLeetcode(root, opts.passArgs, true); code != 0 {
					return code
				}
				return 0
			}
			runArgs := opts.passArgs
			if code := runModule(root, "study_play", runArgs, true); code != 0 {
				return code
			}
			return 0
		}
		fmt.Printf("DAILY %s", todayName())
		if drillKind != "" {
			fmt.Printf(" | %s", drillKind)
		} else if solutionKind != "" {
			fmt.Printf(" | solution %s", solutionKind)
		}
		fmt.Println()
		if code := runModule(root, "study_play", briefArgs, false); code != 0 {
			return code
		}
		if drillKind == "" && solutionKind == "" && len(opts.passArgs) == 0 {
			fmt.Println("recognize: go run . -- --recognize")
			fmt.Println("drill:  go run . -- --drill reflex")
			fmt.Println("run:    go run . -- --run reflex")
			fmt.Println("        go run . -- --run leetcode")
			fmt.Println("        go run . -- --run -l")
		}
	case trackWrite:
		if code := runModule(root, "study_play", opts.passArgs, opts.run); code != 0 {
			return code
		}
	case trackLeetcode:
		if opts.run {
			if code := runLeetcode(root, opts.passArgs, true); code != 0 {
				return code
			}
			return 0
		}
		if code := runModule(root, "study_leetcode", withBrief(opts.passArgs), false); code != 0 {
			return code
		}
	}
	return 0
}

func runLeetcode(root string, passArgs []string, run bool) int {
	args := filterLeetcodePassArgs(passArgs)
	if run && !hasArg(args, "--run") {
		args = append(args, "--run")
	}
	return runModule(root, "study_leetcode", args, run)
}

func filterLeetcodePassArgs(passArgs []string) []string {
	out := make([]string, 0, len(passArgs))
	for i := 0; i < len(passArgs); i++ {
		a := passArgs[i]
		switch a {
		case "-r", "--read", "-w", "--write", "-l", "--leetcode":
			continue
		case "--run":
			out = append(out, a)
			if i+1 < len(passArgs) && isRunTarget(passArgs[i+1]) {
				i++
			}
		default:
			out = append(out, a)
		}
	}
	return out
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
