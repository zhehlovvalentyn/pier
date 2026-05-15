package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func dockerRunDetached(containerName, repoPath, repoID, home string) error {
	cmd := exec.Command("docker", "run", "-dit",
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
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker run: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func dockerStop(containerName string) error {
	_ = exec.Command("docker", "stop", containerName).Run()
	out, err := exec.Command("docker", "rm", "-f", containerName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker rm: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func dockerRunning(containerName string) bool {
	out, err := exec.Command("docker", "inspect", "-f", "{{.State.Running}}", containerName).Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "true"
}
