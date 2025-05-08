//go:build linux

package screenshot

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

func captureScreenshotSway() (*ScreenshotHolder, error) {
	geom, error := extractFocusedWindowGeometrySway()

	if error != nil {
		return nil, error
	}

	if geom == nil {
		return nil, nil
	}

	return geom.captureScreenshotGrim()
}

func extractFocusedWindowGeometrySway() (*GrimRect, error) {
	cmd := exec.Command("swaymsg", "-t", "get_tree", "-r")
	tree, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get sway tree: %v", err)
	}
	type Node struct {
		Focused bool `json:"focused"`
		Rect    struct {
			X      uint16 `json:"x"`
			Y      uint16 `json:"y"`
			Width  uint16 `json:"width"`
			Height uint16 `json:"height"`
		} `json:"rect"`
		Nodes         []Node `json:"nodes"`
		FloatingNodes []Node `json:"floating_nodes"`
	}

	var root Node
	if err := json.Unmarshal(tree, &root); err != nil {
		return nil, fmt.Errorf("failed to unmarshal sway tree: %v", err)
	}

	var findFocusedWindow func(Node) *GrimRect

	findFocusedWindow = func(node Node) *GrimRect {
		if node.Focused {
			return newGrimRect(node.Rect.Width, node.Rect.Height, node.Rect.X, node.Rect.Y)
		}

		for _, n := range node.Nodes {
			if result := findFocusedWindow(n); result != nil {
				return result
			}
		}

		for _, n := range node.FloatingNodes {
			if result := findFocusedWindow(n); result != nil {
				return result
			}
		}

		return nil
	}

	return findFocusedWindow(root), nil
}
