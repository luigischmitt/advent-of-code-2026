package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"sort"
	"strconv"
)

type freq struct {
	n     int
	count int
}

func frequencies(path string) ([]freq, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	counts := map[int]int{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, err
		}
		counts[n]++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	items := make([]freq, 0, len(counts))
	for n, count := range counts {
		items = append(items, freq{n, count})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].n < items[j].n
	})

	return items, nil
}

func main() {
	items, err := frequencies("day01/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	for _, item := range items[:3] {
		fmt.Println(item.n, item.count)
	}

	least := append([]freq(nil), items[len(items)-3:]...)
	slices.Reverse(least)
	for _, item := range least {
		fmt.Println(item.n, item.count)
	}
}
