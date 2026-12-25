package finalize

// SwapOpenSpec makes finalize run archive in place of OpenSpec in its container, and gives what undoes it.
func SwapOpenSpec(archive func(loom, work, change string) (string, error)) (restore func()) {
	before := runOpenSpec
	runOpenSpec = archive
	return func() { runOpenSpec = before }
}

// ContainerOpenSpec is the real run, in a container.
var ContainerOpenSpec = containerOpenSpec
