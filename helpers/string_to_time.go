package helpers

import "time"

func StringToTime(str string) time.Time {
	layout := "2006-01-02"
	hasil, _ := time.Parse(layout, str)
	return hasil
}
