package watcher

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	root string
}

func New(root string) *Watcher {
	return &Watcher{
		root: root,
	}
}

func addDirs(watcher *fsnotify.Watcher, root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {

		if err != nil {
			return err
		}

		if info.IsDir() {

			if strings.Contains(path, ".git") ||
				strings.Contains(path, "tmp") ||
				strings.Contains(path, "node_modules") {

				return filepath.SkipDir
			}

			watcher.Add(path)
		}

		return nil
	})
}

func (w *Watcher) Start() <-chan struct{} {

	out := make(chan struct{})

	go func() {

		watcher, _ := fsnotify.NewWatcher()
		defer watcher.Close()

		addDirs(watcher, w.root)

		var mu sync.Mutex
		var timer *time.Timer
		delay := 500 * time.Millisecond

		trigger := func() {
			mu.Lock()
			defer mu.Unlock()

			if timer != nil {
				timer.Stop()
			}

			timer = time.AfterFunc(delay, func() {
				out <- struct{}{}
			})
		}

		for {
			select {

			case event, ok := <-watcher.Events:
				if !ok {
					return
				}

				if event.Op&fsnotify.Create == fsnotify.Create {
					info, err := os.Stat(event.Name)
					if err == nil && info.IsDir() {
						addDirs(watcher, event.Name)
					}
				}

				if filepath.Ext(event.Name) == ".go" {
					trigger()
				}

			case err := <-watcher.Errors:
				if err != nil {
					println("watcher error:", err.Error())
				}
			}
		}

	}()

	return out
}