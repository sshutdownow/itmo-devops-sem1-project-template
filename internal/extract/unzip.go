package extract

import (
	"archive/zip"
	"bytes"
	"io"
)

func unzip(buf *bytes.Buffer) ([]byte, error) {
	var csvBuf []byte
	zipReader, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		return nil, err
	}

	zipCSV, err := zipReader.Open(zipReader.File[0].Name)
	if err != nil {
		return nil, err
	}

	if csvBuf, err = io.ReadAll(zipCSV); err != nil {
		return nil, err
	}
	return csvBuf, nil
}
