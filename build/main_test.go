package build_test

import (
	"flag"
	"os"
	"testing"
)

// parallelGiven is whether -parallel was given, before TestMain set its default.
var parallelGiven bool

// TestMain has 12 tests run at once unless -parallel says otherwise, as ci does: the tests that run against Temporal's
// server mostly wait, and the plain command would run as many as there are cores, too few to end in 5 minutes.
func TestMain(m *testing.M) {
	flag.Parse()
	flag.Visit(func(f *flag.Flag) { parallelGiven = parallelGiven || f.Name == "test.parallel" })
	if !parallelGiven {
		_ = flag.Set("test.parallel", "12")
	}
	os.Exit(m.Run())
}
