package bundle //nolint:testpackage // exercises the unexported massdriver.yaml splice helper

import (
	"os"
	"path/filepath"
	"testing"

	yaml3 "gopkg.in/yaml.v3"
)

func TestMassdriverYAMLSet(t *testing.T) {
	replacement := &yaml3.Node{Kind: yaml3.MappingNode, Content: []*yaml3.Node{
		{Kind: yaml3.ScalarNode, Value: "new"},
		{Kind: yaml3.ScalarNode, Value: "1", Tag: "!!int"},
	}}
	tests := []struct {
		name string
		in   string
		path []string
		want string
	}{
		{
			name: "top-level key keeps surrounding comments and blank lines",
			in:   "# head\nname: x\n\n# params\nparams: # inline\n  old:\n    a: 1\n\n# next\nui: {}\n",
			path: []string{"params"},
			want: "# head\nname: x\n\n# params\nparams: # inline\n  new: 1\n\n# next\nui: {}\n",
		},
		{
			name: "last key in the file",
			in:   "name: x\nparams:\n  old: 1\n",
			path: []string{"params"},
			want: "name: x\nparams:\n  new: 1\n",
		},
		{
			name: "multi-line plain scalar is fully replaced",
			in:   "params:\n  old: a plain scalar\n    over two lines\nui: {}\n",
			path: []string{"params"},
			want: "params:\n  new: 1\nui: {}\n",
		},
		{
			name: "block scalar is fully replaced",
			in:   "params:\n  old: |\n    one\n    two\n\nui: {}\n",
			path: []string{"params"},
			want: "params:\n  new: 1\n\nui: {}\n",
		},
		{
			name: "nested key keeps its indentation and siblings",
			in:   "ui:\n  ui:order:\n    - a\n  a:\n    ui:help: hi\n",
			path: []string{"ui", "ui:order"},
			want: "ui:\n  ui:order:\n    new: 1\n  a:\n    ui:help: hi\n",
		},
		{
			name: "flow value on one line",
			in:   "params: {}\nui: {}\n",
			path: []string{"params"},
			want: "params:\n  new: 1\nui: {}\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "massdriver.yaml")
			if err := os.WriteFile(p, []byte(tt.in), 0600); err != nil {
				t.Fatal(err)
			}
			md, err := readMassdriverYAML(p)
			if err != nil {
				t.Fatal(err)
			}
			var key, value *yaml3.Node
			parent := md.root
			for _, k := range tt.path {
				key, value = mappingPair(parent, k)
				parent = value
			}
			if err := md.set(key, value, replacement); err != nil {
				t.Fatal(err)
			}
			if err := md.write(0600); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(p)
			if string(got) != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestMassdriverYAMLAdd(t *testing.T) {
	p := filepath.Join(t.TempDir(), "massdriver.yaml")
	if err := os.WriteFile(p, []byte("# bundle\nname: x\n"), 0600); err != nil {
		t.Fatal(err)
	}
	md, err := readMassdriverYAML(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := md.add("params", &yaml3.Node{Kind: yaml3.MappingNode, Content: []*yaml3.Node{{Kind: yaml3.ScalarNode, Value: "a"}, {Kind: yaml3.ScalarNode, Value: "b"}}}); err != nil {
		t.Fatal(err)
	}
	if err := md.write(0600); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if want := "# bundle\nname: x\nparams:\n  a: b\n"; string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
