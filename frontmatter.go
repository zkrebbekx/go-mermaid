package mermaid

import "strings"

// frontmatter is what a leading YAML front-matter block says: the title,
// and the keys under config, flattened to dotted paths such as
// "treemap.valueFormat".
type frontmatter struct {
	title  string
	config map[string]string
}

// parseFrontmatter splits an optional leading YAML front-matter block
// (delimited by --- lines) from the diagram body. It reads the title and
// the scalar keys under config; it ignores other keys. It reads YAML
// mappings by indentation only: lists, flow style and multi-line values are
// out of scope. When no front-matter is present, fm is empty and body is
// the original source.
func parseFrontmatter(src string) (fm frontmatter, body string) {
	s := strings.TrimLeft(src, "\r\n")
	if !strings.HasPrefix(s, "---") {
		return fm, src
	}
	lines := strings.Split(s, "\n")
	if strings.TrimSpace(lines[0]) != "---" {
		return fm, src
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return readFrontmatter(lines[1:i]), strings.Join(lines[i+1:], "\n")
		}
	}
	// Unterminated front-matter: treat the whole thing as body.
	return fm, src
}

// yamlKey is a mapping key that holds nested keys, at its indentation.
type yamlKey struct {
	indent int
	name   string
}

// readFrontmatter reads the title and the config keys of a front-matter
// block.
func readFrontmatter(lines []string) frontmatter {
	fm := frontmatter{config: map[string]string{}}
	var path []yamlKey
	for _, line := range lines {
		text := strings.TrimRight(line, " \t\r")
		trimmed := strings.TrimLeft(text, " \t")
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(text) - len(trimmed)
		k, v, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), unquote(strings.TrimSpace(v))
		for len(path) > 0 && path[len(path)-1].indent >= indent {
			path = path[:len(path)-1]
		}
		if v == "" {
			path = append(path, yamlKey{indent: indent, name: k})
			continue
		}
		switch {
		case len(path) == 0 && k == "title":
			fm.title = v
		case len(path) > 0 && path[0].name == "config":
			names := make([]string, 0, len(path))
			for _, p := range path[1:] {
				names = append(names, p.name)
			}
			fm.config[strings.Join(append(names, k), ".")] = v
		}
	}
	return fm
}

// unquote strips one pair of matching single or double quotes.
func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}
