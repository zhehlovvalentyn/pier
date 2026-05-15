package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Credentials struct {
	GHToken      string `json:"gh_token,omitempty"`
	GLabToken    string `json:"glab_token,omitempty"`
	AWSAccessKey string `json:"aws_access_key,omitempty"`
	AWSSecretKey string `json:"aws_secret_key,omitempty"`
	AWSRegion    string `json:"aws_region,omitempty"`
	GCPSAJSON    string `json:"gcp_sa_json,omitempty"`
}

func dockerCLI(args ...string) (string, error) {
	out, err := exec.Command("docker", args...).CombinedOutput()
	trimmed := strings.TrimSpace(string(out))
	if err != nil {
		return trimmed, fmt.Errorf("docker %s: %w (%s)", args[0], err, trimmed)
	}
	return trimmed, nil
}

func dockerRunDetached(containerName, url, repoID, home string, creds *Credentials, skipPerms bool) error {
	args := []string{
		"run", "-dit",
		"--name", containerName,
		"--memory", "4g",
		"--cpus", "2",
		"--pids-limit", "512",
		"-v", "pier-workspace-" + repoID + ":/workspace",
		"-v", "pier-home-" + repoID + ":/home/claude",
		"-v", home + "/.claude:/host-claude:ro",
		"-v", home + "/.claude.json:/host-claude.json:ro",
		"-e", "HOST_HOME=" + home,
		"-e", "PIER_REPO_URL=" + url,
	}
	if _, err := os.Stat(home + "/.gitconfig"); err == nil {
		args = append(args, "-v", home+"/.gitconfig:/host-gitconfig:ro")
	}
	args = append(args, credEnvArgs(creds)...)
	args = append(args, imageName, "claude")
	if skipPerms {
		args = append(args, "--dangerously-skip-permissions")
	}
	_, err := dockerCLI(args...)
	return err
}

func dockerExec(container string, cmd ...string) (string, error) {
	args := append([]string{"exec", container}, cmd...)
	return dockerCLI(args...)
}

func credEnvArgs(c *Credentials) []string {
	if c == nil {
		return nil
	}
	var out []string
	add := func(k, v string) {
		if v != "" {
			out = append(out, "-e", k+"="+v)
		}
	}
	add("PIER_GH_TOKEN", c.GHToken)
	add("PIER_GLAB_TOKEN", c.GLabToken)
	add("PIER_AWS_ACCESS_KEY", c.AWSAccessKey)
	add("PIER_AWS_SECRET_KEY", c.AWSSecretKey)
	add("PIER_AWS_REGION", c.AWSRegion)
	if c.GCPSAJSON != "" {
		out = append(out, "-e", "PIER_GCP_SA_JSON_B64="+base64.StdEncoding.EncodeToString([]byte(c.GCPSAJSON)))
	}
	return out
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
