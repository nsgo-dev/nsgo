package main

import (
	"fmt"
	"os"
)

// Keep the full usage and its exit status for scripts and redirected streams.
func interactiveWelcome() bool {
	stdout, err := os.Stdout.Stat()
	return err == nil && stdout.Mode()&os.ModeCharDevice != 0 && stdinIsTerminal() && terminalOf().tty && os.Getenv("TERM") != "dumb"
}

// welcome shows commands that work from the current directory, even before the first app exists.
func welcome(width int, version string, app bool) {
	const docs = "https://nsgo.dev/docs/"
	title := bold("NSGo")
	const column = 25 // Start of the title and command descriptions.
	if width > 0 && width < 20 {
		emit(bold("NSGo"))
		emit(cyan("nsgo help"))
		return
	}
	titleWidth := len("NSGo")
	if version != "" && len(margin)+titleWidth+1+runeWidth(version) <= width {
		titleWidth += 1 + runeWidth(version)
		title += " " + dim(version)
	}
	wide := width >= column+max(titleWidth, len("List commands and extensions"))
	emit("")
	if wide {
		// The Gallery's speed lines and slanted ring, in half blocks.
		line(paint("38;5;81", "          ▄████████▄"))
		line(paint("38;5;75", "    ▀▀▀▀ ███▀    ▀███") + "  " + title)
		line(paint("38;5;39", " ▀▀▀▀▀▀ ███      ███") + "   Native UI for Go")
		line(paint("38;5;33", "   ▀▀▀▀ ███▄    ▄███") + "   " + link(docs))
		line(paint("38;5;27", "         ▀████████▀"))
	} else {
		line(title)
		if width >= len(margin)+len(docs) {
			line(link(docs))
		}
	}

	command := func(cmd, description string) {
		if wide {
			line(margin + cyan(fmt.Sprintf("%-*s", column-2*len(margin), cmd)) + description)
		} else {
			line(margin + cyan(cmd))
		}
	}
	emit("")
	if app {
		line(bold("In this app"))
		command("nsgo dev", "Run with hot reload")
		command("nsgo test", "Run the tests")
		command("nsgo build", "Package the app")
	} else {
		line(bold("Get started"))
		command("nsgo init hello", "Create an app")
		command("nsgo dev hello", "Run with hot reload")
		command("nsgo build hello", "Package the app")
	}
	emit("")
	line(bold("Tools"))
	command("nsgo doctor", "Check your setup")
	command("nsgo help", "List commands and extensions")
	emit("")
}
