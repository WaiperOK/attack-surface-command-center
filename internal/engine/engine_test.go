package engine

import "testing"

func TestAnalyzeProducesHigherScoreForRiskyInput(t *testing.T) {
	safe := Analyze(Input{Text: "internal note"})
	risky := Analyze(Input{Text: "public admin token leaked"})
	if risky.Score <= safe.Score {
		t.Fatalf("expected risky score > safe score: %f <= %f", risky.Score, safe.Score)
	}
}

func TestAnalyzeCategoryInRange(t *testing.T) {
	out := Analyze(Input{Text: "internet admin secret"})
	if out.Score < 0 || out.Score > 1 {
		t.Fatalf("score out of range: %f", out.Score)
	}
}
