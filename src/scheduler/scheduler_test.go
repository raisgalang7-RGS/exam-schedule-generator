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
