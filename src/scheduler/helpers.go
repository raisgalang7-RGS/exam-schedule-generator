package scheduler

import "strings"

// SplitCSV memisahkan input teks berbasis koma dan mengabaikan item kosong.
func SplitCSV(input string) []string {
	var rawItems []string
	rawItems = strings.Split(input, ",")

	var items []string
	items = make([]string, 0, len(rawItems))

	var index int
	for index = 0; index < len(rawItems); index++ {
		var item string
		item = strings.TrimSpace(rawItems[index])
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}

// Join menggabungkan string menggunakan separator.
func Join(items []string, separator string) string {
	return strings.Join(items, separator)
}
