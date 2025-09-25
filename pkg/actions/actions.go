package actions

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Action represents an executable action for a button press
type Action interface {
	Execute() error
	GetLabel() string
}

// CommandAction executes a system command
type CommandAction struct {
	Label   string
	Command string
	Args    []string
}

func (a *CommandAction) Execute() error {
	// Handle GUI applications launched from sudo
	if os.Getenv("SUDO_USER") != "" {
		sudoUser := os.Getenv("SUDO_USER")
		args := []string{"-i", "-u", sudoUser}
		args = append(args, a.Command)
		args = append(args, a.Args...)
		cmd := exec.Command("sudo", args...)
		return cmd.Start()
	}
	
	cmd := exec.Command(a.Command, a.Args...)
	return cmd.Start()
}

func (a *CommandAction) GetLabel() string {
	return a.Label
}

// URLAction opens a URL in the default browser
type URLAction struct {
	Label string
	URL   string
}

func (a *URLAction) Execute() error {
	cmd := exec.Command("xdg-open", a.URL)
	return cmd.Start()
}

func (a *URLAction) GetLabel() string {
	return a.Label
}

// FolderAction opens a folder in the file manager
type FolderAction struct {
	Label string
	Path  string
}

func (a *FolderAction) Execute() error {
	// Expand ~ to home directory
	path := a.Path
	if strings.HasPrefix(path, "~/") {
		home := os.Getenv("HOME")
		if home == "" {
			return fmt.Errorf("HOME environment variable not set")
		}
		path = home + path[1:]
	}
	
	cmd := exec.Command("xdg-open", path)
	return cmd.Start()
}

func (a *FolderAction) GetLabel() string {
	return a.Label
}

// Helper functions for daemon compatibility
func ExecuteCommand(command string, args []string) error {
	action := &CommandAction{
		Command: command,
		Args:    args,
	}
	return action.Execute()
}

func SendKeyboardInput(keys string) error {
	// TODO: Implement keyboard input simulation
	// For now, just log it
	fmt.Printf("Keyboard input: %s (not implemented)\n", keys)
	return nil
}