package main

import (
	"fmt"
)

type Input struct {
	Stops [][]int `json:"stops"`
}

// LatestStart finds the latest loading time for a delivery van with a fixed stop order and customer deadlines.
func LatestStart(in Input) (int, error) {
	var zero int
	if len(in.Stops) == 0 {
		return zero, fmt.Errorf("no stops")
	}
	latest := 1440
	for i := len(in.Stops) - 1; i >= 0; i-- {
		s := in.Stops[i]
		if len(s) != 3 || min(s[0], s[1], s[2]) < 0 || max(s[0], s[1], s[2]) > 1440 {
			return zero, fmt.Errorf("invalid stop")
		}
		latest = min(latest, s[2]) - s[1] - s[0]
		if latest < 0 {
			return zero, fmt.Errorf("infeasible timetable")
		}
	}
	return latest, nil
}
