// The Job Hunt connector for Claude: the small program the Claude app starts
// so that Claude can use the Job Hunt running on this computer. It has no
// window, keeps nothing and opens none of the data. See internal/connector.
package main

import (
	"flag"
	"os"
	"path/filepath"

	"jobhunt/internal/connector"
)

var version = "preview"

func main() {
	port := flag.Int("port", 47700, "port Job Hunt answers on")
	remove := flag.Bool("remove", false, "take Job Hunt out of the Claude app's settings, then leave (the uninstaller uses it)")
	flag.Parse()
	if *remove {
		if me, err := os.Executable(); err == nil {
			c := connector.ClaudeApp{Config: connector.FindConfig(), Command: filepath.Clean(me)}
			if c.Set(false) != nil {
				os.Exit(1)
			}
		}
		return
	}
	if connector.Serve(os.Stdin, os.Stdout, version, connector.Ask(*port)) != nil {
		os.Exit(1)
	}
}
