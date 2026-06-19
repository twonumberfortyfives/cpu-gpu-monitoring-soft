package main

import (
	"os/exec"
	"strings"
)

type App struct{}

func NewApp() *App {
	return &App{}
}

// CPU
func (a *App) GetCpuTemp() string {
	out, err := exec.Command("sensors").Output()
	if err != nil {
		return "N/A"
	}

	s := string(out)

	start := strings.Index(s, "Tctl:")
	if start == -1 {
		return "N/A"
	}

	fields := strings.Fields(s[start:])
	if len(fields) < 2 {
		return "N/A"
	}

	return strings.ReplaceAll(fields[1], "+", "")
}

// GPU (NVIDIA)
func (a *App) GetGpuTemp() string {
	out, err := exec.Command(
		"nvidia-smi",
		"--query-gpu=temperature.gpu",
		"--format=csv,noheader,nounits",
	).Output()

	if err != nil {
		return "N/A"
	}

	return strings.TrimSpace(string(out))
}
