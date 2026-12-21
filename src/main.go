package main

import (
	"flag"
	"fmt"
	"os"

	"exam-schedule-generator/src/scheduler"
)

func main() {
	var datasetPath *string
	var subjectsInput *string
	var slotsInput *string
	var combinationSize *int
	var outputPath *string

	datasetPath = flag.String("dataset", "dataset/StudentsPerformance.csv", "Path to the Kaggle CSV dataset")
	subjectsInput = flag.String("subjects", "", "Comma-separated exam subjects; default uses dataset score columns")
	slotsInput = flag.String("slots", "Monday-08:00,Monday-10:00,Monday-13:00", "Comma-separated available time slots")
	combinationSize = flag.Int("r", 2, "Number of subjects selected in each combination")
	outputPath = flag.String("output", "results/hasil_jadwal.csv", "Path to save generated schedules as CSV")
	flag.Parse()

	var summary scheduler.DatasetSummary
	var datasetErr error
	summary, datasetErr = scheduler.ReadDatasetSummary(*datasetPath)

	var subjects []string
	if len(scheduler.SplitCSV(*subjectsInput)) == 0 {
		if datasetErr == nil {
			subjects = summary.Subjects
		} else {
			subjects = []string{"Math", "Reading", "Writing"}
		}
	} else {
		subjects = scheduler.SplitCSV(*subjectsInput)
	}

	var slots []string
	slots = scheduler.SplitCSV(*slotsInput)

	if len(subjects) == 0 {
		fmt.Fprintln(os.Stderr, "minimal satu mata pelajaran harus diberikan")
		os.Exit(1)
	}
	if len(slots) == 0 {
		fmt.Fprintln(os.Stderr, "minimal satu slot waktu harus diberikan")
		os.Exit(1)
	}
	if *combinationSize < 0 || *combinationSize > len(subjects) {
		fmt.Fprintln(os.Stderr, "nilai -r harus berada di antara 0 dan jumlah mata pelajaran")
		os.Exit(1)
	}

	fmt.Println("=== EXAM SCHEDULE GENERATOR ===")
	fmt.Printf("Mata pelajaran: %v\n", subjects)
	fmt.Printf("Slot waktu: %v\n\n", slots)

	var permutations [][]string
	permutations = scheduler.GeneratePermutations(subjects)
	fmt.Println("=== HASIL PERMUTASI ===")
	var index int
	for index = 0; index < len(permutations); index++ {
		fmt.Printf("%d. %s\n", index+1, scheduler.Join(permutations[index], " -> "))
	}
	fmt.Printf("Total permutasi: %d\n\n", len(permutations))

	var combinations [][]string
	combinations = scheduler.GenerateCombinations(subjects, *combinationSize)
	fmt.Printf("=== HASIL KOMBINASI (r=%d) ===\n", *combinationSize)
	for index = 0; index < len(combinations); index++ {
		fmt.Printf("%d. %s\n", index+1, scheduler.Join(combinations[index], " + "))
	}
	fmt.Printf("Total kombinasi: %d\n\n", len(combinations))

	fmt.Println("=== SIMULASI PEMERIKSAAN SLOT ===")
	var schedules [][]scheduler.ExamAssignment
	schedules = scheduler.AssignSlots(permutations, slots)
	for index = 0; index < len(schedules); index++ {
		var conflicts []string
		conflicts = scheduler.FindConflicts(schedules[index])
		var status string
		status = "Tidak bentrok"
		if len(conflicts) > 0 {
			status = fmt.Sprintf("Bentrok pada slot: %s", scheduler.Join(conflicts, ", "))
		}
		fmt.Printf("%d. %s | %s\n", index+1, scheduler.FormatSchedule(schedules[index]), status)
	}

	var exportErr error
	exportErr = scheduler.WriteSchedulesCSV(*outputPath, schedules)
	if exportErr != nil {
		fmt.Fprintf(os.Stderr, "Gagal menyimpan hasil CSV: %v\n", exportErr)
	} else {
		fmt.Printf("\nHasil jadwal berhasil disimpan ke: %s\n", *outputPath)
	}

	fmt.Println("\n=== RINGKASAN DATASET ===")
	if datasetErr != nil {
		fmt.Fprintf(os.Stderr, "Dataset belum tersedia atau gagal dibaca: %v\n", datasetErr)
		fmt.Fprintln(os.Stderr, "Unduh CSV dari Kaggle dan letakkan di dataset/StudentsPerformance.csv.")
		return
	}
	fmt.Printf("Jumlah baris data valid: %d\n", summary.Rows)
	fmt.Printf("Kolom: %s\n", scheduler.Join(summary.Columns, ", "))
	fmt.Printf("Rata-rata Math: %.2f\n", summary.MathAverage)
	fmt.Printf("Rata-rata Reading: %.2f\n", summary.ReadingAverage)
	fmt.Printf("Rata-rata Writing: %.2f\n", summary.WritingAverage)
}
