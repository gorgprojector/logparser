package parsers

import "bytes"

func GorgonScanLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	i := bytes.IndexByte(data, '\r')

	if i < 0 || i > len(data)-2 || data[i+1] != '\n' {
		return 0, nil, nil
	}

	return i + 2, data[0:i], nil
}
