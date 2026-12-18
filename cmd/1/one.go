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
	fsys := os.DirFS("cmd/1")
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
	var lowestCount = 10
	var lowestKeys []int
	var allLowestKeys []int

	for len(allLowestKeys) < targetKeyNum {

		for k, v := range m {
			if v == lowestCount {
				lowestKeys = append(lowestKeys, k)
			}
			if v < lowestCount {
				lowestKeys = nil
				lowestKeys = append(lowestKeys, k)
				lowestCount = v
			}
		}
		for _, v := range lowestKeys {
			delete(m, v)
		}
		allLowestKeys = append(allLowestKeys, lowestKeys...)
		lowestKeys = nil
		lowestCount = 10
	}

	fmt.Print(multiplyNumbers(allLowestKeys...))
	os.Exit(0)

}
