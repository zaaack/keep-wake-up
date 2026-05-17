//go:generate go build -ldflags "-H windowsgui" -o ../../keep-wake-up.exe .
package main

import (
	"log"

	"keep-wake-up/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
