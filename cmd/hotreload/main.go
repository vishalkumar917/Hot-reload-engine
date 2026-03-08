package main

import (
	"flag"
	"log/slog"

	"hotreload/internal/manager"
)

func main() {

	root := flag.String("root", ".", "project root folder")
	build := flag.String("build", "", "build command")
	runCmd := flag.String("exec", "", "run command")

	flag.Parse()

	logger := slog.Default()

	manager := manager.NewManager(*root, *build, *runCmd, logger)

	manager.Start()
}