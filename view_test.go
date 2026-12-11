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

// The menu of the right button in Neovim: the window's unless the choice says
// "editor". It goes to the Vim script with the rest of the choice.
func TestViewChoiceRightMenu(t *testing.T) {
	if data, err := json.Marshal(ViewChoice{}); err != nil || strings.Contains(string(data), "rightMenu") {
		t.Fatalf("default: %s, %v", data, err)
	}
	choice := ViewChoice{RightMenu: "editor"}
	if env := choice.env(); !strings.Contains(env, `"rightMenu":"editor"`) {
		t.Fatalf("env: %s", env)
	}
	data, _ := json.Marshal(choice)
	var back ViewChoice
	if err := json.Unmarshal(data, &back); err != nil || back.RightMenu != "editor" {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
}

// Jumping to a tag with the mouse is on unless the choice says false.
func TestViewChoiceTagClick(t *testing.T) {
	if data, err := json.Marshal(ViewChoice{}); err != nil || strings.Contains(string(data), "tagClick") {
		t.Fatalf("default: %s, %v", data, err)
	}
	off := false
	choice := ViewChoice{TagClick: &off}
	if env := choice.env(); !strings.Contains(env, `"tagClick":false`) {
		t.Fatalf("env: %s", env)
	}
	data, _ := json.Marshal(choice)
	var back ViewChoice
	if err := json.Unmarshal(data, &back); err != nil || back.TagClick == nil || *back.TagClick {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
}

// The options of Vim in the menu Settings are saved and passed on to Vim.
func TestViewChoiceVimOptions(t *testing.T) {
	on, off := true, false
	choice := ViewChoice{Wrap: &off, Invisible: &on, Indent: 4, Spell: "de", Clipboard: &on}
	data, err := json.Marshal(choice)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"wrap":false`, `"invisible":true`, `"indent":4`, `"spell":"de"`, `"clipboard":true`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("%s is missing in %s", want, data)
		}
	}
	// No choice: nothing at all is written, the vimrc decides.
	data, _ = json.Marshal(ViewChoice{})
	if string(data) != "{}" {
		t.Errorf("empty choice = %s", data)
	}
	var back ViewChoice
	if err := json.Unmarshal([]byte(`{"hlSearch":true,"indent":2}`), &back); err != nil {
		t.Fatal(err)
	}
	if back.HlSearch == nil || !*back.HlSearch || back.Indent != 2 || back.Wrap != nil {
		t.Errorf("read back wrongly: %+v", back)
	}
}

// Every field of Status must be readable from the message "status": a name
// that vimEvent already uses for something else (like "list" for the buffers)
// would make reading the whole message fail.
func TestStatusMessage(t *testing.T) {
	msg := `{"event":"status","line":3,"column":1,"mode":"n","number":true,"wrap":true,
	"invisible":false,"expandTab":false,"hlSearch":true,"ignoreCase":false,"smartCase":false,
	"indent":4,"spell":"de","clipboard":false,"hasClipboard":true,"encoding":"utf-8"}`
	var ev vimEvent
	if err := json.Unmarshal([]byte(msg), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Line != 3 || !ev.Wrap || ev.Indent != 4 || ev.Spell != "de" || !ev.HasClipboard {
		t.Errorf("wrong: %+v", ev.Status)
	}
	// The same names in the message "buffers" stay what they were.
	if err := json.Unmarshal([]byte(`{"event":"buffers","list":[],"current":2}`), &ev); err != nil {
		t.Fatal(err)
	}
}

// The scroll bar of the explorer is on unless the choice says false.
func TestViewChoiceExplorerScrollbar(t *testing.T) {
	data, err := json.Marshal(ViewChoice{})
	if err != nil || string(data) != "{}" {
		t.Fatalf("empty choice: %s, %v", data, err)
	}
	off := false
	data, err = json.Marshal(ViewChoice{ExplorerScrollbar: &off})
	if err != nil || !strings.Contains(string(data), `"explorerScrollbar":false`) {
		t.Fatalf("choice: %s, %v", data, err)
	}
	var back ViewChoice
	if err := json.Unmarshal(data, &back); err != nil || back.ExplorerScrollbar == nil || *back.ExplorerScrollbar {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
}

// The font of the terminal is only saved where it differs from the default, and
// a choice survives a round trip.
func TestViewChoiceFont(t *testing.T) {
	data, err := json.Marshal(ViewChoice{})
	if err != nil || string(data) != "{}" {
		t.Fatalf("empty choice: %s, %v", data, err)
	}
	want := ViewChoice{FontFamily: "Fira Code", FontSize: 18, LineHeight: 1.2}
	data, err = json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`"fontFamily":"Fira Code"`, `"fontSize":18`, `"lineHeight":1.2`} {
		if !strings.Contains(string(data), part) {
			t.Errorf("%s is missing in %s", part, data)
		}
	}
	var back ViewChoice
	if err := json.Unmarshal(data, &back); err != nil || back != want {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
}
