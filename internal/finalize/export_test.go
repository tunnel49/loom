package finalize

import "time"

// SwapOpenSpec makes finalize run archive in place of OpenSpec in its container, and gives what undoes it.
func SwapOpenSpec(archive func(loom, work, change string) (string, error)) (restore func()) {
	before := runOpenSpec
	runOpenSpec = archive
	return func() { runOpenSpec = before }
}

// ContainerOpenSpec is the real run, in a container.
var ContainerOpenSpec = containerOpenSpec

// SetOpenSpecLimit sets the longest that OpenSpec may take, until the function it gives is called.
func SetOpenSpecLimit(d time.Duration) (restore func()) {
	old := openSpecLimit
	openSpecLimit = d
	return func() { openSpecLimit = old }
}
