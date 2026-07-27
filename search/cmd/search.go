package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode"
)

type comic struct {
	Month      string `json:"month"`
	Num        int    `json:"number"`
	Year       string `json:"year"`
	News       string `json:"news"`
	Day        string `json:"day"`
	Transcript string `json:"transcript"`
	Title      string `json:"title"`
}

var stopWords = map[string]struct{}{
	"and": {}, "the": {}, "it": {}, "a": {}, "of": {}, "to": {}, "is": {},
}

func normalize(s string) []string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	cleaned := []string{}
	seen := map[string]struct{}{}
	for _, word := range words {
		if word == "" {
			continue
		}
		if _, isStop := stopWords[word]; isStop {
			continue
		}
		if _, isDupe := seen[word]; isDupe {
			continue
		}
		seen[word] = struct{}{}
		cleaned = append(cleaned, word)
	}

	return cleaned
}

func containsSearchTerm(item comic, term string) bool {
	text := strings.ToLower(strings.Join([]string{item.Title, item.Transcript}, " "))
	return strings.Contains(text, term)
}

func main() {
	var (
		filename     string
		terms        []string
		cleanedTerms []string
		data         []comic
		count        int
	)
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "not enough arguments, include filename and search terms: %#v\n", os.Args)
		os.Exit(-1)
	}
	filename, terms = os.Args[1], os.Args[2:]
	cleanedTerms = normalize(strings.Join(terms, " "))
	raw, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not open file %s\n", filename)
		os.Exit(-1)
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		fmt.Fprintf(os.Stderr, "could not read in data from json\n")
		os.Exit(-1)
	}

outer:
	for _, item := range data {
		for _, word := range cleanedTerms {
			if !containsSearchTerm(item, word) {
				continue outer
			}
		}
		fmt.Fprintf(os.Stdout, "matched: Title: %s, Date: %s/%s/%s, News: %s\n", item.Title, item.Day, item.Month, item.Year, item.News)
		count++
	}
	fmt.Fprintf(os.Stdout, "Matched %d items\n", count)
}
