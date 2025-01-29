package mycsv

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"log"
	"strconv"
	"strings"
	"time"
)

func FilterCSV(inBuf []byte, outBuf *bytes.Buffer) int {

	csvReader := csv.NewReader(bytes.NewReader(inBuf))
	csvReader.FieldsPerRecord = 0 // count num rows on 1 record(header)

	csvWriter := csv.NewWriter(outBuf)
	// CSV HEADER
	csvWriter.Write([]string{"name", "category", "price", "create_date"})

	var total_count int = 0
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		total_count++
		if err != nil {
			log.Println("Parse CSV failed:", err)
			continue
		}
		if err = checkCSVLine(record); err == nil { // фильтруем записи из CSV
			csvWriter.Write(record[1:]) // skip id
		}
	}
	csvWriter.Flush()
	return total_count
}

func checkCSVLine(line []string) error {
	if len(line) != 5 {
		return errors.New("wrong number of the columns")
	}

	if _, err := strconv.ParseUint(line[0], 10, 64); err != nil {
		return err
	}

	if len(strings.TrimSpace(line[1])) == 0 || len(strings.TrimSpace(line[2])) == 0 {
		return errors.New("empty line")
	}
	if strings.EqualFold(line[1], "null") || strings.EqualFold(line[2], "null") {
		return errors.New("NULL line")
	}
	price, err := strconv.ParseFloat(line[3], 64)
	if err != nil {
		return err
	}
	if price < 0 {
		return errors.New("negative price")
	}

	if _, err := time.Parse("2006-01-02", line[4]); err != nil {
		return err
	}
	return nil
}
