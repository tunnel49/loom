package act_test

import (
	"strings"
	"testing"
)

// other is an image that is not the pinned one.
const other = "ghcr.io/tunnel49/loom/agent@sha256:2222222222222222222222222222222222222222222222222222222222222222"

// Scenario: A definition that names no image (spec sandbox-definition).
func TestADefinitionThatNamesNoImage(t *testing.T) {
	s := trial
	s.images = map[string]string{"agent-image-other": other}
	j := runStep(t, s, nil, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if !strings.Contains(j.calls, "podman run "+pinned+"\n") || strings.Contains(j.calls, other) {
		t.Errorf("want the image of agent-image run, and no other:\n%s", j.calls)
	}
}

// Scenario: A definition that names its image (spec sandbox-definition).
func TestADefinitionThatNamesItsImage(t *testing.T) {
	s := trial
	s.definition = "image: agent-image-other" + trialFile
	s.images = map[string]string{"agent-image-other": other}
	j := runStep(t, s, nil, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if !strings.Contains(j.calls, "gh attestation verify oci://"+other+"\n") || !strings.Contains(j.calls, "podman run "+other+"\n") {
		t.Errorf("want the other image checked and run:\n%s", j.calls)
	}
	if strings.Contains(j.calls, pinned) {
		t.Errorf("the image of agent-image was used:\n%s", j.calls)
	}
}
