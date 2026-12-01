package main

import (
	"fmt"
	"sort"
)

func main() {
	var n int
	var a, b int

	events := make([][]int,0)
	fmt.Scan(&n)
	for i:=0; i<n;i++{
		fmt.Scan(&a, &b)
		events = append(events, []int{a, 1})
		events = append(events, []int{b, -1})
	}

	sort.Slice(events, func(i, j int) bool {
		if events[i][0] != events[j][0] {
			return events[i][0] < events[j][0]
		}
		return events[i][1] > events[j][1]
	})

	current := 0
	best := -1
	var bestTime int

	for _, event := range events{
		t, d := event[0], event[1]
		current += d
		if current > best{
			best = current
			bestTime = t
		}

	}

	fmt.Println(bestTime)

}
