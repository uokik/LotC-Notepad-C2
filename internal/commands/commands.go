package commands

import (
	"fmt"
	"os"
	"os/user"
	"strings"
)

func ExecuteCommand(input string) (string, bool, error) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return "", true, nil
	}

	switch strings.ToLower(parts[0]) {
	case "whoami":
		out, err := cmdWhoami()
		return out, true, err
	case "hostname":
		out, err := cmdHostname()
		return out, true, err
	case "pwd":
		out, err := cmdPwd()
		return out, true, err
	case "home":
		out, err := cmdHome()
		return out, true, err
	case "ls", "dir":
		out, err := cmdLs()
		return out, true, err
	default:
		return "", false, nil
	}
}

func cmdLs() (string, error) {
	entries, err := os.ReadDir(".")
	if err != nil {
		return "", err
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return strings.Join(names, "\n"), nil
}

func cmdWhoami() (string, error) {
	user, err := user.Current()
	if err != nil {
		return "", err
	}

	fmt.Println(user.Username)
	return user.Username, nil
}

func cmdHostname() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", err
	}

	fmt.Println(hostname)
	return hostname, nil
}

func cmdPwd() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	fmt.Println(dir)
	return dir, nil
}

func cmdHome() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	fmt.Println(home)
	return home, nil
}
