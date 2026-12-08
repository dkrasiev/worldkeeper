package main

import (
	"log"
	"os"

	"github.com/dkrasiev/worldkeeper/internal/desktop"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: linuxdesktop <data-directory>")
	}
	if err := desktop.Install(os.Args[1], "worldkeeper"); err != nil {
		log.Fatal(err)
	}
}
