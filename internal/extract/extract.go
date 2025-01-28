package extract

import "bytes"

func Extract(fileTye string, buf *bytes.Buffer) ([]byte, error) {
	if fileTye == "tar" {
		return untar(buf)
	}
	// zipped by default
	return unzip(buf)
}
