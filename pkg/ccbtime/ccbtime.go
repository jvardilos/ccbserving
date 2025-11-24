package ccbtime

import (
	"fmt"
	"time"
)

func FourSundaysWindow() (start, end string) {
	now := time.Now()
	lastSunday := weekStartAtLocal(now, time.Sunday)
	s := lastSunday.AddDate(0, 0, -21) // 4 weeks back
	e := lastSunday.AddDate(0, 0, 1)   // Monday 00:00 (end-exclusive)

	fmt.Println("------_>", ymd(s), ymd(e))
	return ymd(s), ymd(e)
}

func ymd(t time.Time) string {
	return t.Format("2006-01-02")
}

func weekStartAtLocal(now time.Time, weekStart time.Weekday) time.Time {
	n := now.In(time.Local).Truncate(24 * time.Hour)
	offset := (int(n.Weekday()) - int(weekStart) + 7) % 7
	return n.AddDate(0, 0, -offset)
}
