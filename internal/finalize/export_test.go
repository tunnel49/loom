package finalize

// SetToday sets the day that finalize archives by, until the function it gives is called.
func SetToday(day string) (restore func()) {
	old := today
	today = func() string { return day }
	return func() { today = old }
}

// MergePart merges a change's part into the spec called name.
var MergePart = mergePart

// CommitMessage and BuiltMessage are the messages of the commit that is pushed for implement.
var (
	CommitMessage = commitMessage
	BuiltMessage  = builtMessage
	KeepTests     = keepTests
)

// ApprovedOf is approvedOf, for the tests.
var ApprovedOf = approvedOf
