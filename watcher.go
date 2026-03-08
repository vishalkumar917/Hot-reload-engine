package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

func StartWatcher(root string, m *Manager) {

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		panic(err)
	}

	defer watcher.Close()

	// Add all folders recursively
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {

		if d.IsDir() && !ignoreDir(path) {
			watcher.Add(path)
		}

		return nil
	})

	var debounceTimer *time.Timer

	for {
		select {

		case event := <-watcher.Events:

			// if new folder created, watch it
			if event.Op&fsnotify.Create != 0 {
				info, err := os.Stat(event.Name)
				if err == nil && info.IsDir() && !ignoreDir(event.Name) {
					watcher.Add(event.Name)
				}
			}

			if debounceTimer != nil {
				debounceTimer.Stop()
			}

			debounceTimer = time.AfterFunc(1*time.Second, func() {
				slog.Info("file changed", "file", event.Name)
				m.Restart()
			})

		case err := <-watcher.Errors:
			slog.Error("watch error", "error", err)
		}
	}
}

func ignoreDir(path string) bool {

	ignored := []string{
		".git",
		"node_modules",
		"bin",
		"build",
		".idea",
	}

	for _, dir := range ignored {
		if strings.Contains(path, dir) {
			return true
		}
	}

	return false
}