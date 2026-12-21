package scheduler

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// DatasetSummary menyimpan jumlah data dan ringkasan skor tiga mata pelajaran.
type DatasetSummary struct {
	Rows           int
	Columns        []string
	Subjects       []string
	MathAverage    float64
	ReadingAverage float64
	WritingAverage float64
}

// ReadDatasetSummary membaca CSV Students Performance in Exams.
// Skor digunakan untuk ringkasan deskriptif, bukan sebagai data jadwal.
func ReadDatasetSummary(path string) (DatasetSummary, error) {
	var file *os.File
	var err error
	file, err = os.Open(path)
	if err != nil {
		return DatasetSummary{}, err
	}
	defer file.Close()

	var reader *csv.Reader
	reader = csv.NewReader(file)

	var header []string
	header, err = reader.Read()
	if err != nil {
		return DatasetSummary{}, fmt.Errorf("gagal membaca header: %w", err)
	}

	var indices map[string]int
	indices = make(map[string]int)
	var index int
	for index = 0; index < len(header); index++ {
		indices[strings.TrimSpace(header[index])] = index
	}

	var mathIndex int
	var readingIndex int
	var writingIndex int
	var mathOK bool
	var readingOK bool
	var writingOK bool
	mathIndex, mathOK = indices["math score"]
	readingIndex, readingOK = indices["reading score"]
	writingIndex, writingOK = indices["writing score"]
	if mathOK == false || readingOK == false || writingOK == false {
		return DatasetSummary{}, fmt.Errorf("kolom math score, reading score, dan writing score tidak ditemukan")
	}

	var summary DatasetSummary
	summary.Columns = header
	summary.Subjects = []string{"Math", "Reading", "Writing"}
	var mathTotal float64
	var readingTotal float64
	var writingTotal float64
	var finished bool
	finished = false

	for finished == false {
		var record []string
		record, err = reader.Read()
		if err == io.EOF {
			finished = true
		} else if err != nil {
			return DatasetSummary{}, fmt.Errorf("gagal membaca baris CSV: %w", err)
		} else if len(record) >= len(header) {
			var mathScore float64
			var readingScore float64
			var writingScore float64
			var parseErr error

			mathScore, parseErr = strconv.ParseFloat(strings.TrimSpace(record[mathIndex]), 64)
			if parseErr == nil {
				readingScore, parseErr = strconv.ParseFloat(strings.TrimSpace(record[readingIndex]), 64)
			}
			if parseErr == nil {
				writingScore, parseErr = strconv.ParseFloat(strings.TrimSpace(record[writingIndex]), 64)
			}
			if parseErr == nil {
				summary.Rows++
				mathTotal += mathScore
				readingTotal += readingScore
				writingTotal += writingScore
			}
		}
	}

	if summary.Rows == 0 {
		return DatasetSummary{}, fmt.Errorf("tidak ada baris skor valid di dataset")
	}

	summary.MathAverage = mathTotal / float64(summary.Rows)
	summary.ReadingAverage = readingTotal / float64(summary.Rows)
	summary.WritingAverage = writingTotal / float64(summary.Rows)
	return summary, nil
}
