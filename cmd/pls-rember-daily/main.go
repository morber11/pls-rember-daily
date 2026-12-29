package main

import (
	"flag"
	"log"
	"os"
	"strings"

	"plsremberdaily/internal/application"
	"plsremberdaily/internal/platform"
	"plsremberdaily/internal/reminder"
	"plsremberdaily/internal/schedule"
)

func main() {
	uninstall := flag.Bool("uninstall", false, "remove startup registration and app data, then exit")
	skipVideo := flag.Bool("skipvideo", false, "skip the video and go straight to the update check")
	flag.BoolVar(skipVideo, "sv", false, "shorthand for -skipvideo")

	for i := 1; i < len(os.Args); i++ {
		os.Args[i] = strings.ToLower(os.Args[i])
	}

	flag.Parse()

	if *uninstall {
		if err := platform.Uninstall(); err != nil {
			log.Fatal(err)
		}

		return
	}

	runner := application.NewRunner(
		platform.NewRuntime(),
		reminder.Service{},
		schedule.Service{},
		application.SystemClock{},
		log.Default(),
		*skipVideo,
	)

	if err := runner.Run(); err != nil {
		log.Fatal(err)
	}
}
