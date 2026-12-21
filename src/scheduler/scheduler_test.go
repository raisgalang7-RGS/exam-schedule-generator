package scheduler

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGeneratePermutations(t *testing.T) {
	var items []string
	items = []string{"Math", "Reading", "Writing"}

	var results [][]string
	results = GeneratePermutations(items)
	if len(results) != 6 {
		t.Fatalf("diharapkan 6 permutasi, diperoleh %d", len(results))
	}
}

func TestGenerateCombinations(t *testing.T) {
	var items []string
	items = []string{"Math", "Reading", "Writing"}

	var results [][]string
	results = GenerateCombinations(items, 2)
	if len(results) != 3 {
		t.Fatalf("diharapkan 3 kombinasi, diperoleh %d", len(results))
	}
}

func TestFindConflicts(t *testing.T) {
	var schedule []ExamAssignment
	schedule = []ExamAssignment{
		{Subject: "Math", Slot: "Monday-08:00"},
		{Subject: "Reading", Slot: "Monday-08:00"},
	}

	var conflicts []string
	conflicts = FindConflicts(schedule)
	if len(conflicts) != 1 || conflicts[0] != "Monday-08:00" {
		t.Fatalf("slot bentrok tidak terdeteksi dengan benar: %v", conflicts)
	}
}

func TestWriteSchedulesCSV(t *testing.T) {
	var schedules [][]ExamAssignment
	schedules = [][]ExamAssignment{
		{
			{Subject: "Math", Slot: "Monday-08:00"},
			{Subject: "Reading", Slot: "Monday-10:00"},
		},
	}

	var path string
	path = filepath.Join(t.TempDir(), "schedule.csv")
	var err error
	err = WriteSchedulesCSV(path, schedules)
	if err != nil {
		t.Fatalf("gagal menulis CSV: %v", err)
	}

	var content []byte
	content, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("gagal membaca file CSV hasil: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("file CSV hasil tidak boleh kosong")
	}
}

func TestReadDatasetSummary(t *testing.T) {
	var path string
	path = filepath.Join(t.TempDir(), "StudentsPerformance.csv")

	var file *os.File
	var err error
	file, err = os.Create(path)
	if err != nil {
		t.Fatalf("gagal membuat CSV uji: %v", err)
	}

	var csvContent string
	csvContent = "gender,race/ethnicity,parental level of education,lunch,test preparation course,math score,reading score,writing score\n"
	csvContent += "female,group B,bachelor's degree,standard,none,80,70,90\n"
	csvContent += "male,group C,some college,standard,completed,60,90,70\n"

	var written int
	written, err = file.WriteString(csvContent)
	if err != nil {
		file.Close()
		t.Fatalf("gagal menulis CSV uji: %v", err)
	}
	if written == 0 {
		file.Close()
		t.Fatal("CSV uji tidak boleh kosong")
	}
	err = file.Close()
	if err != nil {
		t.Fatalf("gagal menutup CSV uji: %v", err)
	}

	var summary DatasetSummary
	summary, err = ReadDatasetSummary(path)
	if err != nil {
		t.Fatalf("gagal membaca ringkasan dataset: %v", err)
	}
	if summary.Rows != 2 {
		t.Fatalf("diharapkan 2 baris data, diperoleh %d", summary.Rows)
	}
	if summary.MathAverage != 70 || summary.ReadingAverage != 80 || summary.WritingAverage != 80 {
		t.Fatalf("rata-rata skor tidak sesuai: %+v", summary)
	}
	if len(summary.Subjects) != 3 || summary.Subjects[0] != "Math" {
		t.Fatalf("mata pelajaran dari dataset tidak sesuai: %v", summary.Subjects)
	}
}
