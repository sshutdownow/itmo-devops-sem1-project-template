package extract

import (
	"archive/tar"
	"bytes"
	"io"
)

func untar(buf *bytes.Buffer) ([]byte, error) {
	var csvBuf []byte
	tarReader := tar.NewReader(bytes.NewReader(buf.Bytes()))
	for {
		tarHeader, err := tarReader.Next()
		if err != nil {
			if err == io.EOF { // no more files
				return csvBuf, nil
			}
			return csvBuf, err
		}
		if tarHeader == nil || tarHeader.Typeflag == tar.TypeDir {
			continue
		}
		if tarHeader.Typeflag == tar.TypeReg { // file
			if csvBuf, err = io.ReadAll(tarReader); err != nil {
				return csvBuf, err
			}
		}
	}
}
