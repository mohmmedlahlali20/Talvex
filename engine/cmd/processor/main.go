package main

import (
	"os"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/application"
)

func main() {
	os.Exit(application.Run("processor", os.Args[1:]))
}
