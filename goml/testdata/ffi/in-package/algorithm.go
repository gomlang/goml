package routing

//go:generate goml export-go --in-package _goml

type route struct {
	name    string
	cost    int64
	blocked bool
}

func (r *route) usable() bool {
	return r != nil && !r.blocked
}

func nextHop(routes []*route) (string, bool) {
	if best := goMLChoose(routes); best != nil {
		return best.name, true
	}
	return "", false
}
