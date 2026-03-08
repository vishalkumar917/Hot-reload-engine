package main

import (
	"log/slog"
	"os"
	"os/exec"
	"time"
)

type Manager struct {
	root  string
	build string
	exec  string
	cmd   *exec.Cmd
	log   *slog.Logger
}

func NewManager(root, build, execCmd string, log *slog.Logger) *Manager {
	return &Manager{
		root:  root,
		build: build,
		exec:  execCmd,
		log:   log,
	}
}

func (m *Manager) Start() {
	m.Build()
	m.StartServer()
	StartWatcher(m.root, m)
}

func (m *Manager) Build() {
	cmd := exec.Command("powershell", "-Command", m.build)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}

func (m *Manager) StartServer() {
	cmd := exec.Command("powershell", "-Command", m.exec)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		m.log.Error("server start failed", "error", err)
		return
	}

	m.cmd = cmd
}

func (m *Manager) StopServer() {

	if m.cmd == nil || m.cmd.Process == nil {
		return
	}

	if m.cmd.ProcessState != nil && m.cmd.ProcessState.Exited() {
		return
	}

	err := m.cmd.Process.Kill()
	if err != nil {
		m.log.Warn("could not kill process", "error", err)
	}

	m.cmd.Wait()
	m.cmd = nil
}

func (m *Manager) Restart() {

	m.StopServer()

	time.Sleep(1 * time.Second)

	m.Build()
	m.StartServer()
}
