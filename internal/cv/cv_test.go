package cv

import "testing"

// A change written for a line that has been changed since is left out, not
// put in the place of something else.
func TestAChangeForALineThatIsGoneIsSkipped(t *testing.T) {
	base := CV{Sections: []Section{{Title: "Experience", Items: []Item{{Heading: "Manager", Bullets: []string{"Ran payroll", "Led a rollout"}}}}}}
	out, skipped := Apply(base, []Change{
		{ID: "s0.i0.b0", Before: "Led  a ROLLOUT", After: "Led a rollout in 14 countries"},
		{ID: "s0.i0.b1", Before: "Led a rollout", After: "Led a rollout in 14 countries"},
	})
	if got := out.Sections[0].Items[0].Bullets; len(skipped) != 1 || got[0] != "Ran payroll" || got[1] != "Led a rollout in 14 countries" {
		t.Errorf("%q, %d skipped", got, len(skipped))
	}
}
