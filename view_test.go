package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// The mouse buttons are blocked unless the choice says otherwise, so an empty
// choice saves nothing, and the choice survives a round trip.
func TestViewChoiceMouseButtons(t *testing.T) {
	data, err := json.Marshal(ViewChoice{})
	if err != nil || string(data) != "{}" {
		t.Fatalf("empty choice: %s, %v", data, err)
	}
	data, err = json.Marshal(ViewChoice{MouseButtons: true})
	if err != nil || !strings.Contains(string(data), `"mouseButtons":true`) {
		t.Fatalf("choice: %s, %v", data, err)
	}
	var back ViewChoice
	if err := json.Unmarshal(data, &back); err != nil || !back.MouseButtons {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
}
