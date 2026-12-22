package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func press(p string) addonapi.ButtonGesture {
	return addonapi.ButtonGesture{Button: addonapi.ButtonAction, Press: p}
}

// Device default claims nothing; each gesture set to Do nothing is claimed, and the choices outlive a
// restart.
func TestClaimsFollowTheChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "choices.json")
	k := load(path)
	if got := k.claims(); len(got) != 0 {
		t.Fatalf("default claims %v", got)
	}
	if !k.set("single_press", ChoiceNothing) || k.set("single_press", ChoiceNothing) {
		t.Fatal("set should report a change once")
	}
	if got, want := k.claims(), []addonapi.ButtonGesture{press(addonapi.PressPress)}; !slices.Equal(got, want) {
		t.Errorf("claims %v, want %v", got, want)
	}
	k.set("triple_press", ChoiceNothing)
	k.set("double_press", ChoiceNothing)
	k.set("hold", ChoiceNothing)
	want := []addonapi.ButtonGesture{press(addonapi.PressPress), press(addonapi.PressDouble), press(addonapi.PressTriple), press(addonapi.PressHold)}
	if got := k.claims(); !slices.Equal(got, want) {
		t.Errorf("claims %v, want %v", got, want)
	}
	again := load(path)
	for _, e := range []string{"single_press", "double_press", "triple_press", "hold"} {
		if c := again.choice(e); c != ChoiceNothing {
			t.Errorf("after a restart %s is %q", e, c)
		}
	}
	k.set("single_press", ChoiceDefault)
	// The double and triple press start with a single one, so they go back to the device with it; their
	// choices stay for when it is taken again.
	if got, want := k.claims(), []addonapi.ButtonGesture{press(addonapi.PressHold)}; !slices.Equal(got, want) {
		t.Errorf("claims %v after the single press went back to the device, want %v", got, want)
	}
	k.set("single_press", ChoiceNothing)
	if got := k.claims(); !slices.Equal(got, want) {
		t.Errorf("claims %v with the single press taken again, want %v", got, want)
	}
}

// A file with an unknown choice falls back to Device default.
func TestUnknownChoiceIsDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "choices.json")
	k := &keys{path: path, choices: map[string]string{}}
	k.set("single_press", "Play/pause")
	if c := load(path).choice("single_press"); c != ChoiceDefault {
		t.Errorf("unknown choice loaded as %q", c)
	}
}

// Every gesture has its select in addon.json, with the same options.
func TestManifestMatches(t *testing.T) {
	b, err := os.ReadFile("addon.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Entities []struct {
			Domain  string   `json:"domain"`
			ID      string   `json:"id"`
			Options []string `json:"options"`
		} `json:"entities"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Entities) != len(gestures) {
		t.Fatalf("%d entities for %d gestures", len(m.Entities), len(gestures))
	}
	for i, g := range gestures {
		e := m.Entities[i]
		if e.Domain != "select" || e.ID != g.entity || !slices.Equal(e.Options, Choices) {
			t.Errorf("entity %d is %+v, want select %s with %v", i, e, g.entity, Choices)
		}
	}
}
