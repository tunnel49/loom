package finalize_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/finalize"
)

func req(name, text string) string {
	return "### Requirement: " + name + "\n" + text + "\n\n#### Scenario: " + name + " works\n- **WHEN** a\n- **THEN** b\n"
}

func specOf(tail string, reqs ...string) string {
	s := "# count Specification\n\n## Purpose\n\nIt counts.\n\n## Requirements\n\n" + strings.Join(reqs, "\n")
	if tail != "" {
		s += "\n" + tail
	}
	return s
}

func merged(t *testing.T, spec, part string) string {
	t.Helper()
	got, err := finalize.MergePart("count", spec, true, part)
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	return got
}

func refused(t *testing.T, spec string, exists bool, part string, names ...string) {
	t.Helper()
	got, err := finalize.MergePart("count", spec, exists, part)
	if err == nil {
		t.Fatalf("merged:\n%s", got)
	}
	for _, n := range names {
		if !strings.Contains(err.Error(), n) {
			t.Errorf("the reason %q lacks %q", err, n)
		}
	}
}

// Scenario: Added, modified and removed (spec step-result), also with the sections in another order, and with a
// section after the requirements, which stays last.
func TestMergeAddedModifiedRemoved(t *testing.T) {
	const tail = "## Notes\n\nSome notes.\n"
	spec := specOf(tail, req("One", "1"), req("Two", "2"), req("Three", "3"))
	added := "## ADDED Requirements\n\n" + req("Four", "4")
	modified := "## MODIFIED Requirements\n\n" + req("Two", "2 new")
	removed := "## REMOVED Requirements\n\n### Requirement: One\n**Reason**: gone.\n"
	want := specOf(tail, req("Two", "2 new"), req("Three", "3"), req("Four", "4"))
	for name, part := range map[string]string{
		"in the order of the form": "# Spec Delta\n\n" + modified + "\n" + removed + "\n" + added,
		"in another order":         added + "\n" + removed + "\n" + modified,
	} {
		if got := merged(t, spec, part); got != want {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, want)
		}
	}
}

// Scenario: A renamed requirement (spec step-result).
func TestMergeRenamed(t *testing.T) {
	spec := specOf("", req("One", "1"), req("Two", "2"))
	part := "## RENAMED Requirements\n\n- FROM: `### Requirement: One`\n- TO: `### Requirement: First`\n"
	if got, want := merged(t, spec, part), strings.Replace(spec, "Requirement: One", "Requirement: First", 1); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Scenario: Renamed and modified (spec step-result).
func TestMergeRenamedAndModified(t *testing.T) {
	spec := specOf("", req("One", "1"), req("Two", "2"))
	part := "## MODIFIED Requirements\n\n" + strings.Replace(req("First", "1 new"), "First works", "One works", 1) +
		"\n## RENAMED Requirements\n\n- FROM: `### Requirement: One`\n- TO: `### Requirement: First`\n"
	want := specOf("", strings.Replace(req("First", "1 new"), "First works", "One works", 1), req("Two", "2"))
	if got := merged(t, spec, part); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Scenario: A new spec (spec step-result), with the whole file as the expected text.
func TestMergeNewSpec(t *testing.T) {
	part := "# Spec Delta\n\n## Purpose\n\nIt counts words.\n\n## ADDED Requirements\n\n" + req("One", "1") + "\n" + req("Two", "2")
	got, err := finalize.MergePart("count", "", false, part)
	want := "# count Specification\n\n## Purpose\n\nIt counts words.\n\n## Requirements\n\n" + req("One", "1") + "\n" + req("Two", "2")
	if err != nil || got != want {
		t.Errorf("got %v:\n%s\nwant:\n%s", err, got, want)
	}
}

// Scenario: A heading in a code block (spec step-result), also for a line `#### Scenario: Example`, which is no
// scenario that can be left out.
func TestMergeHeadingInCodeBlock(t *testing.T) {
	block := func(text string) string {
		return "### Requirement: Fenced\n" + text + "\n\n```markdown\n### Requirement: Example\n#### Scenario: Example\n## Not a section\n```\n\n#### Scenario: Real\n- **WHEN** a\n- **THEN** b\n"
	}
	spec := specOf("", block("old"), req("Other", "o"))
	got := merged(t, spec, "## MODIFIED Requirements\n\n"+block("new")+"\n")
	if want := specOf("", block("new"), req("Other", "o")); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	// The scenario in the code block is no scenario that must stay.
	noReal := strings.Replace(block("new"), "#### Scenario: Real", "#### Scenario: Other", 1)
	refused(t, spec, true, "## MODIFIED Requirements\n\n"+noReal, "count", "Fenced", "Real")
	withExample := strings.Replace(block("new"), "```\n\n#### Scenario: Real", "```\n\n#### Scenario: Real\n- **WHEN** a\n- **THEN** b\n\n#### Scenario: Example", 1)
	if got := merged(t, specOf("", block("old")+"\n#### Scenario: Example\n- **WHEN** a\n- **THEN** b\n"), "## MODIFIED Requirements\n\n"+withExample); !strings.Contains(got, "Scenario: Example") {
		t.Errorf("got:\n%s", got)
	}
}

// Case: a Purpose in a change's part for a spec that is there already leaves the spec's own as it is.
func TestMergeKeepsPurpose(t *testing.T) {
	spec := specOf("", req("One", "1"))
	got := merged(t, spec, "## Purpose\n\nAnother purpose.\n\n## ADDED Requirements\n\n"+req("Two", "2"))
	if want := specOf("", req("One", "1"), req("Two", "2")); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Scenario: A requirement that the spec doesn't have (spec step-result), for each of the three.
func TestMergeMissingRequirement(t *testing.T) {
	spec := specOf("", req("One", "1"))
	refused(t, spec, true, "## MODIFIED Requirements\n\n"+req("Missing", "m"), "count", "Missing")
	refused(t, spec, true, "## REMOVED Requirements\n\n### Requirement: Missing\nReason.\n", "count", "Missing")
	refused(t, spec, true, "## RENAMED Requirements\n\n- FROM: `### Requirement: Missing`\n- TO: `### Requirement: New`\n", "count", "Missing")
}

// Scenario: A name that is taken (spec step-result), for both.
func TestMergeNameTaken(t *testing.T) {
	spec := specOf("", req("One", "1"), req("Two", "2"))
	refused(t, spec, true, "## ADDED Requirements\n\n"+req("One", "1"), "count", "One")
	refused(t, spec, true, "## RENAMED Requirements\n\n- FROM: `### Requirement: Two`\n- TO: `### Requirement: One`\n", "count", "One")
}

// Scenario: A scenario is left out (spec step-result), also when the requirement is renamed too.
func TestMergeScenarioLeftOut(t *testing.T) {
	long := "### Requirement: One\n1\n\n#### Scenario: Empty\n- **WHEN** a\n- **THEN** b\n\n#### Scenario: Long\n- **WHEN** a\n- **THEN** b\n"
	short := "### Requirement: One\n1\n\n#### Scenario: Empty\n- **WHEN** a\n- **THEN** b\n"
	spec := specOf("", long)
	refused(t, spec, true, "## MODIFIED Requirements\n\n"+short, "count", "One", "Long")
	renamed := "## RENAMED Requirements\n\n- FROM: `### Requirement: One`\n- TO: `### Requirement: First`\n"
	refused(t, spec, true, "## MODIFIED Requirements\n\n"+strings.Replace(short, "One", "First", 1)+"\n"+renamed, "count", "First", "Long")
}

// Scenario: A part that says nothing to merge (spec step-result), for both, and for a FROM without its TO.
func TestMergePartSaysNothing(t *testing.T) {
	spec := specOf("", req("One", "1"))
	refused(t, spec, true, "## NEW Requirements\n\n"+req("Two", "2"), "count")
	refused(t, spec, true, "# Spec Delta\n\nNothing.\n", "count")
	refused(t, spec, true, "## RENAMED Requirements\n\n- FROM: `### Requirement: One`\n", "count", "One")
}

// Scenario: A new spec without a Purpose (spec step-result).
func TestMergeNewSpecWithoutPurpose(t *testing.T) {
	refused(t, "", false, "## ADDED Requirements\n\n"+req("One", "1"), "count", "Purpose")
}

// Scenario: The last requirement is removed (spec step-result), and the case of one that is added in its place.
func TestMergeLastRequirementRemoved(t *testing.T) {
	spec := specOf("", req("One", "1"))
	removed := "## REMOVED Requirements\n\n### Requirement: One\nReason.\n"
	refused(t, spec, true, removed, "count", "One", "last requirement")
	if got, want := merged(t, spec, removed+"\n## ADDED Requirements\n\n"+req("Two", "2")), specOf("", req("Two", "2")); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Scenario: A line that can't be read (spec step-result), beside a requirement that can: a rename in another form, a
// heading that is almost a requirement's, before and after a real one, a removal in a list, and text that belongs to no requirement.
func TestMergeLineThatCannotBeRead(t *testing.T) {
	spec := specOf("", req("One", "1"), req("Two", "2"))
	added := "## ADDED Requirements\n\n" + req("Three", "3") + "\n"
	for line, part := range map[string]string{
		"- FROM: `Two`":                      added + "## RENAMED Requirements\n\n- FROM: `Two`\n- TO: `Second`\n",
		"FROM: `### Requirement: Two`":       added + "## RENAMED Requirements\n\nFROM: `### Requirement: Two`\nTO: `### Requirement: Second`\n",
		"### Requirements: Four":             "## ADDED Requirements\n\n### Requirements: Four\n4\n\n" + req("Three", "3"),
		"### Requirements: Five":             added + "### Requirements: Five\n5\n",
		"### requirement: Six":               added + "### requirement: Six\n6\n",
		"- `### Requirement: One`":           added + "## REMOVED Requirements\n\n- `### Requirement: One`\n",
		"* ### Requirement: Two":             added + "## REMOVED Requirements\n\n### Requirement: One\nReason.\n\n* ### Requirement: Two\n",
		"The tool SHALL count in the shade.": "## ADDED Requirements\n\nThe tool SHALL count in the shade.\n\n" + req("Three", "3"),
	} {
		refused(t, spec, true, part, "count", line)
	}
}

// Scenario: The same requirement twice (spec step-result), for each way.
func TestMergeSameRequirementTwice(t *testing.T) {
	spec := specOf("", req("One", "1"), req("Two", "2"))
	removed := "## REMOVED Requirements\n\n### Requirement: One\nReason.\n\n"
	refused(t, spec, true, removed+"## ADDED Requirements\n\n"+req("One", "new"), "count", "One")
	refused(t, spec, true, removed+"## RENAMED Requirements\n\n- FROM: `### Requirement: Two`\n- TO: `### Requirement: One`\n", "count", "One")
	refused(t, spec, true, "## MODIFIED Requirements\n\n"+req("Two", "a")+"\n"+req("Two", "b"), "count", "Two", "twice")
}
