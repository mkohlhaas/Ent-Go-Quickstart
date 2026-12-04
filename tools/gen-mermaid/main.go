// Package main generates Mermaid ER diagrams from ent YAML schema files.
//
// It reads schemas/*.yaml and writes a Mermaid entity-relationship diagram
// to stdout. To use:
//
//	go run ./tools/gen-mermaid > docs/mermaid/entity-relationship.mmd
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type Edge struct {
	Name       string `yaml:"name"`
	Type       string `yaml:"type"` // "To" or "From"
	Ref        string `yaml:"ref"`
	InverseRef string `yaml:"inverse_ref,omitempty"`
	Unique     bool   `yaml:"unique,omitempty"`
}

type Field struct {
	Name       string      `yaml:"name"`
	Type       string      `yaml:"type"`
	Default    string      `yaml:"default,omitempty"`
	Validators []Validator `yaml:"validators,omitempty"`
}

type Validator struct {
	Kind  string `yaml:"kind,omitempty"`
	Match string `yaml:"match,omitempty"`
}

func (v *Validator) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		v.Kind = value.Value
		return nil
	}
	var raw struct {
		Kind  string `yaml:"kind"`
		Match string `yaml:"match"`
	}
	if err := value.Decode(&raw); err != nil {
		return err
	}
	v.Kind = raw.Kind
	v.Match = raw.Match
	return nil
}

type Schema struct {
	Entity string  `yaml:"entity"`
	Fields []Field `yaml:"fields"`
	Edges  []Edge  `yaml:"edges"`
}

func main() {
	entries, err := os.ReadDir("schemas")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed reading schemas dir: %v\n", err)
		os.Exit(1)
	}

	var schemas []Schema
	names := []string{}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}

		path := filepath.Join("schemas", entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed reading %s: %v\n", path, err)
			os.Exit(1)
		}

		var s Schema
		if err := yaml.Unmarshal(data, &s); err != nil {
			fmt.Fprintf(os.Stderr, "failed parsing %s: %v\n", path, err)
			os.Exit(1)
		}

		schemas = append(schemas, s)
		names = append(names, s.Entity)
	}

	sort.Strings(names)

	// Build entity lookup by name
	byName := make(map[string]Schema)
	for _, s := range schemas {
		byName[s.Entity] = s
	}

	fmt.Println("erDiagram")

	// Print relationships
	for _, name := range names {
		s := byName[name]
		for _, e := range s.Edges {
			target := byName[e.Ref]
			if target.Entity == "" {
				fmt.Fprintf(os.Stderr, "warning: entity %q referenced by %q.%q not found\n", e.Ref, s.Entity, e.Name)
				continue
			}

			switch e.Type {
			case "To":
				// s.To(e.Ref) means s has many target entities
				// Cardinality: source ||--o{ target (one-to-many)
				fmt.Printf("    %s ||--o{ %s : \"%s\"\n", s.Entity, e.Ref, e.Name)
			case "From":
				// s.From(e.Ref) means target has many s entities (inverse)
				// If unique, s has exactly one target (many-to-one)
				if e.Unique {
					fmt.Printf("    %s }o--|| %s : \"%s\"\n", s.Entity, e.Ref, e.Name)
				} else {
					fmt.Printf("    %s }o--o{ %s : \"%s\"\n", s.Entity, e.Ref, e.Name)
				}
			}
		}
	}

	fmt.Println()

	// Print entity definitions with fields
	for _, name := range names {
		s := byName[name]
		fmt.Printf("%s {\n", s.Entity)
		for _, f := range s.Fields {
			line := fmt.Sprintf("        %s %s", f.Name, f.Type)
			if f.Default != "" {
				line += fmt.Sprintf(" \"default=%s\"", f.Default)
			}
			for _, v := range f.Validators {
				switch v.Kind {
				case "positive":
					line += " \"positive\""
				case "match":
					line += fmt.Sprintf(" \"match=%s\"", v.Match)
				}
			}
			fmt.Println(line)
		}
		fmt.Println("}")
	}
}
