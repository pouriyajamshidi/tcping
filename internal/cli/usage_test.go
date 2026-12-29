package cli

import (
	"strings"
	"testing"
)

// The help lists the flags by hand, so a new flag would be left out of it
// without a word. Each one has to be there once, and has to say what value it
// takes, if any.
func TestHelpListsEveryFlag(t *testing.T) {
	registered := registeredFlagNames(t)
	useTestFlagSet(t)
	takesValue := flagsRequiringValue()

	listed := map[string]bool{}
	for _, section := range helpSections {
		for _, flagAndValue := range section.flags {
			dashedName, value, _ := strings.Cut(flagAndValue, " ")
			name := strings.TrimLeft(dashedName, "-")

			if listed[name] {
				t.Errorf("%s is in the help twice", dashedName)
			}
			listed[name] = true

			if !registered[name] && name != helpFlag {
				t.Errorf("%s is in the help but is not a tcping flag", dashedName)
			}

			if takesValue[name] != (value != "") {
				t.Errorf("%q: takes a value = %v, but the help shows %q", dashedName, takesValue[name], value)
			}
		}
	}

	for name := range registered {
		if !listed[name] {
			t.Errorf("-%s is missing from helpSections in usage.go", name)
		}
	}
}
