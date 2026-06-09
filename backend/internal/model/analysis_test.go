package model

import (
	"encoding/json"
	"testing"
)

func TestSectionSuggestionUnmarshalStringFields(t *testing.T) {
	body := []byte(`{
		"section": "Experience",
		"problems": ["too generic"],
		"suggestions": ["add scope"],
		"before": "Built APIs.",
		"after": "Built backend APIs for internal tools."
	}`)

	var suggestion SectionSuggestion
	if err := json.Unmarshal(body, &suggestion); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if suggestion.Before != "Built APIs." {
		t.Fatalf("Before = %q, want %q", suggestion.Before, "Built APIs.")
	}
	if suggestion.After != "Built backend APIs for internal tools." {
		t.Fatalf("After = %q, want %q", suggestion.After, "Built backend APIs for internal tools.")
	}
}

func TestSectionSuggestionUnmarshalArrayTextFields(t *testing.T) {
	body := []byte(`{
		"section": "Projects",
		"problems": [],
		"suggestions": [],
		"before": ["Project A: built service.", "Project B: maintained dashboard."],
		"after": ["Project A: built Go service.", "Project B: maintained Vue dashboard."]
	}`)

	var suggestion SectionSuggestion
	if err := json.Unmarshal(body, &suggestion); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	wantBefore := "Project A: built service.\nProject B: maintained dashboard."
	if suggestion.Before != wantBefore {
		t.Fatalf("Before = %q, want %q", suggestion.Before, wantBefore)
	}

	wantAfter := "Project A: built Go service.\nProject B: maintained Vue dashboard."
	if suggestion.After != wantAfter {
		t.Fatalf("After = %q, want %q", suggestion.After, wantAfter)
	}
}
