//go:build !windows

package main

// Only Windows has Job Hunt's own window; elsewhere the pages open in a browser.
var (
	otherLink func(page string) string
	otherDir  string
)

func startWindow(link func(page string) string, dir string) { otherLink, otherDir = link, dir }
func showWindow(page string)                                { openWindow(otherLink(page), otherDir) }
func windowOpen() bool                                      { return false }
func closeWindow()                                          {}
func appLink(link string) string                            { return link }
func sayInBox(string)                                       {}
