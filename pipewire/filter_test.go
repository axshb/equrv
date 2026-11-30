package pipewire

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFilterConfig(t *testing.T) {
	args, err := filterConfig([10]float64{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(args), &decoded); err != nil {
		t.Fatal(err)
	}
	graph := decoded["filter.graph"].(map[string]any)
	if len(graph["nodes"].([]any)) != 11 || len(graph["links"].([]any)) != 10 {
		t.Fatal("incomplete graph")
	}
	if !strings.Contains(args, `"filter.smart":true`) || !strings.Contains(args, `"channelmix.lock-volumes":true`) {
		t.Fatal("not set up as a volume-neutral smart filter")
	}
}
