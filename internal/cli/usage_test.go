package cli

import (
	"flag"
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
			t.Errorf("%s is missing from helpSections in usage.go", withDashes(name))
		}
	}
}

// The defaults are written into the descriptions by hand, so they have to
// follow when one changes. A default of 0 means that the flag does nothing.
func TestHelpShowsTheDefaults(t *testing.T) {
	useTestFlagSet(t)

	for name := range flagsRequiringValue() {
		f := flag.Lookup(name)
		if f.DefValue == "" || f.DefValue == "0" {
			continue
		}

		if want := "Default: " + f.DefValue; !strings.Contains(f.Usage, want) {
			t.Errorf("%s does not say %q:\n%s", withDashes(name), want, f.Usage)
		}
	}
}
