package main

import "testing"

func TestContainsSearchTermMatchesTitleAndTranscript(t *testing.T) {
	item := comic{
		Title:      "Earth",
		Transcript: "A planet in the solar system",
	}

	if !containsSearchTerm(item, "earth") {
		t.Fatalf("expected item to match search term 'earth'")
	}
}
