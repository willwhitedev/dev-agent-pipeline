package scoring

import "testing"

func TestAssessReadyPlan(t *testing.T) {
	plan := `Implementation plan

Implement the requested feature across the relevant files and modules.
Call out expected risks around compatibility and test coverage.
Tests: run the detected test command and add focused unit coverage.
Discovery handling: record TODO items and follow-up work.`

	assessment := Assess(plan, 85)
	if !assessment.Ready {
		t.Fatalf("Ready = false, score = %d, feedback = %v", assessment.Score, assessment.Feedback)
	}
	if assessment.Score < 85 {
		t.Fatalf("Score = %d, want >= 85", assessment.Score)
	}
}

func TestAssessBlocksMissingCapabilities(t *testing.T) {
	plan := `Implementation plan

Implement the requested feature across the relevant files and modules.
Risks: missing external tooling.
Tests: run the detected test command.
Missing capability: playwright`

	assessment := Assess(plan, 85)
	if assessment.Ready {
		t.Fatal("Ready = true, want false")
	}
	if len(assessment.MissingCapabilities) != 1 || assessment.MissingCapabilities[0] != "playwright" {
		t.Fatalf("MissingCapabilities = %#v, want playwright", assessment.MissingCapabilities)
	}
}

func TestAssessBlocksAmbiguity(t *testing.T) {
	plan := `Implementation plan

Implement the requested feature across the relevant files and modules.
Risks: unclear acceptance.
Tests: run the detected test command.
[blocking] user must choose a database`

	assessment := Assess(plan, 85)
	if assessment.Ready {
		t.Fatal("Ready = true, want false")
	}
	if len(assessment.BlockingAmbiguities) == 0 {
		t.Fatal("BlockingAmbiguities is empty")
	}
}
