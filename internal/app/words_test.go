package app

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/cplieger/web-terminal-engine/terminalapp"
)

// Each fault has a sentence on the page, and each sentence a fault.
func TestThePageHasASentenceForEachFault(t *testing.T) {
	var words struct {
		Conditions map[string]string `json:"conditions"`
	}
	file, err := os.ReadFile("../../web/words/en.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(file, &words); err != nil {
		t.Fatal(err)
	}
	for _, name := range terminalapp.Codes(nil).Names() {
		if words.Conditions[name] == "" {
			t.Errorf("the page has no sentence for %s", name)
		}
		delete(words.Conditions, name)
	}
	for name := range words.Conditions {
		t.Errorf("nothing says %s", name)
	}
}
