package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const CalWidth = 21 // 7 cells of 3 characters

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func PrintCalendar(year int, month time.Month, mark int) {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	days := daysInMonth(year, month)

	title := fmt.Sprintf("%s %d", month, year)
	padding := (CalWidth - len(title)) / 2
	fmt.Println(strings.Repeat(" ", padding) + title)
	fmt.Println(" Mo Tu We Th Fr Sa Su")

	// Go numbers Sunday as 0. Our first column is Monday.
	offset := (int(first.Weekday()) + 6) % 7
	fmt.Print(strings.Repeat("   ", offset))

	for day := 1; day <= days; day++ {
		cell := strconv.Itoa(day)
		if day == mark {
			cell = "*" + cell
		}
		fmt.Printf("%3s", cell)

		if (offset+day)%7 == 0 || day == days {
			fmt.Println()
		}
	}
}

func CountDays(year int, month time.Month) (workdays, weekend int) {
	days := daysInMonth(year, month)
	for day := 1; day <= days; day++ {
		date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		switch date.Weekday() {
		case time.Saturday, time.Sunday:
			weekend++
		default:
			workdays++
		}
	}
	return workdays, weekend
}

func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()

	workdays, weekend := CountDays(2026, time.September)
	fmt.Printf("September 2026: %d workdays, %d weekend days\n", workdays, weekend)

	workdays, weekend = CountDays(2027, time.February)
	fmt.Printf("February 2027: %d workdays, %d weekend days\n", workdays, weekend)
}
