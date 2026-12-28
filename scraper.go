package logparser

import (
	"path/filepath"
	"regexp"
	"time"

	"github.com/CannibalVox/logscrape"
	"github.com/gorgprojector/logparser/events"
	"github.com/gorgprojector/logparser/events/reports"
	"github.com/gorgprojector/logparser/parsers"
)

func NewScraper(timeHorizon time.Time, gorgonPath string) (*logscrape.Scraper[events.GorgonEvent], error) {
	logsPath := filepath.Join(gorgonPath, "ChatLogs")
	reportsPath := filepath.Join(gorgonPath, "Reports")

	return logscrape.NewScraper(timeHorizon,
		&logscrape.Report[events.GorgonEvent]{
			Pattern: logscrape.Pattern{
				Directory: reportsPath,
				Pattern:   regexp.MustCompile(`^Character_(?P<char>[^_]+)_(?P<server>[^_]+)\.json$`),
				Grouping:  "{{char}}_{{server}}",
			},
			Processor: parsers.ReportParser[reports.CharacterReportEvent],
		},
		&logscrape.Report[events.GorgonEvent]{
			Pattern: logscrape.Pattern{
				Directory: reportsPath,
				Pattern:   regexp.MustCompile(`^(?P<char>[^_]+)_(?P<server>[^_]+)_items_[0-9-]+Z\.json$`),
				Grouping:  "{{char}}_{{server}}",
			},
			Processor: parsers.ReportParser[reports.InventoryReportEvent],
		},
		&logscrape.Stream[events.GorgonEvent]{
			Pattern: logscrape.Pattern{
				Directory: logsPath,
				Pattern:   regexp.MustCompile(`^Chat-[0-9-]+\.log$`),
			},
			Splitter:  parsers.GorgonScanLines,
			Processor: parsers.LogParser,
		},
	)
}
