package main

import (
	"fmt"
	"os"
	"strings"
)

func ParseYamlFrontmatter(filepath string) (map[string]string, error) {
	bytes, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(bytes[:]), "\n")

	if len(lines) == 0 {
		return nil, fmt.Errorf("Expected non empty file")
	}

	trimmed_line := strings.Trim(lines[0], " \t")
	if trimmed_line != "---" {
		return nil, fmt.Errorf("Expected file to start with '---'")
	}

	props := make(map[string]string, 0)

	did_frontmatter_end := false

	for i := 1; i < len(lines); i++ {
		line := strings.Trim(lines[0], " \t")

		if line == "---" {
			// frontmatter end
			did_frontmatter_end = true

			props["prompt"] = strings.Join(lines[i+1:], "\n")
			break
		}

		key, value, found := strings.Cut(line, ":")

		if !found {
			fmt.Fprintf(os.Stderr, ": not found in yaml frontmatter line, skipping line\n")
			continue
		}

		props[key] = value
	}

	if !did_frontmatter_end {
		return nil, fmt.Errorf("Expected frontmatter end marked with '---' but is missing in file")
	}

	return props, nil
}
