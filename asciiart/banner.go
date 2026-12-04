package asciiart

import (
	"os"
	"fmt"
	"strings"
)

func BannerCheck(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(content, "\n")

	banner := make(map[rune][]string)

	start := 1

	for i := 32; i <= 126; i++ {
		if start+8 > len(lines) {
			return nil, fmt.Errorf("invalid banner file")
		}
		art := lines[start : start+8]
		banner[rune(i)] = art
		start += 9
	}
	return banner, nil
}
