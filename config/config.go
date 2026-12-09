package config

import (
	"fmt"
	"os"
	"unicode"

	"gopkg.in/yaml.v3"
)

// ValidateKeyword reports whether kw is safe to save as a keyword. Keywords
// are offered by shell tab completion, which inserts them into the command
// line as typed text, so they are limited to letters, digits and _ . - +
// and may not start with '-' (it would read as an option).
func ValidateKeyword(kw string) error {
	if kw == "" {
		return fmt.Errorf("invalid keyword: it is empty")
	}
	if kw[0] == '-' {
		return fmt.Errorf("invalid keyword %q: it may not start with '-'", kw)
	}
	for _, r := range kw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' || r == '-' || r == '+' {
			continue
		}
		return fmt.Errorf("invalid keyword %q: use only letters, digits and _ . - +", kw)
	}
	return nil
}

type Config struct {
	ConfigFile string
	// Paths holds the saved bookmarks from ConfigFile.
	Paths map[string]string
	// Learned holds entries learned from shell history, or nil when learning
	// has never been enabled (no learned file exists).
	Learned *Learned
}

func (c *Config) readConfig() error {
	c.Paths = make(map[string]string)

	if _, err := os.Stat(c.ConfigFile); err == nil {
		content, err := os.ReadFile(c.ConfigFile)
		if err != nil {
			return err
		}
		err = yaml.Unmarshal(content, &c.Paths)
		if err != nil {
			return err
		}
	}

	learned, err := ReadLearned(LearnedFilename(c.ConfigFile))
	if err != nil {
		return err
	}
	c.Learned = learned
	return nil
}

func (c *Config) WriteConfig() error {
	content, err := yaml.Marshal(&(c.Paths))
	if err != nil {
		return err
	}
	if err := os.WriteFile(c.ConfigFile, content, 0600); err != nil {
		return err
	}
	// WriteFile applies 0600 only when it creates the file; tighten a
	// .curdrc that an older version or a hand edit left readable by others.
	return os.Chmod(c.ConfigFile, 0600)
}

// Lookup resolves keyword to a path. Saved bookmarks win over learned
// entries. learned reports whether the result came from the learned set.
func (c *Config) Lookup(keyword string) (path string, learned bool, ok bool) {
	if p, found := c.Paths[keyword]; found {
		return p, false, true
	}
	if c.Learned != nil {
		if p, found := c.Learned.Entries[keyword]; found {
			return p, true, true
		}
	}
	return "", false, false
}

// AllPaths returns saved and learned entries merged, saved winning on
// keyword collisions.
func (c *Config) AllPaths() map[string]string {
	all := make(map[string]string, len(c.Paths))
	if c.Learned != nil {
		for k, v := range c.Learned.Entries {
			all[k] = v
		}
	}
	for k, v := range c.Paths {
		all[k] = v
	}
	return all
}

func NewConfig(filename string) (*Config, error) {
	c := Config{ConfigFile: filename}
	if err := c.readConfig(); err != nil {
		return nil, err
	}
	return &c, nil
}
