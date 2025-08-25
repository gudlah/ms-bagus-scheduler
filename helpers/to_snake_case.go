package helpers

import (
	"regexp"
	"strings"
)

func ToSnakeCase(str string) string {
	// Tambahkan underscore sebelum huruf kapital yang bukan di awal
	re := regexp.MustCompile("([a-z0-9])([A-Z])")
	snake := re.ReplaceAllString(str, "${1}_${2}")
	return strings.ToLower(snake)
}
