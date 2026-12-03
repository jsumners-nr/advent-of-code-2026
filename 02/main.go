package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"slices"
	"strings"
)

var logger *log.Logger
var ring = []string{"r", "o", "y", "g", "b", "v"}

func main() {
	if os.Getenv("DEBUG") != "" {
		handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == "msg" {
					return a
				}
				return slog.Attr{}
			},
		})
		logger = slog.NewLogLogger(handler, slog.LevelInfo)
	} else {
		logger = slog.NewLogLogger(slog.DiscardHandler, slog.LevelError)
	}

	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("Must specify program file to read.")
		os.Exit(1)
	}

	inputProgram, err := inputToString(args[0])
	if err != nil {
		fmt.Printf("%s\n", err)
		os.Exit(1)
	}

	normalizedProgram := normalizeProgram(inputProgram)
	r := strings.NewReader(normalizedProgram)
	prg, err := parseProgram(r)
	if err != nil {
		logger.Printf("Failed to read program: %s\n", err)
		os.Exit(1)
	}

	logger.Printf("Program: %v\n", prg)
	start := "r"
	dist := 0
	for i := 0; i < len(prg); i += 1 {
		end := prg[i]
		dist += calcDistance(start, end)
		start = end
	}
	logger.Printf("Total distance: %d\n", dist)
}

func inputToString(filePath string) (string, error) {
	_, err := os.Stat(filePath)
	if err != nil && errors.Is(err, os.ErrNotExist) == false {
		return "", fmt.Errorf("File %s exists but cannot read: %w", filePath, err)
	} else if err != nil {
		// User provided a string to parse instead of a file to read.
		return filePath, nil
	}

	inputFile, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("Failed to open file %s: %w", inputFile, err)
	}
	defer inputFile.Close()

	input, err := io.ReadAll(inputFile)
	if err != nil {
		return "", fmt.Errorf("Failed to read file contents: %w", err)
	}

	return strings.TrimSpace(string(input)), nil
}

func parseProgram(reader io.ByteReader) ([]string, error) {
	result := make([]string, 0)
	for {
		b, err := reader.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return result, nil
			}
			return nil, err
		}

		result = append(result, string(b))
	}
}

func calcDistance(origination, destination string) int {
	logger.Printf("calculating %s => %s\n", origination, destination)
	dist := 0
	startPos := slices.Index(ring, origination)
	prefix := ring[:startPos+1]
	suffix := ring[startPos+1:]
	plot := slices.Concat(suffix, prefix)

	logger.Printf("plot: %v\n", plot)
	currPos := origination
	for i := 0; i < len(plot); i += 1 {
		if currPos == plot[i] {
			// We are at the start posistion. Distance should not be incremented.
			logger.Printf("at start pos: (%s, %s)\n", currPos, plot[i])
			continue
		}
		dist += 1
		logger.Printf("advancing from %s => %s (dist: %d)\n", currPos, plot[i], dist)
		currPos = plot[i]

		if currPos == destination {
			logger.Printf("reached destination: (%s, %s) (dist: %d)\n", currPos, destination, dist)
			break
		}
	}

	// TODO: invent a loop that starts from the origin and rings to the dest
	logger.Printf("returning dist: %d\n", dist)
	return dist
}

func normalizeProgram(input string) string {
	accumulator := map[string]int{
		"r": 0,
		"o": 0,
		"y": 0,
		"g": 0,
		"b": 0,
		"v": 0,
	}

	for _, r := range input {
		char := string(r)
		accumulator[char] += 1
	}

	buf := strings.Builder{}
	// This is so ugly.
	if accumulator["r"] > 0 {
		buf.WriteString(strings.Repeat("r", accumulator["r"]))
		buf.WriteString(strings.Repeat("v", accumulator["v"]))
		buf.WriteString(strings.Repeat("b", accumulator["b"]))
		buf.WriteString(strings.Repeat("g", accumulator["g"]))
		buf.WriteString(strings.Repeat("y", accumulator["y"]))
		buf.WriteString(strings.Repeat("o", accumulator["o"]))
	} else if accumulator["o"] > 0 {
		buf.WriteString(strings.Repeat("o", accumulator["o"]))
		buf.WriteString(strings.Repeat("r", accumulator["r"]))
		buf.WriteString(strings.Repeat("v", accumulator["v"]))
		buf.WriteString(strings.Repeat("b", accumulator["b"]))
		buf.WriteString(strings.Repeat("g", accumulator["g"]))
		buf.WriteString(strings.Repeat("y", accumulator["y"]))
	} else if accumulator["y"] > 0 {
		buf.WriteString(strings.Repeat("y", accumulator["y"]))
		buf.WriteString(strings.Repeat("o", accumulator["o"]))
		buf.WriteString(strings.Repeat("r", accumulator["r"]))
		buf.WriteString(strings.Repeat("v", accumulator["v"]))
		buf.WriteString(strings.Repeat("b", accumulator["b"]))
		buf.WriteString(strings.Repeat("g", accumulator["g"]))
	} else if accumulator["g"] > 0 {
		buf.WriteString(strings.Repeat("g", accumulator["g"]))
		buf.WriteString(strings.Repeat("y", accumulator["y"]))
		buf.WriteString(strings.Repeat("o", accumulator["o"]))
		buf.WriteString(strings.Repeat("r", accumulator["r"]))
		buf.WriteString(strings.Repeat("v", accumulator["v"]))
		buf.WriteString(strings.Repeat("b", accumulator["b"]))
	} else if accumulator["b"] > 0 {
		buf.WriteString(strings.Repeat("b", accumulator["b"]))
		buf.WriteString(strings.Repeat("g", accumulator["g"]))
		buf.WriteString(strings.Repeat("y", accumulator["y"]))
		buf.WriteString(strings.Repeat("o", accumulator["o"]))
		buf.WriteString(strings.Repeat("r", accumulator["r"]))
		buf.WriteString(strings.Repeat("v", accumulator["v"]))
	} else if accumulator["v"] > 0 {
		buf.WriteString(strings.Repeat("v", accumulator["v"]))
		buf.WriteString(strings.Repeat("b", accumulator["b"]))
		buf.WriteString(strings.Repeat("g", accumulator["g"]))
		buf.WriteString(strings.Repeat("y", accumulator["y"]))
		buf.WriteString(strings.Repeat("o", accumulator["o"]))
		buf.WriteString(strings.Repeat("r", accumulator["r"]))
	}

	return buf.String()
}
