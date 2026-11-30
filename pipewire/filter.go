package pipewire

import (
	"encoding/json"
	"fmt"
	"math"
)

var Frequencies = [10]float64{31, 63, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}

type filterNode struct {
	Type    string             `json:"type"`
	Name    string             `json:"name"`
	Label   string             `json:"label"`
	Control map[string]float64 `json:"control"`
}

type filterLink struct {
	Output string `json:"output"`
	Input  string `json:"input"`
}

// filterConfig builds the filter-chain module arguments: a preamp followed by
// ten peaking filters in series. The graph is mono; PipeWire runs one copy per
// channel and both copies share the same controls.
func filterConfig(target string, gains [10]float64, preamp float64) (string, error) {
	nodes := []filterNode{{Type: "builtin", Name: "preamp", Label: "linear", Control: map[string]float64{"Mult": preamp, "Add": 0}}}
	links := []filterLink{}
	previous := "preamp"
	for i, freq := range Frequencies {
		name := fmt.Sprintf("band%d", i)
		// Q of sqrt(2) gives each band a width of one octave
		nodes = append(nodes, filterNode{Type: "builtin", Name: name, Label: "bq_peaking", Control: map[string]float64{"Freq": freq, "Q": math.Sqrt2, "Gain": gains[i]}})
		links = append(links, filterLink{Output: previous + ":Out", Input: name + ":In"})
		previous = name
	}

	config := map[string]any{
		"node.description": "EQurv",
		"media.name":       "EQurv",
		"audio.channels":   2,
		"audio.position":   []string{"FL", "FR"},
		"filter.graph":     map[string]any{"nodes": nodes, "links": links},
		// the sink applications play into
		"capture.props": map[string]any{
			"node.name":        "equrv.input",
			"node.description": "EQurv",
			"media.class":      "Audio/Sink",
			"node.virtual":     true,
			"priority.session": 0,
		},
		// the stream that plays the result into the hardware output
		"playback.props": map[string]any{
			"node.name":          "equrv.output",
			"node.passive":       true,
			"node.autoconnect":   true,
			"target.object":      target,
			"node.dont-fallback": true, // never fall back to the default, which may be EQurv itself
		},
	}
	b, err := json.Marshal(config)
	return string(b), err
}
