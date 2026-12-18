package ddev

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

type Project struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	AppRoot   string `json:"approot"`
	ShortRoot string `json:"shortroot"`
	HTTPSUrl  string `json:"httpsurl"`
}

type listOutput struct {
	Raw []Project `json:"raw"`
}

func ParseListOutput(data []byte) ([]Project, error) {
	var output listOutput
	if err := json.Unmarshal(data, &output); err != nil {
		return nil, err
	}
	return output.Raw, nil
}

func List() ([]Project, error) {
	cmd := exec.Command("ddev", "list", "--json-output")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list DDEV projects: %w", err)
	}
	projects, err := ParseListOutput(output)
	if err != nil {
		return nil, fmt.Errorf("failed to parse DDEV list output: %w", err)
	}
	return projects, nil
}

// Find returns the project with the given name from `ddev list`.
func Find(name string) (Project, error) {
	projects, err := List()
	if err != nil {
		return Project{}, err
	}
	for _, p := range projects {
		if p.Name == name {
			return p, nil
		}
	}
	return Project{}, fmt.Errorf("project '%s' not found", name)
}

func StartCommand(name string) *exec.Cmd {
	return exec.Command("ddev", "start", name)
}

func StopCommand(name string) *exec.Cmd {
	return exec.Command("ddev", "stop", name)
}

func Start(name string) error {
	cmd := StartCommand(name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to start project '%s': %w", name, err)
	}
	return nil
}

func Stop(name string) error {
	cmd := StopCommand(name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to stop project '%s': %w", name, err)
	}
	return nil
}

func PoweroffCommand() *exec.Cmd {
	return exec.Command("ddev", "poweroff")
}

func Poweroff() error {
	cmd := PoweroffCommand()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to poweroff all projects: %w", err)
	}
	return nil
}
