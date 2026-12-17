package routing

import "testing"

func costForTest(r *route) int64 {
	return r.cost
}

func TestNextHop(t *testing.T) {
	first := &route{name: "east", cost: 4}
	routes := []*route{
		nil,
		{name: "closed", cost: 1, blocked: true},
		{name: "north", cost: 5},
		first,
		{name: "west", cost: 4},
	}
	if name, ok := nextHop(routes); !ok || name != "east" {
		t.Fatalf("nextHop returned (%q, %t)", name, ok)
	}
	if goMLChoose(routes) != first || goMLCheck(routes) != first.cost {
		t.Fatal("expected the original first minimum-cost route")
	}
	if goMLChoose(nil) != nil || goMLChoose(routes[:2]) != nil {
		t.Fatal("expected nil for no usable routes")
	}
}
