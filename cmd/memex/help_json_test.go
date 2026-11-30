package main

import (
	"encoding/json"
	"testing"
)

// TestHelpJSONRequiredUnlessFrom pins SPEC §16.7: capture's --title, --summary and --body are
// "unless --from" in help --json; every other option is true or false.
func TestHelpJSONRequiredUnlessFrom(t *testing.T) {
	out, _, code := invoke("help", "--json")
	if code != 0 {
		t.Fatalf("help --json exit %d", code)
	}
	var doc struct {
		Commands []struct {
			Name    string
			Options []struct {
				Name     string
				Required any
			}
		}
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	conditional := 0
	for _, c := range doc.Commands {
		for _, o := range c.Options {
			s, isString := o.Required.(string)
			if c.Name == "capture" && (o.Name == "--title" || o.Name == "--summary" || o.Name == "--body") {
				conditional++
				if s != "unless --from" {
					t.Errorf("capture %s required = %#v, want \"unless --from\"", o.Name, o.Required)
				}
				continue
			}
			if _, isBool := o.Required.(bool); isString || !isBool {
				t.Errorf("%s %s required = %#v, want a boolean", c.Name, o.Name, o.Required)
			}
		}
	}
	if conditional != 3 {
		t.Errorf("found %d of capture's three conditional options", conditional)
	}
}
