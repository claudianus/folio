package core

import "fmt"

func Explain(plan Plan) []string {
	lines := []string{
		fmt.Sprintf("depth=%s reason=%s keep=%v actions=%d", plan.Depth, plan.Reason, plan.KeepMachine, len(plan.Actions)),
	}
	if plan.KeepMachine {
		lines = append(lines, "the machine stays usable")
	}
	for _, c := range plan.Conflicts {
		lines = append(lines, "note: "+c)
	}
	for _, l := range plan.Limits {
		lines = append(lines, "limit: "+l)
	}
	return lines
}
