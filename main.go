package main

import (
	"fmt"
	"os"

	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/gio"
)

const (
	appID   = "io.github.sunaipa5.coretune"
	appName = "CoreTune"
)

var Version = "Development"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--apply" {
		if os.Geteuid() != 0 {
			fmt.Fprintln(os.Stderr, "Administrator privileges required.")
			os.Exit(1)
		}

		if len(os.Args) != 6 {
			fmt.Fprintln(os.Stderr, "Invalid arguments.")
			os.Exit(1)
		}

		if err := applySettings(os.Args[2], os.Args[3], os.Args[4], os.Args[5]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		return
	}

	adw.Init()

	app := adw.NewApplication(appID, gio.GApplicationFlagsNoneValue)
	defer app.Unref()

	activateCallback := func(_ gio.Application) {
		activate(app)
	}

	app.ConnectActivate(&activateCallback)

	if code := app.Run(int32(len(os.Args)), os.Args); code > 0 {
		os.Exit(int(code))
	}
}
