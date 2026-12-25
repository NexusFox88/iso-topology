package motion

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type SceneEdit struct {
	Action string `json:"action"`
	Title  string `json:"title,omitempty"`
}

// EditScene keeps YAML comments attached to their nodes and JSON documents
// in JSON syntax. The returned ID is the selection after the operation.
func EditScene(source []byte, id string, edit SceneEdit) ([]byte, string, error) {
	score, err := Parse(source)
	if err != nil {
		return nil, id, err
	}
	index := slices.IndexFunc(score.Scenes, func(s Scene) bool { return s.ID == id })
	if index < 0 {
		return nil, id, fmt.Errorf("choose a scene")
	}
	var root yaml.Node
	if err := yaml.Unmarshal(source, &root); err != nil {
		return nil, id, err
	}
	scenes := field(root.Content[0], "scenes")
	current := scenes.Content[index]
	switch edit.Action {
	case "copy":
		var copyRoot yaml.Node
		if err := yaml.Unmarshal(source, &copyRoot); err != nil {
			return nil, id, err
		}
		clone := field(copyRoot.Content[0], "scenes").Content[index]
		for i := 2; ; i++ {
			key := fmt.Sprintf("%.40s-%d", id, i)
			if named(scenes, key) == nil {
				id = key
				break
			}
		}
		field(clone, "id").SetString(id)
		field(clone, "title").SetString(strings.TrimSpace(edit.Title))
		scenes.Content = slices.Insert(scenes.Content, index+1, clone)
	case "rename":
		field(current, "title").SetString(strings.TrimSpace(edit.Title))
	case "earlier", "later":
		other := index - 1
		if edit.Action == "later" {
			other = index + 1
		}
		if other < 0 || other >= len(scenes.Content) {
			return nil, id, fmt.Errorf("scene already at the boundary")
		}
		scenes.Content[index], scenes.Content[other] = scenes.Content[other], current
	default:
		return nil, id, fmt.Errorf("unknown scene operation")
	}
	var data []byte
	if json.Valid(source) {
		var doc Score
		if err = root.Decode(&doc); err == nil {
			data, err = json.MarshalIndent(doc, "", "  ")
		}
	} else {
		var buffer bytes.Buffer
		enc := yaml.NewEncoder(&buffer)
		enc.SetIndent(2)
		if err = enc.Encode(&root); err == nil {
			err = enc.Close()
		}
		data = buffer.Bytes()
		if bytes.Contains(source, []byte("\r\n")) {
			data = bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n"))
		}
	}
	if err != nil {
		return nil, id, err
	}
	if _, err = Parse(data); err != nil {
		return nil, id, err
	}
	return data, id, nil
}
