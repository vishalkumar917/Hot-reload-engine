package manager

import (
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"fmt"
	"time"

	"hotreload/internal/watcher"
)

type Manager struct {
	root   string
	build  string
	runCmd string
	logger *slog.Logger
	cmd    *exec.Cmd
}

func NewManager(root, build, runCmd string, logger *slog.Logger) *Manager {
	return &Manager{
		root:   root,
		build:  build,
		runCmd: runCmd,
		logger: logger,
	}
}

func (m *Manager) Start() {

	m.logger.Info("hotreload started",
		"root", m.root,
		"build", m.build,
		"run", m.runCmd,
	)

	// initial build
	err := m.buildProject()
	if err != nil {
		m.logger.Error("initial build failed", "err", err)
	} else {
		m.startServer()
	}

	// start watcher
	w := watcher.New(m.root)

	go func() {
		events := w.Start()

var debounceTimer *time.Timer

for range events {

	if debounceTimer != nil {
		debounceTimer.Stop()
	}

	debounceTimer = time.AfterFunc(500*time.Millisecond, func() {

		m.logger.Info("file change detected, rebuilding")

		err := m.buildProject()
		if err != nil {
			m.logger.Error("build failed", "err", err)
			return
		}

		m.restartServer()
	})
}
	}()

	// wait for CTRL+C
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	<-sig

	m.stopServer()

	m.logger.Info("hotreload stopped")
}

func (m *Manager) buildProject() error {

	// create bin folder if not exists
	os.MkdirAll("bin", 0755)

	cmd := exec.Command("cmd", "/C", m.build)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func (m *Manager) startServer() {

	m.logger.Info("starting server")

	m.cmd = exec.Command(m.runCmd)

	m.cmd.Stdout = os.Stdout
	m.cmd.Stderr = os.Stderr

	err := m.cmd.Start()
	if err != nil {
		m.logger.Error("failed to start server", "err", err)
	}
}

func (m *Manager) stopServer() {

	if m.cmd == nil || m.cmd.Process == nil {
		return
	}

	m.logger.Info("stopping old server")

	pid := m.cmd.Process.Pid

	// Windows: kill entire process tree
	killCmd := exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprint(pid))
	killCmd.Run()

	m.cmd.Wait()
	m.cmd = nil
}

func (m *Manager) restartServer() {

	m.stopServer()

	m.startServer()
}
