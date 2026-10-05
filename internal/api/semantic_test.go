package api

import (
	"testing"

	"icd-converter/internal/embed"
	"icd-converter/internal/icd"
)

func TestHybridMergePreservesComponentScores(t *testing.T) {
	embedResults := []embed.SearchResult{
		{ICDEntry: icd.ICDEntry{Code: "A", Category: "Malattie respiratorie"}, Score: 0.9},
		{ICDEntry: icd.ICDEntry{Code: "B"}, Score: 0.8},
	}
	keywordResults := []embed.SearchResult{
		{ICDEntry: icd.ICDEntry{Code: "A", Category: "Malattie respiratorie"}, Score: 1},
		{ICDEntry: icd.ICDEntry{Code: "C"}, Score: 0.7},
	}

	results := hybridMerge("insufficienza respiratoria", embedResults, keywordResults, 3)
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	if results[0].Code != "A" {
		t.Fatalf("top result = %q, want A", results[0].Code)
	}
	if results[0].MatchType != "hybrid" {
		t.Fatalf("match type = %q, want hybrid", results[0].MatchType)
	}
	if results[0].SemanticScore != 0.9 || results[0].KeywordScore != 1 {
		t.Fatalf("unexpected component scores: %+v", results[0])
	}
	if results[0].ContextScore <= 0 || results[0].RankingScore <= 0 {
		t.Fatalf("expected positive context and ranking scores: %+v", results[0])
	}
}
