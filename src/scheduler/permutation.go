package scheduler

// GeneratePermutations menghasilkan seluruh urutan berbeda dari input.
// Untuk n elemen berbeda, jumlah hasil adalah n!.
// Waktu implementasi O(n*n!) karena setiap hasil disalin sepanjang n.
func GeneratePermutations(items []string) [][]string {
	var results [][]string
	results = make([][]string, 0)

	var current []string
	current = make([]string, 0, len(items))

	var used []bool
	used = make([]bool, len(items))

	var backtrack func()
	backtrack = func() {
		if len(current) == len(items) {
			var permutation []string
			permutation = make([]string, len(current))
			copy(permutation, current)
			results = append(results, permutation)
			return
		}

		var index int
		for index = 0; index < len(items); index++ {
			if used[index] == false {
				used[index] = true
				current = append(current, items[index])
				backtrack()
				current = current[:len(current)-1]
				used[index] = false
			}
		}
	}

	backtrack()
	return results
}
