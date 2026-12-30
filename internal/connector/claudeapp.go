package connector

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The Claude app keeps the programs it starts in one settings file, under
// "mcpServers". Job Hunt changes its own entry there and nothing else, and
// only when the person asks.

const (
	entryName = "job-hunt"
	// Program is the small program the Claude app starts.
	Program    = "JobHuntConnector.exe"
	configName = "claude_desktop_config.json"
)

// ClaudeApp is the Claude app's settings file, and the program to put in it.
type ClaudeApp struct {
	Config  string   // the settings file; "" when the Claude app isn't on this computer
	Command string   // the connector's full path; "" when this copy of Job Hunt has none
	Args    []string // what it is started with
}

// State is how things stand, for the settings page.
type State struct {
	Can   bool `json:"can"`   // there is a Claude app and a connector to give it
	On    bool `json:"on"`    // the Claude app starts this Job Hunt's connector
	Other bool `json:"other"` // the entry is there but starts another program, such as Job Hunt Classic
}

// FindConfig returns the Claude app's settings file, or "". The app has kept
// it in three places; the one written last is the one in use.
func FindConfig() string {
	var dirs []string
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		a, _ := filepath.Glob(filepath.Join(local, "Claude-Data", "claude_*"))
		b, _ := filepath.Glob(filepath.Join(local, "Packages", "Claude_*", "LocalCache", "Roaming", "Claude"))
		dirs = append(a, b...)
	}
	if roaming := os.Getenv("APPDATA"); roaming != "" {
		dirs = append(dirs, filepath.Join(roaming, "Claude"))
	}
	return pick(dirs)
}

func pick(dirs []string) string {
	best, first := "", ""
	var when int64
	for _, d := range dirs {
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			continue
		}
		f := filepath.Join(d, configName)
		if first == "" {
			first = f
		}
		if st, err := os.Stat(f); err == nil && (best == "" || st.ModTime().UnixNano() > when) {
			best, when = f, st.ModTime().UnixNano()
		}
	}
	if best != "" {
		return best
	}
	return first
}

type entry struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// State reads how the Claude app is set up now.
func (c ClaudeApp) State() State {
	s := State{Can: c.Config != "" && c.Command != ""}
	if c.Config == "" {
		return s
	}
	_, servers, err := c.read()
	if err != nil {
		return s
	}
	raw, there := servers[entryName]
	if !there {
		return s
	}
	var e entry
	json.Unmarshal(raw, &e)
	s.On = c.Command != "" && strings.EqualFold(filepath.Clean(e.Command), filepath.Clean(c.Command))
	s.Other = !s.On
	return s
}

func (c ClaudeApp) read() (all, servers map[string]json.RawMessage, err error) {
	all, servers = map[string]json.RawMessage{}, map[string]json.RawMessage{}
	b, err := os.ReadFile(c.Config)
	if errors.Is(err, os.ErrNotExist) {
		return all, servers, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("the Claude app's settings couldn't be read: %w", err)
	}
	b = bytes.TrimSpace(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))
	if len(b) == 0 {
		return all, servers, nil
	}
	if json.Unmarshal(b, &all) != nil || all == nil {
		return nil, nil, errors.New("the Claude app's settings file isn't in the form Job Hunt knows, so it was left alone")
	}
	if raw, ok := all["mcpServers"]; ok {
		if json.Unmarshal(raw, &servers) != nil {
			return nil, nil, errors.New("the Claude app's list of connectors isn't in the form Job Hunt knows, so it was left alone")
		}
		if servers == nil {
			servers = map[string]json.RawMessage{}
		}
	}
	return all, servers, nil
}

// Set adds this Job Hunt to the Claude app, in the place of any other
// program under the same name, or takes it out. Taking it out leaves another
// program's entry alone.
func (c ClaudeApp) Set(on bool) error {
	if c.Config == "" {
		return errors.New("the Claude app isn't on this computer")
	}
	if on && c.Command == "" {
		return errors.New("this copy of Job Hunt came without its connector: install it again from the newest release")
	}
	now := c.State()
	if on == now.On && !(on && now.Other) {
		return nil
	}
	all, servers, err := c.read()
	if err != nil {
		return err
	}
	if on {
		args := c.Args
		if args == nil {
			args = []string{}
		}
		servers[entryName], _ = json.Marshal(entry{c.Command, args})
	} else {
		delete(servers, entryName)
	}
	if all["mcpServers"], err = plainJSON(servers); err != nil {
		return err
	}
	out, err := plainJSON(all)
	if err != nil {
		return err
	}
	was, err := os.ReadFile(c.Config)
	if err == nil {
		if err := os.WriteFile(c.Config+".before-job-hunt", was, 0o600); err != nil {
			return fmt.Errorf("a copy of the Claude app's settings couldn't be kept, so they weren't changed: %w", err)
		}
	}
	// Written beside it and moved into place, so it is never half there.
	tmp := c.Config + ".job-hunt-new"
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return fmt.Errorf("the Claude app's settings couldn't be changed: %w", err)
	}
	if err := os.Rename(tmp, c.Config); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("the Claude app's settings couldn't be changed: %w", err)
	}
	return nil
}

func plainJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	err := e.Encode(v)
	return bytes.TrimSpace(b.Bytes()), err
}
