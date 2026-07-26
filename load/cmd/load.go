package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func fetch(url string) ([]byte, error) {
	fmt.Fprintf(os.Stdout, "connecting to %s now...\n", url)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error fetching data exiting...: %s\n", err)
		resp.Body.Close()
		os.Exit(-1)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading data exiting...: %s\n", err)
		resp.Body.Close()
		os.Exit(-1)
	}
	return data, nil 
}

func main () {
	var (
		fails int
		count int
	)
	f, err := os.Create("../../xkcd.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating file exiting...: %s", err)
		os.Exit(-1)
	}

	defer f.Close()

	fmt.Fprintf(f, "[\n")

	for i := 1; fails < 2; i++ {
		url := fmt.Sprintf("https://xkcd.com/%d/info.0.json", i)
		data, err := fetch(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Skipping number %d due to: %s\n", i, err)
			fails++
			continue
		}
		// add comma at the end of the previous element before adding a entry
		if i != 1 {
			fmt.Fprintf(f, ",\n")
		}
		if _, err := f.Write(data); err != nil {
			fmt.Fprintf(os.Stderr, "error writing to file exiting...: %s\n", err)
			os.Exit(-1)
		}
		fails = 0
		count++
	}
	fmt.Fprintf(f, "\n]\n")   	
	fmt.Fprintf(os.Stdout, "Successfully wrote %d items to json!\n", count+1)
}