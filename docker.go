package main

import (
	"fmt"
	"os"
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

func dockerRunDetached(containerName, sessID, url, repoID, home string) error {
	args := []string{
		"run", "-dit",
		"--name", containerName,
		"--memory", "4g",
		"--cpus", "2",
		"--pids-limit", "512",
		"-v", "pier-workspace-" + sessID + ":/workspace",
		"-v", "pier-data-" + repoID + ":/home/claude/.claude",
		"-v", home + "/.claude:/host-claude:ro",
		"-v", home + "/.claude.json:/host-claude.json:ro",
		"-e", "HOST_HOME=" + home,
		"-e", "PIER_REPO_URL=" + url,
	}
	args = append(args, credMountArgs(home)...)
	args = append(args, imageName)
	_, err := dockerCLI(args...)
	return err
}

// credMountArgs adds RO mounts for whichever host credential stores exist.
// The entrypoint copies them in and fixes perms.
func credMountArgs(home string) []string {
	candidates := []struct {
		src, dst string
	}{
		{home + "/.ssh", "/host-ssh:ro"},
		{home + "/.gitconfig", "/host-gitconfig:ro"},
		{home + "/.config/gh", "/host-gh:ro"},
		{home + "/.config/glab", "/host-glab:ro"},
	}
	var args []string
	for _, c := range candidates {
		if _, err := os.Stat(c.src); err == nil {
			args = append(args, "-v", c.src+":"+c.dst)
		}
	}
	return args
}

func dockerStop(containerName string) error {
	_, err := dockerCLI("rm", "-f", containerName)
	return err
}

func dockerVolumeRm(name string) error {
	_, err := dockerCLI("volume", "rm", name)
	return err
}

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
