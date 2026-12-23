package main

import (
	"os"
	"strings"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/jobs"
)

func main() {
	// A plain queue:work takes one job at a time, so one long job would hold up every student. Servers that start it
	// that way get students' work first, side by side; options given on the command line win.
	if len(os.Args) == 2 && os.Args[1] == "queue:work" {
		os.Args = append(os.Args, "--queue="+strings.Join(jobs.Queues, ","), "--concurrency=6", "--sleep=1")
	}

	laravel.Run(bootstrap.Options())
}
