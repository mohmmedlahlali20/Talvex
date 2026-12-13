package main

import (
	"os"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/application"
)

func main() {
	os.Exit(application.Run("collector", os.Args[1:]))
}
