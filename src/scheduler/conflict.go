package scheduler

// ExamAssignment menghubungkan satu mata pelajaran dengan satu slot waktu.
type ExamAssignment struct {
	Subject string
	Slot    string
}

// AssignSlots memasangkan mata pelajaran dengan slot secara berurutan.
// Slot digunakan ulang jika jumlah mata pelajaran melebihi jumlah slot,
// sehingga bentrok bisa ditunjukkan dalam simulasi.
func AssignSlots(permutations [][]string, slots []string) [][]ExamAssignment {
	var schedules [][]ExamAssignment
	schedules = make([][]ExamAssignment, 0, len(permutations))

	if len(slots) == 0 {
		return schedules
	}

	var permutationIndex int
	for permutationIndex = 0; permutationIndex < len(permutations); permutationIndex++ {
		var schedule []ExamAssignment
		schedule = make([]ExamAssignment, 0, len(permutations[permutationIndex]))

		var subjectIndex int
		for subjectIndex = 0; subjectIndex < len(permutations[permutationIndex]); subjectIndex++ {
			var slot string
			slot = slots[subjectIndex%len(slots)]

			var assignment ExamAssignment
			assignment = ExamAssignment{
				Subject: permutations[permutationIndex][subjectIndex],
				Slot:    slot,
			}
			schedule = append(schedule, assignment)
		}
		schedules = append(schedules, schedule)
	}
	return schedules
}

// FindConflicts mendeteksi slot yang digunakan lebih dari satu mata pelajaran.
// Urutan hasil mengikuti urutan slot pada jadwal agar output konsisten.
func FindConflicts(schedule []ExamAssignment) []string {
	var counts map[string]int
	counts = make(map[string]int)

	var index int
	for index = 0; index < len(schedule); index++ {
		counts[schedule[index].Slot]++
	}

	var conflicts []string
	conflicts = make([]string, 0)

	var recorded map[string]bool
	recorded = make(map[string]bool)

	for index = 0; index < len(schedule); index++ {
		var slot string
		slot = schedule[index].Slot
		if counts[slot] > 1 && recorded[slot] == false {
			conflicts = append(conflicts, slot)
			recorded[slot] = true
		}
	}
	return conflicts
}

// FormatSchedule membentuk representasi jadwal yang mudah dibaca.
func FormatSchedule(schedule []ExamAssignment) string {
	var parts []string
	parts = make([]string, 0, len(schedule))

	var index int
	for index = 0; index < len(schedule); index++ {
		var part string
		part = schedule[index].Subject + "@" + schedule[index].Slot
		parts = append(parts, part)
	}
	return Join(parts, " | ")
}
