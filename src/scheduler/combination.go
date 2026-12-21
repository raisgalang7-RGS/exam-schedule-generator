package scheduler

// GenerateCombinations menghasilkan kombinasi sebanyak r elemen.
// Urutan tidak diperhitungkan.
func GenerateCombinations(items []string, r int) [][]string {
	var results [][]string
	results = make([][]string, 0)

	if r < 0 || r > len(items) {
		return results
	}

	var current []string
	current = make([]string, 0, r)

	var backtrack func(int)
	backtrack = func(start int) {
		if len(current) == r {
			var combination []string
			combination = make([]string, len(current))
			copy(combination, current)
			results = append(results, combination)
			return
		}

		var needed int
		needed = r - len(current)

		var index int
		for index = start; index <= len(items)-needed; index++ {
			current = append(current, items[index])
			backtrack(index + 1)
			current = current[:len(current)-1]
		}
	}

	backtrack(0)
	return results
}
