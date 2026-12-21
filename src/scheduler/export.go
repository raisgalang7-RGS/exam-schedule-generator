package scheduler

import (
	"encoding/csv"
	"os"
	"strconv"
)

// WriteSchedulesCSV menyimpan seluruh jadwal ke file CSV.
// Setiap baris mewakili satu mata pelajaran dalam satu kemungkinan jadwal.
func WriteSchedulesCSV(path string, schedules [][]ExamAssignment) error {
	var file *os.File
	var err error
	file, err = os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var writer *csv.Writer
	writer = csv.NewWriter(file)

	err = writer.Write([]string{"schedule_number", "subject", "time_slot", "status"})
	if err != nil {
		return err
	}

	var scheduleIndex int
	for scheduleIndex = 0; scheduleIndex < len(schedules); scheduleIndex++ {
		var conflicts []string
		conflicts = FindConflicts(schedules[scheduleIndex])
		var status string
		status = "Tidak bentrok"
		if len(conflicts) > 0 {
			status = "Bentrok"
		}

		var assignmentIndex int
		for assignmentIndex = 0; assignmentIndex < len(schedules[scheduleIndex]); assignmentIndex++ {
			var assignment ExamAssignment
			assignment = schedules[scheduleIndex][assignmentIndex]
			var record []string
			record = []string{
				strconv.Itoa(scheduleIndex + 1),
				assignment.Subject,
				assignment.Slot,
				status,
			}
			err = writer.Write(record)
			if err != nil {
				return err
			}
		}
	}

	writer.Flush()
	return writer.Error()
}
