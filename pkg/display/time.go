package display

import (
	"time"
)

// FormatTime formats time according to the given format string
func FormatTime(format string) string {
	now := time.Now()
	
	switch format {
	case "":
		return now.Format("15:04") // Default 24-hour time
	case "12hour":
		return now.Format("3:04 PM")
	case "24hour":
		return now.Format("15:04")
	case "date":
		return now.Format("Jan 02")
	case "fulldate":
		return now.Format("2006-01-02")
	case "weekday":
		return now.Format("Monday")
	case "shortweekday":
		return now.Format("Mon")
	case "month":
		return now.Format("January")
	case "shortmonth":
		return now.Format("Jan")
	case "year":
		return now.Format("2006")
	case "datetime":
		return now.Format("Jan 02 15:04")
	case "timestamp":
		return now.Format("2006-01-02 15:04:05")
	default:
		// Allow custom Go time format strings
		return now.Format(format)
	}
}