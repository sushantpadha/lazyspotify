package settings

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// node edits a config.yml mapping in place, so comments and key order of
// everything we don't touch survive.
type node struct{ m *yaml.Node }

func (n *node) find(path []string) *yaml.Node {
	cur := n.m
	for _, k := range path {
		cur = child(cur, k)
		if cur == nil {
			return nil
		}
	}
	return cur
}

func child(m *yaml.Node, key string) *yaml.Node {
	if m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func (n *node) has(key string) bool { return n.find(strings.Split(key, ".")) != nil }

// set writes v at the dotted key, creating missing parent maps.
func (n *node) set(key string, v any) {
	path := strings.Split(key, ".")
	cur := n.m
	for _, k := range path[:len(path)-1] {
		next := child(cur, k)
		if next == nil || next.Kind != yaml.MappingNode {
			next = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			put(cur, k, next)
		}
		cur = next
	}
	val := scalar(v)
	if old := child(cur, path[len(path)-1]); old != nil && old.Kind == yaml.ScalarNode {
		old.Tag, old.Value, old.Style = val.Tag, val.Value, 0 // keeps the comments on the node
		return
	}
	put(cur, path[len(path)-1], val)
}

func put(m *yaml.Node, key string, val *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = val
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, val)
}

func scalar(v any) *yaml.Node {
	switch v := v.(type) {
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(v)}
	case int:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(v)}
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v.(string)}
}

// remove deletes the dotted key, and parent maps it leaves empty.
func (n *node) remove(key string) {
	removeIn(n.m, strings.Split(key, "."))
}

func removeIn(m *yaml.Node, path []string) {
	if m.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value != path[0] {
			continue
		}
		if len(path) > 1 {
			removeIn(m.Content[i+1], path[1:])
			if sub := m.Content[i+1]; sub.Kind != yaml.MappingNode || len(sub.Content) > 0 {
				return
			}
		}
		m.Content = append(m.Content[:i], m.Content[i+2:]...)
		return
	}
}

// editFile parses path (a missing or empty file is an empty map), applies fn
// and writes the result back atomically.
func editFile(path string, fn func(*node)) error {
	root, doc, err := parseFile(path)
	if err != nil {
		return err
	}
	fn(root)
	return writeDoc(path, doc)
}

func parseFile(path string) (*node, *yaml.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil, errors.New("config.yml is not a map; not touching it")
	}
	return &node{doc.Content[0]}, &doc, nil
}

func writeDoc(path string, doc *yaml.Node) error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
