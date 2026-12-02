package app

import "testing"

func TestProfileCommandOnlyConsumesItself(t *testing.T) {
	a := &App{}
	for _, text := range []string{"/profile", "  /PROFILE ", "/Profile"} {
		if !a.profileCommand(text) {
			t.Fatalf("%q was not handled", text)
		}
	}
	for _, text := range []string{"/profiles", "profile", "/profile now", "/party", ""} {
		if a.profileCommand(text) {
			t.Fatalf("%q must stay a normal chat line", text)
		}
	}
	if a.profiling {
		t.Fatal("a capture started outside the world")
	}
}
