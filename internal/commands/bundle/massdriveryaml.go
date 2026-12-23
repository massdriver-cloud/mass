package bundle

import (
	"errors"
	"os"
	"slices"
	"strings"

	yaml3 "gopkg.in/yaml.v3"
)

type massdriverYAML struct {
	path    string
	lines   []string
	root    *yaml3.Node
	splices []yamlSplice
}

type yamlSplice struct {
	first, last int
	text        string
}

func readMassdriverYAML(path string) (*massdriverYAML, error) {
	// Edits rewrite only the lines of the values they change, because
	// re-encoding the whole document with yaml.v3 drops blank lines and
	// re-indents everything else.
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc yaml3.Node
	if err := yaml3.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml3.MappingNode {
		return nil, errors.New("massdriver.yaml is not a mapping")
	}
	return &massdriverYAML{
		path:  path,
		lines: strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n"),
		root:  doc.Content[0],
	}, nil
}

func (m *massdriverYAML) set(key, old, value *yaml3.Node) error {
	text, err := encodePair(key, value)
	if err != nil {
		return err
	}
	last := len(m.lines)
	if next := firstLineAfter(m.root, lastLine(old)); next > 0 {
		last = next - 1
	}
	// Comment lines after the old value at or left of key belong to whatever
	// follows, so they stay where they are.
	for last > key.Line && outsideBlock(m.lines[last-1], key.Column) {
		last--
	}
	m.splices = append(m.splices, yamlSplice{key.Line, last, text})
	return nil
}

func (m *massdriverYAML) add(key string, value *yaml3.Node) error {
	text, err := encodePair(&yaml3.Node{Kind: yaml3.ScalarNode, Value: key, Column: 1}, value)
	if err != nil {
		return err
	}
	m.splices = append(m.splices, yamlSplice{len(m.lines) + 1, len(m.lines), text})
	return nil
}

func (m *massdriverYAML) write(perm os.FileMode) error {
	lines := m.lines
	slices.SortFunc(m.splices, func(a, b yamlSplice) int { return b.first - a.first })
	for _, sp := range m.splices {
		lines = slices.Concat(lines[:sp.first-1], strings.Split(sp.text, "\n"), lines[sp.last:])
	}
	return os.WriteFile(m.path, []byte(strings.Join(lines, "\n")+"\n"), perm)
}

func encodePair(key, value *yaml3.Node) (string, error) {
	pair := &yaml3.Node{Kind: yaml3.MappingNode, Content: []*yaml3.Node{
		{Kind: yaml3.ScalarNode, Value: key.Value, Style: key.Style, LineComment: key.LineComment},
		value,
	}}
	var buf strings.Builder
	enc := yaml3.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(pair); err != nil {
		return "", err
	}
	indent := strings.Repeat(" ", max(key.Column-1, 0))
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = indent + l
		}
	}
	return strings.Join(lines, "\n"), nil
}

func mappingPair(m *yaml3.Node, key string) (*yaml3.Node, *yaml3.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i], m.Content[i+1]
		}
	}
	return nil, nil
}

func lastLine(n *yaml3.Node) int {
	last := n.Line
	if n.Kind == yaml3.ScalarNode && (n.Style&(yaml3.LiteralStyle|yaml3.FoldedStyle)) != 0 {
		last += strings.Count(strings.TrimSuffix(n.Value, "\n"), "\n") + 1
	}
	for _, c := range n.Content {
		last = max(last, lastLine(c))
	}
	return last
}

func firstLineAfter(n *yaml3.Node, line int) int {
	first := 0
	if n.Line > line {
		first = n.Line
	}
	for _, c := range n.Content {
		if l := firstLineAfter(c, line); l > 0 && (first == 0 || l < first) {
			first = l
		}
	}
	return first
}

func outsideBlock(line string, keyColumn int) bool {
	trimmed := strings.TrimLeft(line, " ")
	return trimmed == "" || (strings.HasPrefix(trimmed, "#") && len(line)-len(trimmed) < keyColumn)
}
