package util

import (
	"bufio"
	_ "embed"
	"io"
	"os"
	"strings"
)

//go:embed words.txt
var wordList string

// words are what names and tokens are made of.
var words = strings.Fields(wordList)

// customNames are used instead of made names, if the file exists.
var customNames = loadNames("/etc/gone/assets", "names.txt")

// loadNames returns trimmed names from a file, if any.
func loadNames(dir, filename string) []string {
	f, err := os.OpenInRoot(dir, filename)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()

	return loadNamesFromReader(f)
}

func loadNamesFromReader(r io.Reader) []string {
	scanner := bufio.NewScanner(r)

	var names []string

	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name != "" {
			names = append(names, name)
		}
	}

	if scanner.Err() != nil {
		return nil
	}

	return names
}
