package main

import (
	
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var (
	multiLine    = flag.Bool("multiline", false, "Decode multiple lines from file")
	encodeMode   = flag.Bool("encode", false, "Encode a text-art file")
	smartEncode  = flag.Bool("smart-encode", false, "Use smart encoding for repeated patterns")
	beautifyMode = flag.Bool("beautify", false, "Beautify the output with a frame")
	outFile      = flag.String("out", "", "Write output to a file")
)

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) == 0 {
		fmt.Println("Error")
		return
	}

	var inputLines []string
	// Decide input source
	if *multiLine || *encodeMode {
		// Treat first argument as filename
		data, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Println("Error reading file:", err)
			return
		}
		inputLines = strings.Split(string(data), "\n")
	} else {
		// Single string from command line
		inputLines = []string{args[0]}
	}

	var outputLines []string

	if *encodeMode {
		// Encoding mode
		for _, line := range inputLines {
			if *smartEncode {
				outputLines = append(outputLines, smartEncodeLine(line))
			} else {
				outputLines = append(outputLines, simpleEncodeLine(line))
			}
		}
	} else {
		// Decoding mode
		for _, line := range inputLines {
			decoded, err := decodeLine(line)
			if err != nil {
				fmt.Println("Error")
				return
			}
			outputLines = append(outputLines, decoded)
		}
	}

	finalOutput := strings.Join(outputLines, "\n")

	if *beautifyMode {
		finalOutput = beautify(finalOutput)
	}

	fmt.Println(finalOutput)

	// Write to file if --out is used
	if *outFile != "" {
		err := os.WriteFile(*outFile, []byte(finalOutput), 0644)
		if err != nil {
			fmt.Println("Error writing to file:", err)
			return
		} else {
			fmt.Printf("✅ Output written to %s\n", *outFile)
		}
	}
}

// Decodes a single line with pattern [num chars]
func decodeLine(s string) (string, error) {
	re := regexp.MustCompile(`\[(\d+)\s([^\]]+)\]`)
	result := re.ReplaceAllStringFunc(s, func(m string) string {
		matches := re.FindStringSubmatch(m)
		if len(matches) < 3 {
			return m
		}
		count, err := strconv.Atoi(matches[1])
		if err != nil {
			return m
		}
		return strings.Repeat(matches[2], count)
	})
	// Check for unbalanced brackets
	if strings.Contains(result, "[") || strings.Contains(result, "]") {
		return "", fmt.Errorf("unbalanced brackets")
	}
	return result, nil
}

// Simple encoder: counts consecutive same chars
func simpleEncodeLine(line string) string {
	if line == "" {
		return ""
	}
	var sb strings.Builder
	last := line[0]
	count := 1
	for i := 1; i < len(line); i++ {
		if line[i] == last {
			count++
		} else {
			if count > 1 {
				sb.WriteString(fmt.Sprintf("[%d %c]", count, last))
			} else {
				sb.WriteByte(last)
			}
			last = line[i]
			count = 1
		}
	}
	if count > 1 {
		sb.WriteString(fmt.Sprintf("[%d %c]", count, last))
	} else {
		sb.WriteByte(last)
	}
	return sb.String()
}

// Smart encoder: detects repeating patterns (like -_-) 
func smartEncodeLine(line string) string {
	result := ""
	i := 0
	for i < len(line) {
		// Check for single-character runs first
		j := i + 1
		for j < len(line) && line[j] == line[i] {
			j++
		}
		count := j - i
		if count > 1 {
			result += fmt.Sprintf("[%d %c]", count, line[i])
			i = j
			continue
		}

		// Then look for multi-character repeating patterns like -_-
		found := false
		for patternLen := 3; patternLen >= 2; patternLen-- {
			if i+patternLen*2 <= len(line) {
				pattern := line[i : i+patternLen]

				// Skip if pattern is all the same char (e.g., "###")
				allSame := true
				for k := 1; k < len(pattern); k++ {
					if pattern[k] != pattern[0] {
						allSame = false
						break
					}
				}
				if allSame {
					continue
				}

				repeats := 1
				for i+patternLen*(repeats+1) <= len(line) &&
					line[i+patternLen*repeats:i+patternLen*(repeats+1)] == pattern {
					repeats++
				}

				if repeats > 1 {
					result += fmt.Sprintf("[%d %s]", repeats, pattern)
					i += patternLen * repeats
					found = true
					break
				}
			}
		}

		if !found {
			result += string(line[i])
			i++
		}
	}
	return result
}

// Beautify with a header + footer frame
func beautify(s string) string {
	lines := strings.Split(s, "\n")
	width := 0
	for _, l := range lines {
		if len(l) > width {
			width = len(l)
		}
	}
	frame := strings.Repeat("═", width+4)
	var sb strings.Builder
	sb.WriteString("╔" + frame + "╗\n")
	for _, l := range lines {
		sb.WriteString(fmt.Sprintf("║  %-*s  ║\n", width, l))
	}
	sb.WriteString("╚" + frame + "╝\n")
	return sb.String()
}

