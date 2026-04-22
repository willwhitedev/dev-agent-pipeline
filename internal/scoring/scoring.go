package scoring

import (
	"strings"
)

type Assessment struct {
	Score               int      `json:"score"`
	Ready               bool     `json:"ready"`
	Threshold           int      `json:"threshold"`
	RisksCalledOut      bool     `json:"risksCalledOut"`
	TestsIdentified     bool     `json:"testsIdentified"`
	ImplementationClear bool     `json:"implementationClear"`
	BlockingAmbiguities []string `json:"blockingAmbiguities,omitempty"`
	MissingCapabilities []string `json:"missingCapabilities,omitempty"`
	Feedback            []string `json:"feedback"`
}

func Assess(plan string, threshold int) Assessment {
	lower := strings.ToLower(plan)
	score := 40
	assessment := Assessment{Threshold: threshold}

	if len(strings.TrimSpace(plan)) >= 200 {
		score += 15
	} else {
		assessment.Feedback = append(assessment.Feedback, "Expand the plan with concrete implementation details.")
	}
	if strings.Contains(lower, "risk") {
		score += 15
		assessment.RisksCalledOut = true
	} else {
		assessment.Feedback = append(assessment.Feedback, "Call out implementation and delivery risks.")
	}
	if strings.Contains(lower, "test") {
		score += 15
		assessment.TestsIdentified = true
	} else {
		assessment.Feedback = append(assessment.Feedback, "Identify the test strategy.")
	}
	if strings.Contains(lower, "implement") || strings.Contains(lower, "file") || strings.Contains(lower, "module") {
		score += 15
		assessment.ImplementationClear = true
	} else {
		assessment.Feedback = append(assessment.Feedback, "Describe the implementation approach.")
	}

	assessment.BlockingAmbiguities = blockingAmbiguities(plan)
	assessment.MissingCapabilities = missingCapabilities(plan)
	if len(assessment.BlockingAmbiguities) > 0 || len(assessment.MissingCapabilities) > 0 {
		score -= 20
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	assessment.Score = score
	assessment.Ready = score >= threshold && len(assessment.BlockingAmbiguities) == 0 && len(assessment.MissingCapabilities) == 0
	return assessment
}

func blockingAmbiguities(plan string) []string {
	var out []string
	for _, line := range strings.Split(plan, "\n") {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "blocking ambiguity") || strings.Contains(lower, "[blocking]") || strings.Contains(lower, "tbd") {
			out = append(out, strings.TrimSpace(line))
		}
	}
	return out
}

func missingCapabilities(plan string) []string {
	var out []string
	for _, line := range strings.Split(plan, "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "missing_capability:") || strings.HasPrefix(lower, "missing capability:") {
			parts := strings.SplitN(trimmed, ":", 2)
			if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
				out = append(out, strings.TrimSpace(parts[1]))
			}
		}
	}
	return out
}
