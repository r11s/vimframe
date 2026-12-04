package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// The mouse buttons go to Vim unless the choice says otherwise, so an empty
// choice saves nothing, and the choice survives a round trip. The old key
// "mouseButtons" is ignored.
func TestViewChoiceMouseButtons(t *testing.T) {
	data, err := json.Marshal(ViewChoice{})
	if err != nil || string(data) != "{}" {
		t.Fatalf("empty choice: %s, %v", data, err)
	}
	data, err = json.Marshal(ViewChoice{BlockButtons: true})
	if err != nil || !strings.Contains(string(data), `"blockButtons":true`) {
		t.Fatalf("choice: %s, %v", data, err)
	}
	var back ViewChoice
	if err := json.Unmarshal(data, &back); err != nil || !back.BlockButtons {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
	var old ViewChoice
	if err := json.Unmarshal([]byte(`{"mouseButtons":true}`), &old); err != nil || old.BlockButtons {
		t.Fatalf("old key: %+v, %v", old, err)
	}
}

// Like the contrast, GuiAttrs is on unless the choice says false.
func TestViewChoiceGuiAttrs(t *testing.T) {
	off := false
	data, err := json.Marshal(ViewChoice{GuiAttrs: &off})
	if err != nil || !strings.Contains(string(data), `"guiAttrs":false`) {
		t.Fatalf("choice: %s, %v", data, err)
	}
	var back ViewChoice
	if err := json.Unmarshal(data, &back); err != nil || back.GuiAttrs == nil || *back.GuiAttrs {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
	if env := (ViewChoice{GuiAttrs: &off}).env(); !strings.Contains(env, `"guiAttrs":false`) {
		t.Fatalf("env: %s", env)
	}
}

// Like the contrast, the mouse as in Neovim is on unless the choice says false.
// Only then the start commands set 'mousemodel'.
func TestViewChoiceNeovimMouse(t *testing.T) {
	if !(ViewChoice{}).neovimMouse() || !strings.Contains(setup(ViewChoice{}), "popup_setpos") {
		t.Fatal("default: the mouse as in Neovim")
	}
	off := false
	data, err := json.Marshal(ViewChoice{NeovimMouse: &off})
	if err != nil || !strings.Contains(string(data), `"neovimMouse":false`) {
		t.Fatalf("choice: %s, %v", data, err)
	}
	var back ViewChoice
	if err := json.Unmarshal(data, &back); err != nil || back.neovimMouse() {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
	if strings.Contains(setup(back), "mousemodel") || !strings.Contains(setup(back), "mouse=a") {
		t.Fatalf("off: %s", setup(back))
	}
}
