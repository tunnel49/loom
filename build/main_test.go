package build_test

import (
	"flag"
	"os"
	"testing"
)

// TestMain has 12 tests run at once unless -parallel says otherwise, as ci does: the tests that run against Temporal's
// server mostly wait, and the plain command would run as many as there are cores, too few to end in 5 minutes.
func TestMain(m *testing.M) {
	flag.Parse()
	given := false
	flag.Visit(func(f *flag.Flag) { given = given || f.Name == "test.parallel" })
	if !given {
		_ = flag.Set("test.parallel", "12")
	}
	os.Exit(m.Run())
}
