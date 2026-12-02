package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type pair struct {
	value int64
	count int
}

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("Must specify id list file to read.")
		os.Exit(1)
	}

	inputFile, err := os.Open(args[0])
	if err != nil {
		fmt.Printf("Failed to read %s: %s", args[0], err)
		os.Exit(1)
	}
	defer inputFile.Close()

	ids := make(map[int64]int)
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		i, _ := strconv.ParseInt(scanner.Text(), 10, 0)
		ids[i] += 1
	}

	t3 := topThree(ids)
	fmt.Printf("Top three IDs: %d, %d, %d\n", t3[0], t3[1], t3[2])
	fmt.Printf("Total: %d\n", t3[0]*t3[1]*t3[2])

	fmt.Println("")
	l3 := leastThree(ids)
	fmt.Printf("Least three IDs: %d, %d, %d\n", l3[0], l3[1], l3[2])
	fmt.Printf("Total: %d\n", l3[0]*l3[1]*l3[2])
}

func topThree(input map[int64]int) []int64 {
	collection := make([]*pair, 3)
	for key, value := range input {
		if collection[0] == nil {
			collection[0] = &pair{key, value}
			continue
		}

		pair1 := collection[0]
		pair2 := collection[1]
		pair3 := collection[2]
		switch {
		case value > pair1.count:
			collection[2] = pair2
			collection[1] = pair1
			collection[0] = &pair{key, value}

		case pair2 == nil:
			collection[1] = &pair{key, value}

		case pair3 == nil:
			collection[2] = &pair{key, value}

		case value > pair2.count:
			collection[2] = pair2
			collection[1] = &pair{key, value}

		case value > pair3.count:
			collection[2] = &pair{key, value}
		}
	}

	result := make([]int64, 3)
	result[0] = collection[0].value
	result[1] = collection[1].value
	result[2] = collection[2].value
	return result
}

func leastThree(input map[int64]int) []int64 {
	collection := make([]*pair, 3)
	for key, value := range input {
		if collection[0] == nil {
			collection[0] = &pair{key, value}
			continue
		}

		pair1 := collection[0]
		pair2 := collection[1]
		pair3 := collection[2]
		switch {
		case value < pair1.count:
			collection[2] = pair2
			collection[1] = pair1
			collection[0] = &pair{key, value}

		case pair2 == nil:
			collection[1] = &pair{key, value}

		case pair3 == nil:
			collection[2] = &pair{key, value}

		case value < pair2.count:
			collection[2] = pair2
			collection[1] = &pair{key, value}

		case value < pair3.count:
			collection[2] = &pair{key, value}
		}
	}

	result := make([]int64, 3)
	result[0] = collection[0].value
	result[1] = collection[1].value
	result[2] = collection[2].value
	return result
}
