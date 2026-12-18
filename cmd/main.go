// Craig Abt Tomkow
// 2026-12-18
// 2026 Advent of Code day 1

package main

import (
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

func multiplyNumbers(x ...int) int {
	var tmp = 1
	for _, v := range x {
		tmp = tmp * v
	}
	return tmp
}

func main() {
	// get numbers into a slice of int's
	fsys := os.DirFS("1")
	contents, _ := fs.ReadFile(fsys, "numbers.txt")
	contentsList := strings.Split(string(contents), "\n")
	m := make(map[int]int)

	for i := 0; i < len(contentsList); i++ {
		num, _ := strconv.Atoi(contentsList[i])
		_, exists := m[num]
		if !exists {
			m[num] = 1
		}
		if exists {
			m[num] = m[num] + 1
		}

	}

	// parse slice for top 3 most common occurring numbers
	// keep looping until 3 values are populated in the allHighestKeys slice
	// each loop that finds the most common value, then removes that value from the map for the next iteration
	targetKeyNum := 3
	var highestCount = 0
	var highestKeys []int
	var allHighestKeys []int

	for len(allHighestKeys) < targetKeyNum {

		for k, v := range m {
			if v == highestCount {
				highestKeys = append(highestKeys, k)
			}
			if v > highestCount {
				highestKeys = nil
				highestKeys = append(highestKeys, k)
				highestCount = v
			}
		}
		for _, v := range highestKeys {
			delete(m, v)
		}
		allHighestKeys = append(allHighestKeys, highestKeys...)
		highestKeys = nil
		highestCount = 0
	}

	fmt.Print(multiplyNumbers(allHighestKeys...))
	os.Exit(0)

}
