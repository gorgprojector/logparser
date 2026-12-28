package parsers

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"strconv"
	"time"

	"github.com/gorgprojector/logparser/events"
)

func ReportParser[T events.GorgonEvent](fileModified time.Time, reader io.Reader) (*events.GorgonEvent, error) {
	var val T
	err := json.UnmarshalRead(reader, &val, json.WithUnmarshalers(
		json.UnmarshalFromFunc(
			func(dec *jsontext.Decoder, t *time.Time) error {
				val, err := dec.ReadValue()
				if err != nil {
					return err
				}

				if val.Kind() != jsontext.KindString {
					return errors.ErrUnsupported
				}

				timestampStr, err := strconv.Unquote(string(val))
				if err != nil {
					return err
				}

				timestamp, err := time.Parse("2006-01-02 15:04:05Z", timestampStr)
				if err != nil {
					return err
				}

				*t = timestamp.Local()
				return nil
			},
		)))
	if err != nil {
		syntaxErr, isSyntax := errors.AsType[*jsontext.SyntacticError](err)
		if isSyntax && syntaxErr.Err != nil && syntaxErr.Err.Error() == "unexpected EOF" {
			return nil, nil
		}
		return nil, err
	}

	event := events.GorgonEvent(val)

	return &event, nil
}
