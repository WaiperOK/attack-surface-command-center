package engine

import "testing"

func TestRiskyInputHasHigherScore(t *testing.T) {
	safe := Analyze(Input{Text: "internal note"})
	risky := Analyze(Input{Text: "public admin token leaked"})
	if risky.Score <= safe.Score {
		t.Fatalf("expected risky score > safe score: %f <= %f", risky.Score, safe.Score)
	}
}

func TestScoreBounded(t *testing.T) {
	out := Analyze(Input{Text: "public admin token secret internet"})
	if out.Score < 0 || out.Score > 1 {
		t.Fatalf("score out of range: %f", out.Score)
	}
}
