package testhook

import "fmt"

// FailureForTest is the head of failure for a run that failed with out.
func FailureForTest(folder, timeout string, out []byte) string {
	return failure(folder, timeout, out, fmt.Errorf("exit status 1")).head
}
