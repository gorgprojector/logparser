package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/fatih/color"
	"github.com/gorgprojector/logparser"
)

func main() {
	userDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalln(err)
	}

	os.UserConfigDir()
	gorgonDir := filepath.Join(userDir, "AppData", "LocalLow", "Elder Game", "Project Gorgon")

	scraper, err := logparser.NewScraper(time.Time{}, gorgonDir)
	if err != nil {
		log.Fatalln(err)
	}

	for {
		select {
		case evt := <-scraper.Events():
			timestamp := color.HiBlackString("[%s]", evt.Timestamp().Format("06-01-02 03:04PM"))
			fmt.Println(timestamp, evt.Summary())
		case err := <-scraper.Errors():
			color.HiRed("%+v\n", err)
		}
	}
}
