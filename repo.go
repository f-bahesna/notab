package main

import (
	"errors"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
)

var (
	errNoRepo    = errors.New("this folder is not a git repository. Run notab inside a project")
	errNoOrigin  = errors.New(`this repository has no "origin" remote. Add one with: git remote add origin <url>`)
	errNotGitHub = errors.New(`the "origin" remote is not a github.com repository`)
)

// scpRemote matches the short SSH form, for example git@github.com:owner/repo.git.
var scpRemote = regexp.MustCompile(`^(?:[\w.-]+@)?([\w.-]+):([^/].*)$`)

// currentRepo returns "owner/name" of the origin remote of the repository in dir.
func currentRepo(dir string) (string, error) {
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	if _, err := git("rev-parse", "--git-dir"); err != nil {
		return "", errNoRepo
	}
	remote, err := git("remote", "get-url", "origin")
	if err != nil {
		return "", errNoOrigin
	}
	return parseRemote(remote, sshHostName)
}

// sshHostName resolves a host alias from the SSH configuration.
func sshHostName(alias string) string {
	out, err := exec.Command("ssh", "-G", "--", alias).Output()
	if err != nil {
		return alias
	}
	for _, l := range strings.Split(string(out), "\n") {
		if name, ok := strings.CutPrefix(l, "hostname "); ok {
			return name
		}
	}
	return alias
}

func parseRemote(remote string, resolve func(string) string) (string, error) {
	var host, path string
	ssh := false
	if m := scpRemote.FindStringSubmatch(remote); m != nil && !strings.Contains(remote, "://") {
		host, path, ssh = m[1], m[2], true
	} else if u, err := url.Parse(remote); err == nil {
		host, path, ssh = u.Hostname(), u.Path, u.Scheme == "ssh"
	}
	if ssh {
		host = resolve(host)
	}
	// GitHub also serves SSH on ssh.github.com for networks that block port 22.
	if host != "github.com" && host != "ssh.github.com" {
		return "", errNotGitHub
	}
	parts := strings.Split(strings.TrimSuffix(strings.Trim(path, "/"), ".git"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", errNotGitHub
	}
	return parts[0] + "/" + parts[1], nil
}
