package testhook

import "fmt"

// FailureForTest is the head of failure for a run that failed with out.
func FailureForTest(folder, timeout string, out []byte) string {
	return failure(folder, timeout, out, fmt.Errorf("exit status 1")).head
}

// FromJSONForTest gives the plain output and the skips of fromJSON as "package test reason" lines.
func FromJSONForTest(raw string) (string, []string) {
	plain, skips := fromJSON([]byte(raw))
	var l []string
	for _, s := range skips {
		l = append(l, s.pkg+" "+s.test+" "+s.reason)
	}
	return string(plain), l
}

// CapNames cuts names to what a folder's result holds.
var CapNames = capNames

// HasTests says whether the output of a passing run of go test shows a package with tests.
var HasTests = hasTests
