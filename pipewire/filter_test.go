package pipewire

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFilterConfig(t *testing.T) {
	args, err := filterConfig(`output "with quotes"`, [10]float64{}, 1)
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
	if !strings.Contains(args, `"node.dont-fallback":true`) {
		t.Fatal("missing loop-prevention routing constraint")
	}
}
