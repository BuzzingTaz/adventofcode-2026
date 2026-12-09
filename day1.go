package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func day1(part int) int {
	input, err := os.ReadFile("day1.in")
	if err != nil {
		fmt.Println("Error reading file:", err)
	}

	scanner := bufio.NewScanner(bytes.NewReader(input))

	inputInt := []int{}
	for scanner.Scan() {
		line := scanner.Text()
		inputInt = append(inputInt, func() int {
			num, err := strconv.Atoi(line)
			if err != nil {
				fmt.Println("Error converting string to int:", err)
			}
			return num
		}())
	}

	inputMax := slices.Max(inputInt)
	fMap := make([]int, inputMax+1) // Using slice works since inputMax is smol
	inputUnique := []int{}

	// funi optimization:
	// If len(inputInt) > inputMax, it's faster to make Unique array out of fMap instead of inputInt
	if len(inputInt) < inputMax {
		for _, num := range inputInt {
			if fMap[num] == 0 {
				inputUnique = append(inputUnique, num)
			}
			fMap[num]++
		}
	} else {
		for _, num := range inputInt {
			fMap[num]++
		}
		for i, freq := range fMap {
			if freq > 0 {
				inputUnique = append(inputUnique, i)
			}
		}
	}

	slices.SortFunc(inputUnique, func(a, b int) int {
		return fMap[b] - fMap[a]
	})

	sol := []int{}
	if part == 1 {
		sol = inputUnique[:3]
		// sol = []int{inputUnique[0], inputUnique[1], inputUnique[2]}
		// fmt.Println("Most frequent numbers:", sol[:3])
		// fmt.Println("Frequencies:", fMap[sol[0]], fMap[sol[1]], fMap[sol[2]])
	} else if part == 2 {
		sol = inputUnique[len(inputUnique)-3:]
		// sol = []int{inputUnique[len(inputUnique)-3], inputUnique[len(inputUnique)-2], inputUnique[len(inputUnique)-1]}
		// fmt.Println("Least frequent numbers:", sol[:3])
		// fmt.Println("Frequencies:", fMap[sol[0]], fMap[sol[1]], fMap[sol[2]])
	}

	return (sol[0] * sol[1] * sol[2])
}

