package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// calls from terminal
	text := os.Args[1]

	// opens file and writes error handling pattern
	file, err := os.Open("banner/standard.txt")
	if err != nil {
		fmt.Println("error opening file", err)
		return
	}
	defer file.Close() // closes the file

	scanner := bufio.NewScanner(file) // reads the file

	var content []string
	for scanner.Scan() {
		lines := scanner.Text()
		content = append(content, lines)
	}

	// error handling pattern for file reading
	err = scanner.Err()
	if err != nil {
		fmt.Println("error reading", err)
		return
	}

	// calls the helper function
	result := GenerateAscii(text, content)
	fmt.Print(result)

}

func GenerateAscii(text string, content []string) string {
	// splits "text" by newline
	newText := strings.Split(text, "\\n")

	var result strings.Builder

	// range loop to carry the split adjustment
	for j, val := range newText {
		if val == "" {
			result.WriteString("\n")
			continue
		}
		// outer loop prints the row
		for row := 0; row < 8; row++ {
			for i := 0; i < len(newText[j]); i++ { // inner loop prints the characters
				asciival := newText[j][i]
				start := int(asciival-32)*9 + 1 // logic to generate the ascii start
				char := content[start+row]
				result.WriteString(char)
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}
