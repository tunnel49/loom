// Package definition reads a step's sandbox definition (docs/sandbox.md).
package definition

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Definition is a step's sandbox definition.
type Definition struct {
	Permissions struct {
		Readable []string `yaml:"readable"`
		Writable []string `yaml:"writable"`
	} `yaml:"permissions"`
	Policy struct {
		Allow []string `yaml:"allow"`
	} `yaml:"policy"`
}

// Parse reads a definition and rejects it if it is malformed.
func Parse(data []byte) (Definition, error) {
	var d Definition
	if err := yaml.Unmarshal(data, &d); err != nil {
		return Definition{}, fmt.Errorf("sandbox definition: %w", err)
	}
	lists := []struct {
		name     string
		patterns []string
	}{
		{"permissions.readable", d.Permissions.Readable},
		{"permissions.writable", d.Permissions.Writable},
		{"policy.allow", d.Policy.Allow},
	}
	for _, l := range lists {
		for _, p := range l.patterns {
			if err := checkPattern(p); err != nil {
				return Definition{}, fmt.Errorf("sandbox definition: %s: pattern %q %s", l.name, p, err)
			}
		}
	}
	return d, nil
}

// checkPattern holds a pattern to repository paths in .gitignore form: relative to the
// repository root, with no "..", no empty segment, no ":" and no ",".
func checkPattern(p string) error {
	if strings.ContainsAny(p, ":,") {
		return fmt.Errorf("holds %q or %q", ":", ",")
	}
	path := strings.TrimPrefix(p, "!")
	if path == "/" {
		return nil
	}
	path = strings.TrimSuffix(strings.TrimPrefix(path, "/"), "/")
	for _, seg := range strings.Split(path, "/") {
		switch seg {
		case "":
			return fmt.Errorf("has an empty segment")
		case "..":
			return fmt.Errorf("has a %q segment", "..")
		}
	}
	return nil
}
