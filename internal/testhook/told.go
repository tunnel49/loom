package testhook

import (
	"slices"
	"strings"
)

// Told is what a reviewer of a commit is told of the result r of its tests, in paragraphs, the last with its blank line after it. archived says
// that finalize merged the Change into the specs and archived it after the run. It is empty when no folder had tests.
func Told(r Result, archived bool) string {
	tested := r.Tested()
	if len(tested) == 0 {
		return ""
	}
	var where []string
	allPassed := true
	for _, f := range tested {
		where = append(where, "in "+place(f.Folder))
		allPassed = allPassed && f.Status == Passed
	}
	first := "When the agent that built this commit said that it was done, the factory ran all Go tests " + joinAnd(where) + "."
	if allPassed {
		first += " All passed."
	} else {
		for _, f := range tested {
			first += " " + sentences(f)
		}
	}
	paragraphs := []string{first,
		"The tests ran in that agent's sandbox. Tests that lack something there, such as gVisor or a file that the agent wasn't given, skip themselves."}
	if archived {
		paragraphs = append(paragraphs, "After that run the factory merged the Change into `openspec/specs/` and moved it to `openspec/changes/archive/`. Tests that read files there have not run on them as they are now.")
	}
	return strings.Join(paragraphs, "\n\n") + "\n\n"
}

// place names a folder as a sentence has it: the root, or the folder in code.
func place(folder string) string {
	if folder == "." {
		return "the root"
	}
	return quote(folder + "/")
}

// joinAnd joins parts as "a", "a and b" or "a, b and c".
func joinAnd(parts []string) string {
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

// quote shows s as code, with a fence that s can't close.
func quote(s string) string {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	if longest > 0 {
		return fence + " " + s + " " + fence
	}
	return fence + s + fence
}

func quoted(names []string) string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = quote(n)
	}
	return strings.Join(out, ", ")
}

// sentences tells what became of one folder's tests.
func sentences(f Folder) string {
	here := "In " + place(f.Folder)
	if f.Status == Passed {
		return here + " all passed."
	}
	var out []string
	built := slices.DeleteFunc(slices.Clone(f.Packages), func(p string) bool { return slices.Contains(f.NoBuild, p) })
	lead := here
	if len(f.Tests) > 0 {
		out = append(out, lead+" these tests failed: "+quoted(f.Tests)+".")
		lead = "The"
	}
	switch {
	case len(built) == 0 && len(f.NoBuild) > 0:
		out = append(out, packagesLead(lead, len(out) == 0)+quoted(f.NoBuild)+" (didn't build).")
	case len(f.NoBuild) == 0 && len(built) > 0:
		out = append(out, packagesLead(lead, len(out) == 0)+quoted(built)+".")
	case len(f.NoBuild) > 0:
		out = append(out, packagesLead(lead, len(out) == 0)+quoted(built)+".", "These packages didn't build: "+quoted(f.NoBuild)+".")
	}
	if len(out) == 0 {
		out = append(out, here+" the tests failed.")
	}
	if f.More > 0 {
		out = append(out, "Some more names are left out.")
	}
	return strings.Join(out, " ")
}

// packagesLead starts the sentence about packages: with the folder when nothing was said of it before.
func packagesLead(lead string, first bool) string {
	if first {
		return lead + " these packages failed: "
	}
	return "These packages failed: "
}
