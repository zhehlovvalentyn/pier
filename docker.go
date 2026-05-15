package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func dockerCLI(args ...string) (string, error) {
	out, err := exec.Command("docker", args...).CombinedOutput()
	trimmed := strings.TrimSpace(string(out))
	if err != nil {
		return trimmed, fmt.Errorf("docker %s: %w (%s)", args[0], err, trimmed)
	}
	return trimmed, nil
}

func dockerRunDetached(containerName, repoPath, repoID, home string) error {
	_, err := dockerCLI("run", "-dit",
		"--name", containerName,
		"--memory", "4g",
		"--cpus", "2",
		"--pids-limit", "512",
		"-v", repoPath+":/workspace",
		"-v", home+"/.claude:/host-claude:ro",
		"-v", home+"/.claude.json:/host-claude.json:ro",
		"-v", "pier-data-"+repoID+":/home/claude/.claude",
		"-e", "HOST_HOME="+home,
		imageName,
	)
	return err
}

// dockerStop force-removes the container; rm -f handles running + stopped.
func dockerStop(containerName string) error {
	_, err := dockerCLI("rm", "-f", containerName)
	return err
}

// runningContainers returns the set of pier-* container names currently up.
func runningContainers() (map[string]bool, error) {
	out, err := dockerCLI("ps", "--filter", "name=pier-", "--format", "{{.Names}}")
	if err != nil {
		return nil, err
	}
	set := make(map[string]bool)
	if out == "" {
		return set, nil
	}
	for _, name := range strings.Split(out, "\n") {
		set[strings.TrimSpace(name)] = true
	}
	return set, nil
}
