// Package tally counts how often each line occurs in a text.
package tally

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

type options struct {
	top, min int
	hasTop   bool
}

func parseArgs(args []string) (options, error) {
	var o options
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a != "--top" && a != "--min" {
			return o, fmt.Errorf("unknown argument %q", a)
		}
		if i+1 >= len(args) {
			return o, fmt.Errorf("%s needs a number", a)
		}
		i++
		n, err := strconv.Atoi(args[i])
		if err != nil || n < 0 {
			return o, fmt.Errorf("%s needs a non-negative number, got %q", a, args[i])
		}
		if a == "--top" {
			o.top, o.hasTop = n, true
		} else {
			o.min = n
		}
	}
	return o, nil
}

// Main runs tally and returns its exit code: 0 on success, 1 when reading or writing fails, 2 for bad arguments.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "tally: %v\n", err)
		return 2
	}
	counts := map[string]int{}
	r := bufio.NewReader(stdin)
	for {
		line, err := r.ReadString('\n')
		if line != "" {
			counts[strings.TrimSuffix(line, "\n")]++
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(stderr, "tally: reading input: %v\n", err)
			return 1
		}
	}
	type entry struct {
		line string
		n    int
	}
	var es []entry
	for l, n := range counts {
		if n >= opts.min {
			es = append(es, entry{l, n})
		}
	}
	sort.Slice(es, func(i, j int) bool {
		if es[i].n != es[j].n {
			return es[i].n > es[j].n
		}
		return es[i].line < es[j].line
	})
	if opts.hasTop && opts.top < len(es) {
		es = es[:opts.top]
	}
	var sb strings.Builder
	for _, e := range es {
		fmt.Fprintf(&sb, "%d %s\n", e.n, e.line)
	}
	if _, err := io.WriteString(stdout, sb.String()); err != nil {
		fmt.Fprintf(stderr, "tally: writing output: %v\n", err)
		return 1
	}
	return 0
}
