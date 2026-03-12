package main

import (
	"bufio"
	"fmt"
	"os"

	// "structs"
	"testing"
)

func LoadFont() []string {
	file, err := os.Open("standard.txt")
	if err != nil {
		fmt.Println("error opening file", err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	var content []string

	for scanner.Scan() {
		content = append(content, scanner.Text())
	}
	return content
}

func TestGenerateAscii_NotEmpty(t *testing.T) {
	content := LoadFont()

	result := GenerateAscii("A", content)

	if result == "" {
		t.Errorf("expected ASCII output but got empty string")
	}
}

func TestGenerateAscii_Newline(t *testing.T) {
	content := LoadFont()

	result := GenerateAscii("A\\nB", content)

	if result == "" {
		t.Errorf("expected ASCII output but got empty string")
	}
}

func TestGenerateAscii_Table(t *testing.T) {
	content := LoadFont()

	method := []struct {
		input string
	}{
		{"A"},
		{"HELLO THERE"},
		{"HI\\nTHERE"},
	}

	for _, test := range method {
		result := GenerateAscii(test.input, content)

		if result == "" {
			t.Errorf("Input %q produced empty output", test.input)
		}
	}
}
