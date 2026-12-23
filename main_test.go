package main

import "testing"

func TestBatteryDecision(t *testing.T) {
	for _, tc := range []report{
		{0, "recharge"}, {20, "recharge"}, {21, "continue"}, {100, "continue"},
	} {
		got, err := check(tc.Battery)
		if err != nil || got != tc {
			t.Errorf("check(%d) = %v, %v; want %v", tc.Battery, got, err, tc)
		}
	}
}

func TestInvalidBattery(t *testing.T) {
	for _, level := range []int{-1, 101} {
		if _, err := check(level); err == nil {
			t.Errorf("accepted invalid battery level %d", level)
		}
	}
}
