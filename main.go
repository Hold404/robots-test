// Command robots-test simulates a battery check without robot hardware.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type report struct {
	Battery int    `json:"battery_percent"`
	Action  string `json:"action"`
}

func check(battery int) (report, error) {
	if battery < 0 || battery > 100 {
		return report{}, fmt.Errorf("battery percentage must be between 0 and 100")
	}
	action := "continue"
	if battery <= 20 {
		action = "recharge"
	}
	return report{battery, action}, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: robots-test BATTERY_PERCENT")
		os.Exit(2)
	}
	level, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "expected an integer")
		os.Exit(2)
	}
	result, err := check(level)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
