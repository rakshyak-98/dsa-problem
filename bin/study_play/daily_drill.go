// Daily reflex practice helper — weekday specialty drill
//
// RUN:              go run .
// Reveal answers:   go run . -- --show
// Problem set:      go run . -- --problems
// RUN with tests:   go run . -- --run
// Full catalog:     go run . -- --catalog
// Reset today:      go run . -- --reset
// One function:     go run . -- --fn=NAME   (then --run --fn=NAME)
// Recognition:      go run . -- --recognize
// First-time setup: go run . -- --setup
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type drill struct {
	day              string
	file             string
	patterns         string
	functions        []string
	understandWarmup string
}

var drills = []drill{
	{
		day: "Monday", file: "01_arrays_reflex",
		patterns:         "reverse, rotate, prefix, prefix+map, Kadane, merge/quick sort, sieve",
		functions:        []string{"reverseInPlace", "rotateRight", "runningSum", "subarraySumK", "productExceptSelf", "maxSubarraySum", "mergeSort", "quickSort", "sieve"},
		understandWarmup: "Subarray sum equals k: count contiguous runs, not pairs — a prefix seen before means the gap between them sums to k.",
	},
	{
		day: "Tuesday", file: "02_hashing_reflex",
		patterns:         "two-sum, dup, freq map, unique char, anagrams, XOR single",
		functions:        []string{"twoSum", "containsDuplicate", "frequencyMap", "firstUniqueChar", "groupAnagrams", "singleNumber"},
		understandWarmup: "Two-sum: return indices of two numbers that add to target (usually one valid pair).",
	},
	{
		day: "Wednesday", file: "03_two_pointers_reflex",
		patterns:         "dedupe, zeroes, container, palindrome, fixed + variable window, Dutch flag",
		functions:        []string{"removeDuplicates", "moveZeroes", "maxArea", "isPalindrome", "maxSumSubarrayK", "longestUniqueSubstring", "dutchFlag"},
		understandWarmup: "Fixed vs variable window: k given in the problem means fixed; \"longest such that…\" means the left edge moves on its own.",
	},
	{
		day: "Thursday", file: "04_binary_search_reflex",
		patterns:         "exact BS, lower bound, rotated min, search the answer, quickselect, fast power, gcd",
		functions:        []string{"binarySearch", "searchInsert", "findMinRotated", "minEatingSpeed", "quickSelect", "fastPow", "gcd"},
		understandWarmup: "Searching the answer: when the input is not sorted but \"does speed s work?\" is monotonic, binary search over s.",
	},
	{
		day: "Friday", file: "05_trees_stacks_reflex",
		patterns:         "inorder, preorder, postorder, level-order, depth, BST bounds, parens, mono stack",
		functions:        []string{"inorderTraversal", "preorderTraversal", "postorderTraversal", "levelOrderTraversal", "maxDepth", "isValidBST", "isValidParentheses", "dailyTemperatures"},
		understandWarmup: "Valid parentheses: every closer must match the latest unmatched opener.",
	},
	{
		day: "Saturday", file: "06_dp_reflex",
		patterns:         "climb stairs, min cost, rob, coin change",
		functions:        []string{"climbStairs", "minCostClimbingStairs", "rob", "coinChange"},
		understandWarmup: "Coin change: dp[a] is the fewest coins making exactly a; greedy fails, so try every coin at every amount.",
	},
	{
		day: "Sunday", file: "07_graphs_reflex",
		patterns:         "islands, flood fill, BFS path, topological order, DFS/BFS, Dijkstra",
		functions:        []string{"numIslands", "floodFill", "shortestPathGrid", "canFinish", "dfs", "bfs", "bfsShortestPath", "topoSort", "dijkstra"},
		understandWarmup: "Topological sort: repeatedly take a node whose prerequisites are all met; anything left over sits on a cycle.",
	},
}

var essentialCatalog = []struct {
	group string
	fns   []string
}{
	{"Arrays & prefix", []string{"reverseInPlace", "rotateRight", "runningSum", "subarraySumK", "productExceptSelf", "maxSubarraySum", "mergeSort", "quickSort", "sieve"}},
	{"Hashing", []string{"twoSum", "containsDuplicate", "frequencyMap", "firstUniqueChar", "groupAnagrams", "singleNumber"}},
	{"Two pointers & window", []string{"removeDuplicates", "moveZeroes", "maxArea", "isPalindrome", "maxSumSubarrayK", "longestUniqueSubstring", "dutchFlag"}},
	{"Binary search", []string{"binarySearch", "searchInsert", "findMinRotated", "minEatingSpeed", "quickSelect", "fastPow", "gcd"}},
	{"Trees & stacks", []string{"inorderTraversal", "preorderTraversal", "postorderTraversal", "levelOrderTraversal", "maxDepth", "isValidBST", "isValidParentheses", "dailyTemperatures"}},
	{"DP", []string{"climbStairs", "minCostClimbingStairs", "rob", "coinChange"}},
	{"Graphs", []string{"numIslands", "floodFill", "shortestPathGrid", "canFinish", "dfs", "bfs", "bfsShortestPath", "topoSort", "dijkstra"}},
}

// formatInColumns lays names out in fixed-width columns, filled top-to-bottom
// then left-to-right like `ls`. colContent is the widest name across the whole
// listing, so callers pass one shared value and every block's columns line up.
// termWidth caps the line length (80 is the GNU default for a non-tty).
func formatInColumns(fns []string, indent string, colContent, termWidth int) string {
	if len(fns) == 0 {
		return ""
	}

	colWidth := colContent + 2
	cols := (termWidth - len(indent)) / colWidth
	if cols < 1 {
		cols = 1
	}
	rows := (len(fns) + cols - 1) / cols

	var b strings.Builder
	for row := 0; row < rows; row++ {
		b.WriteString(indent)
		for col := 0; col < cols; col++ {
			idx := col*rows + row
			if idx >= len(fns) {
				break
			}
			fn := fns[idx]
			b.WriteString(fn)
			if (col+1)*rows+row < len(fns) {
				b.WriteString(strings.Repeat(" ", colWidth-len(fn)))
			}
		}
		b.WriteString("\n")
	}

	return b.String()
}

func printCatalog() {
	fmt.Println("Write drills, grouped by pattern:")

	colContent := 0
	for _, entry := range essentialCatalog {
		for _, fn := range entry.fns {
			if len(fn) > colContent {
				colContent = len(fn)
			}
		}
	}

	for _, entry := range essentialCatalog {
		fmt.Println()
		fmt.Printf("%s:\n", entry.group)
		fmt.Print(formatInColumns(entry.fns, "  ", colContent, 80))
	}
}

func printReflexDrill(today drill, brief bool) {
	if brief {
		fmt.Printf("write: %s\n", reflexMainPath(today))
		return
	}
	fmt.Printf("WRITE %s | %s\n", today.day, today.file)
	fmt.Printf("specialty: %s\n", strings.Join(today.functions, ", "))
	fmt.Printf("path: drills/write/reflex/%s/\n", today.file)
}

// reflexMainPath is today's blank drill file, relative to the repo root.
func reflexMainPath(today drill) string {
	return filepath.Join("drills", "write", "reflex", today.file, "main.go")
}

func printSolutionReflex(today drill, brief bool) {
	if brief {
		fmt.Printf("write: drills/solutions/reflex/%s/main.go\n", today.file)
		return
	}
	fmt.Printf("WRITE solution %s | %s\n", today.day, today.file)
	fmt.Printf("path: drills/solutions/reflex/%s/main.go\n", today.file)
	fmt.Printf("notes: drills/solutions/%s.md\n", today.file)
}

func printToday(today drill, brief bool) {
	log, now := currentLog(), time.Now()
	if brief {
		fmt.Printf("write: %s\n", reflexMainPath(today))
		fmt.Printf("       specialty: %s\n", strings.Join(today.functions, ", "))
		printReview(log, now, today.file, true)
		printSkillQuestions(today.day)
		return
	}
	printSessionGap(log, now)
	fmt.Printf("WRITE %s | %s\n", today.day, today.file)
	fmt.Printf("specialty: %s\n", strings.Join(today.functions, ", "))
	fmt.Printf("path: drills/write/reflex/%s/\n", today.file)

	if today.understandWarmup != "" {
		fmt.Printf("\n  Warm-up ask: %s\n", today.understandWarmup)
	}
	printAskWarmup(today.day)
	printReview(log, now, today.file, false)
	printProblemMap(today.file)

	fmt.Println("\nrecognize: go run . -- --recognize   (5 unlabeled problems, name the pattern)")
	fmt.Println("run:       go run . -- --run reflex")
}

// currentLog loads the drill log for the repo containing the working directory.
func currentLog() drillLog {
	wd, err := os.Getwd()
	if err != nil {
		return drillLog{Functions: map[string]fnRecord{}}
	}
	return loadLog(findRepoRoot(wd))
}

// hasFlag reports whether flag was passed on the command line. Retained for
// callers that inspect os.Args directly; main uses the parsed playOpts.
func hasFlag(flag string) bool {
	for _, a := range os.Args[1:] {
		if a == flag {
			return true
		}
	}
	return false
}

func main() {
	today := todayDrillFromWeekday(time.Now().Weekday())

	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	repoRoot := findRepoRoot(root)
	_, drillPath := resolvePlayPaths(root, today.file)

	opts, ctl, parseErr := parsePlay(os.Args[1:])
	switch ctl {
	case gnuHelp:
		printHelp()
		return
	case gnuVersion:
		printVersion(playProg)
		return
	case gnuErr:
		os.Exit(2)
	}
	if parseErr {
		os.Exit(2)
	}
	brief := opts.brief
	revealSkillAnswers = opts.show
	runMode := opts.runMode

	if opts.weak {
		printWeakFunctions(repoRoot, 5)
		return
	}
	if opts.hint != "" {
		if err := printHints(opts.hint); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", playProg, err)
			os.Exit(2)
		}
		return
	}
	if opts.recognize {
		if err := recognize(repoRoot, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", playProg, err)
			os.Exit(1)
		}
		return
	}
	if opts.fns != "" {
		fns, err := parseFnList(opts.fns)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", playProg, err)
			os.Exit(2)
		}
		if runMode != "" {
			if !gradeAndLog(repoRoot, fns) {
				os.Exit(1)
			}
			return
		}
		if err := blankFunctions(repoRoot, fns, time.Now()); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", playProg, err)
			os.Exit(1)
		}
		fmt.Println("Name each pattern, write the skeleton, then the code — and run once:")
		fmt.Printf("  go run . -- --run --fn=%s\n", strings.Join(fns, ","))
		return
	}
	if opts.missed != "" || opts.got != "" {
		code := 0
		for _, c := range []struct {
			list string
			miss bool
		}{{opts.missed, true}, {opts.got, false}} {
			if c.list == "" {
				continue
			}
			ids := strings.Split(c.list, ",")
			if err := recordSkills(repoRoot, ids, c.miss); err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", playProg, err)
				code = 2
				continue
			}
			verb := "missed"
			if !c.miss {
				verb = "recovered"
			}
			fmt.Printf("skills %s: %s\n", verb, strings.Join(ids, ", "))
		}
		if code != 0 {
			os.Exit(code)
		}
		return
	}
	if opts.setup {
		fmt.Println("Setting up write reflex drills from blanks/ ...")
		fmt.Println()
		if err := setupAllDrills(repoRoot); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println()
		fmt.Println("Setup complete. Start with: go run .")
		return
	}

	if opts.catalog {
		printCatalog()
		return
	}
	if opts.problems {
		printProblemSet()
		return
	}
	if opts.drillKind == "reflex" {
		printReflexDrill(today, brief)
		return
	}
	if opts.solutionKind == "reflex" {
		printSolutionReflex(today, brief)
		return
	}
	if opts.reset {
		target, path := today, drillPath
		if opts.resetTopic != "" {
			target, _ = topicDrill(opts.resetTopic)
			_, path = resolvePlayPaths(root, target.file)
		}
		if err := resetTodayDrill(target, path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		stampStarted(repoRoot, target.functions, time.Now())
		return
	}

	if runMode == "topic" {
		d, _ := topicDrill(opts.runTopic)
		if !gradeAndLog(repoRoot, d.functions) {
			os.Exit(1)
		}
		return
	}

	if runMode == "" {
		printToday(today, brief)
	}

	switch runMode {
	case "reflex", "all":
		if hasTestFiles(drillPath) {
			if !gradeAndLog(repoRoot, today.functions) {
				os.Exit(1)
			}
			return
		}
		ok, output, _ := runDrillWithLog(drillPath)
		fmt.Print(output)
		if !ok {
			updateLogFromOutput(repoRoot, output, today.functions)
			os.Exit(1)
		}
		updateLogFromOutput(repoRoot, output, today.functions)
	}
}
