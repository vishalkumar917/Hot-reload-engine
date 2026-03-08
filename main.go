package main

import (
	"flag"
	"log/slog"
)

func main() {

	root := flag.String("root", ".", "project root folder")
	build := flag.String("build", "", "build command")
	exec := flag.String("exec", "", "run command")

	flag.Parse()

	logger := slog.Default()

	manager := NewManager(*root, *build, *exec, logger)

	manager.Start()
}