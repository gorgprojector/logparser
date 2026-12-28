package parsers

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/gorgprojector/logparser/events"
	"github.com/gorgprojector/logparser/events/logs"
)

const PrefixTimestampFormat = "06-01-02 15:04:05"
const durationFormat = "15:04:05"

const enteringAreaPrefix = "Entering Area: "
const loggedOutEvent = "Logged Out"
const loggedInPrefix = "Logged In As "

const channelStatus = "Status"
const channelJsonPrefix = "JSON:"

var loginRegex *regexp.Regexp = regexp.MustCompile(`Logged In As (?P<char>[^.]+)\. Server (?P<server>[^.]+)\. Timezone Offset (?<offset>[^.]+)\.`)

func LogParser(fileModified time.Time, token string) (*events.GorgonEvent, error) {
	if len(token) < len(PrefixTimestampFormat) {
		return nil, nil
	}

	timeStampStr := token[:len(PrefixTimestampFormat)]
	timestamp, err := time.ParseInLocation(PrefixTimestampFormat, timeStampStr, time.Local)
	if err != nil {
		return nil, err
	}

	text := strings.TrimSpace(token[len(PrefixTimestampFormat):])
	if text[0] == '*' {
		return parseAlert(timestamp, strings.Trim(text, "* \t"))
	}

	// Past this point, there needs to be a channel name in brackets followed by some amount of actual text
	if text[0] != '[' {
		return nil, nil
	}

	endChannelIndex := strings.Index(text, "]")
	if endChannelIndex < 0 || endChannelIndex == len(text)-1 {
		return nil, nil
	}

	channel := strings.TrimSpace(text[1:endChannelIndex])
	body := strings.TrimSpace(text[endChannelIndex+1:])

	if len(channel) == 0 || len(body) == 0 {
		return nil, nil
	}

	var evt events.GorgonEvent
	if channel == channelStatus {
		evt = logs.StatusMessage{
			TimestampValue: timestamp,
			Message:        body,
		}
		return &evt, nil
	}

	if strings.HasPrefix(channel, channelJsonPrefix) {
		return parseJsonEvent(timestamp, channel[len(channelJsonPrefix):], body)
	}

	var entity string
	entityEnd := strings.Index(body, ":")
	if entityEnd >= 0 {
		entity = strings.TrimSpace(body[:entityEnd])
		body = strings.TrimSpace(body[entityEnd+1:])
	}

	evt = logs.ChannelMessage{
		TimestampValue: timestamp,
		Channel:        channel,
		Entity:         entity,
		Message:        body,
	}

	return &evt, nil
}

func parseAlert(timestamp time.Time, alertText string) (*events.GorgonEvent, error) {
	var evt events.GorgonEvent

	if strings.HasPrefix(alertText, enteringAreaPrefix) {
		evt = logs.EnterArea{
			TimestampValue: timestamp,
			AreaName:       strings.TrimPrefix(alertText, enteringAreaPrefix),
		}
		return &evt, nil
	}

	if alertText == loggedOutEvent {
		evt = logs.LogOut{
			TimestampValue: timestamp,
		}
		return &evt, nil
	}

	if strings.HasPrefix(alertText, loggedInPrefix) {
		matches := loginRegex.FindStringSubmatch(alertText)
		if len(matches) > 0 {
			offset, err := parseZoneOffset(matches[3])
			if err != nil {
				return nil, err
			}

			evt = logs.LogIn{
				Character:      matches[1],
				ServerName:     matches[2],
				TimeZoneOffset: offset,
				TimestampValue: timestamp,
			}
			return &evt, nil
		}
	}

	return nil, fmt.Errorf("unknown alert: '%s'", alertText)
}

func parseZoneOffset(offsetStr string) (time.Duration, error) {
	offsetNegative := false
	if offsetStr[0] == '-' {
		offsetStr = offsetStr[1:]
		offsetNegative = true
	}

	clockValue, err := time.Parse(durationFormat, offsetStr)
	if err != nil {
		return time.Duration(0), err
	}

	zeroValue, _ := time.Parse(durationFormat, "00:00:00")

	offset := clockValue.Sub(zeroValue)
	if offsetNegative {
		offset *= -1
	}

	return offset, nil
}
