// Package config loads ctxsentinel.yaml, which maps path patterns to
// architectural layers. Layer-aware rules (handler to service, service to
// repository, repository to database) can only report when the project tells
// ctxsentinel where its layers live; without a config file every file resolves
// to LayerUnknown and those rules stay silent.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// FileName is the config file ctxsentinel looks for.
const FileName = "ctxsentinel.yaml"

// Layer is an architectural layer a file can belong to.
type Layer string

const (
	LayerUnknown    Layer = ""
	LayerHandler    Layer = "handler"
	LayerService    Layer = "service"
	LayerRepository Layer = "repository"
)

// knownLayers is the set of layer names a config file may declare.
var knownLayers = []Layer{LayerHandler, LayerService, LayerRepository}

// Config is the parsed contents of ctxsentinel.yaml.
type Config struct {
	// Layers maps a layer name to the path patterns belonging to it. Patterns
	// are slash-separated and support "**" to match across directories, e.g.
	// "internal/service/**".
	Layers map[Layer][]string `yaml:"layers"`

	// dir is the directory the config was loaded from; relative patterns are
	// resolved against it.
	dir string
}

// absPath resolves a directory to an absolute path. It is a variable so tests
// can exercise the failure path, which otherwise only happens when the
// process has lost its working directory.
var absPath = filepath.Abs

// Load reads ctxsentinel.yaml from dir or any ancestor of dir. A missing file
// is not an error: it yields an empty Config in which every file resolves to
// LayerUnknown.
func Load(dir string) (*Config, error) {
	abs, err := absPath(dir)
	if err != nil {
		return nil, err
	}
	for {
		path := filepath.Join(abs, FileName)
		data, err := os.ReadFile(path)
		switch {
		case err == nil:
			return parse(data, abs)
		case !errors.Is(err, fs.ErrNotExist):
			return nil, fmt.Errorf("reading %s: %w", path, err)
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return &Config{}, nil
		}
		abs = parent
	}
}

// parse decodes data as a config rooted at dir.
func parse(data []byte, dir string) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", FileName, err)
	}
	for layer := range cfg.Layers {
		if !isKnownLayer(layer) {
			return nil, fmt.Errorf("%s: unknown layer %q, want one of %v", FileName, layer, knownLayers)
		}
	}
	cfg.dir = dir
	return &cfg, nil
}

func isKnownLayer(l Layer) bool {
	for _, known := range knownLayers {
		if l == known {
			return true
		}
	}
	return false
}

// Configured reports whether any layer patterns were declared. Layer-aware
// rules should report nothing when this is false.
func (c *Config) Configured() bool {
	return c != nil && len(c.Layers) > 0
}

// LayerOf resolves the layer a file belongs to, or LayerUnknown when no
// pattern matches. Layers are checked in a fixed order so a file matching two
// patterns always resolves the same way.
func (c *Config) LayerOf(filename string) Layer {
	if !c.Configured() {
		return LayerUnknown
	}
	rel := c.relative(filename)
	for _, layer := range knownLayers {
		for _, pattern := range c.Layers[layer] {
			if matchPattern(pattern, rel) {
				return layer
			}
		}
	}
	return LayerUnknown
}

// relative expresses filename relative to the config directory, using forward
// slashes. Paths outside the config directory are returned as-is so absolute
// patterns still have something to match against.
func (c *Config) relative(filename string) string {
	path := filepath.ToSlash(filename)
	if c.dir == "" {
		return path
	}
	rel, err := filepath.Rel(c.dir, filename)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path
	}
	return filepath.ToSlash(rel)
}

// matchPattern reports whether path matches pattern. It extends
// path.Match with "**", which matches any number of path segments.
func matchPattern(pattern, path string) bool {
	pattern = strings.Trim(filepath.ToSlash(pattern), "/")
	path = strings.Trim(path, "/")

	patternParts := strings.Split(pattern, "/")
	pathParts := strings.Split(path, "/")
	return matchParts(patternParts, pathParts)
}

// matchParts matches segment lists, treating "**" as zero or more segments.
func matchParts(pattern, path []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			// Trailing "**" matches everything that remains.
			if len(pattern) == 1 {
				return true
			}
			for i := range len(path) + 1 {
				if matchParts(pattern[1:], path[i:]) {
					return true
				}
			}
			return false
		}
		if len(path) == 0 {
			return false
		}
		ok, err := filepath.Match(pattern[0], path[0])
		if err != nil || !ok {
			return false
		}
		pattern, path = pattern[1:], path[1:]
	}
	return len(path) == 0
}
