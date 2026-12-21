package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"text/tabwriter"
	"time"
)

const (
	reportDays        = 10 // number of days shown in the table (today included)
	reportColumnWidth = 8
)

/* Commands */

func Report() {

	clearScreen()

	foods, err := LoadFood(Foods)
	if err != nil {
		fmt.Printf("LoadFood: %v\n", err)
	}

	logs, err := LoadLog(Logs)
	if err != nil {
		fmt.Printf("LoadLog: %v\n", err)
	}

	today := time.Now()
	printWeek(os.Stdout, foods, logs, today)

	fmt.Println()
	printStreak(os.Stdout, foods, logs, today)

	fmt.Println()
	printMonths(os.Stdout, foods, logs, today)

	fmt.Println()
	printToday(os.Stdout, foods, logs, today)
}

func printWeek(out io.Writer, foods []Food, entries []Log, today time.Time) {
	fmt.Fprintln(out, Bold+fmt.Sprintf("Last %d days", reportDays)+Reset)

	fmt.Fprintf(out, "%-*s%*s%*s%*s%*s%*s%*s%*s\n", 6, "Date",
		reportColumnWidth, "kcal", reportColumnWidth, "Protein", reportColumnWidth, "Carbs", reportColumnWidth, "Fat", reportColumnWidth, "Fiber", reportColumnWidth, "Sugar", reportColumnWidth, "Salt")
	var all []Log // every entry of the rows below, for the total
	for i := reportDays - 1; i >= 0; i-- {
		day := today.AddDate(0, 0, -i)
		date := day.Format("Mon 02")

		list := logsOn(entries, day)
		all = append(all, list...)
		if len(list) == 0 {
			fmt.Fprintf(out, "%-*s%s\n", 6, date, strings.Repeat(fmt.Sprintf("%*s", reportColumnWidth, "-"), 7))
			continue
		}
		t := sumEntries(foods, list)
		c := levelsOf(t)
		fmt.Fprintf(out, "%-*s%s%s%s%s%s%s%s\n", 6, date,
			cell(c.Kcal, fmt.Sprintf("%.0f", t.Kcal)),
			cell(c.Protein, fmt.Sprintf("%.1f", t.Protein)),
			cell(c.Carbs, fmt.Sprintf("%.1f", t.Carbs)),
			cell(c.Fat, fmt.Sprintf("%.1f", t.Fat)),
			cell(c.Fiber, fmt.Sprintf("%.1f", t.Fiber)),
			cell(c.Sugar, fmt.Sprintf("%.1f", t.Sugar)),
			cell(c.Salt, fmt.Sprintf("%.1f", t.Salt)))
	}

	total := sumEntries(foods, all)
	fmt.Fprintln(out, strings.Repeat("-", 6+7*reportColumnWidth))
	kcalColor := levelColor(total.Kcal, 0, 2200*reportDays, 3100*reportDays)
	fmt.Fprintf(out, "%s%-*s%s%*.0f%s%s%*.1f%*.1f%*.1f%*.1f%*.1f%*.1f%s\n", Bold, 6, "Total",
		kcalColor, reportColumnWidth, total.Kcal, Reset, Bold,
		reportColumnWidth, total.Protein, reportColumnWidth, total.Carbs, reportColumnWidth, total.Fat,
		reportColumnWidth, total.Fiber, reportColumnWidth, total.Sugar, reportColumnWidth, total.Salt, Reset)
}

func printToday(out io.Writer, foods []Food, entries []Log, today time.Time) {
	fmt.Fprintln(out, Bold+"Today, "+today.Format("Mon 02 Jan 2006")+Reset)

	list := logsOn(entries, today)
	if len(list) == 0 {
		fmt.Fprintln(out, "Nothing logged today.")
		return
	}

	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "Time\tFood\tGrams\tkcal\t")
	for _, e := range list {
		clock := e.Time.Local().Format("15:04")
		f, ok := findFood(foods, e.Food)
		if !ok {
			fmt.Fprintf(w, "%s\t%s\t%.0f\t?\t\n", clock, e.Food, e.Grams)
			continue
		}
		var t Totals
		t.add(f, e.Grams)
		fmt.Fprintf(w, "%s\t%s\t%.0f\t%.0f\t\n", clock, e.Food, e.Grams, t.Kcal)
	}
	w.Flush()

	total := sumEntries(foods, list)
	fmt.Fprintln(out)

	c := levelsOf(total)
	fmt.Fprintf(out, "  Calories %s%7.0f kcal%s (3100) \n", c.Kcal, total.Kcal, Reset)
	fmt.Fprintf(out, "  Protein    %s%7.2f g%s (180)\n", c.Protein, total.Protein, Reset)
	fmt.Fprintf(out, "  Carbs      %s%7.2f g%s (300)\n", c.Carbs, total.Carbs, Reset)
	fmt.Fprintf(out, "  Fat        %s%7.2f g%s (90)\n", c.Fat, total.Fat, Reset)
	fmt.Fprintf(out, "  Fiber      %s%7.2f g%s (50)\n", c.Fiber, total.Fiber, Reset)
	fmt.Fprintf(out, "  Free Sugar %s%7.2f g%s (50)\n", c.Sugar, total.Sugar, Reset)
	fmt.Fprintf(out, "  Salt       %s%7.2f g%s (5)\n", c.Salt, total.Salt, Reset)
}

func printMonths(out io.Writer, foods []Food, entries []Log, today time.Time) {

	const reportMonths = 5 // number of months shown (current month included)

	var monthNames = [...]string{
		"jaanuar", "veebruar", "märts", "aprill", "mai", "juuni",
		"juuli", "august", "september", "oktoober", "november", "detsember",
	}

	fmt.Fprintln(out, Bold+fmt.Sprintf("Green / yellow / red days, last %d months", reportMonths)+Reset)

	y, m, _ := today.Local().Date()

	// find the first logged day
	start := today
	for _, e := range entries {
		if e.Time.Before(start) {
			start = e.Time
		}
	}

	for i := reportMonths - 1; i >= 0; i-- {
		// time.Date normalizes months below 1 into the previous year
		first := time.Date(y, m-time.Month(i), 1, 12, 0, 0, 0, time.Local)
		daysInMonth := first.AddDate(0, 1, -1).Day()

		green, yellow, red := 0, 0, 0
		for d := 0; d < daysInMonth; d++ {
			day := first.AddDate(0, 0, d)

			if day.After(today) && !sameDay(day, today) {
				break // future days
			}
			if day.Before(start) && !sameDay(day, start) {
				continue // before you started logging
			}

			// a day with nothing logged sums to 0 kcal, so it counts as green
			switch levelsOf(sumEntries(foods, logsOn(entries, day))).Kcal {
			case Bold + Red:
				red++
			case Bold + Yellow:
				yellow++
			default:
				green++
			}
		}

		fmt.Fprintf(out, "  %-10s %s%2d%s  %s%2d%s  %s%2d%s  /%d\n",
			monthNames[first.Month()-1],
			Bold+Green, green, Reset,
			Bold+Yellow, yellow, Reset,
			Bold+Red, red, Reset,
			daysInMonth)
	}
}

/* Helper functions */

type Totals struct {
	Kcal, Protein, Carbs, Fat, Fiber, Sugar, Salt float64
}

func (t *Totals) add(f Food, grams float64) {
	k := grams / 100
	t.Kcal += f.Kcal * k
	t.Protein += f.Protein * k
	t.Carbs += f.Carbs * k
	t.Fat += f.Fat * k
	t.Fiber += f.Fiber * k
	t.Sugar += f.Sugar * k
	t.Salt += f.Salt * k
}

func sumEntries(foods []Food, entries []Log) Totals {
	var total Totals
	for _, e := range entries {
		f, _ := findFood(foods, e.Food)

		total.add(f, e.Grams)
	}
	return total
}

func cell(color, text string) string {
	return color + fmt.Sprintf("%*s", reportColumnWidth, text) + Reset
}

type Levels struct{ Kcal, Protein, Carbs, Fat, Fiber, Sugar, Salt string }

func levelsOf(t Totals) Levels {
	return Levels{
		Kcal:    levelColor(t.Kcal, 0, 2200, 3100),
		Protein: levelColor(t.Protein, 85, 150, 180),
		Carbs:   levelColor(t.Carbs, 50, 150, 300),
		Fat:     levelColor(t.Fat, 45, 75, 90),
		Fiber:   levelColor(t.Fiber, 25, 41, 50),
		Sugar:   levelColor(t.Sugar, 0, 25, 50),
		Salt:    levelColor(t.Salt, 0, 4, 5),
	}
}

func levelColor(v, greenFrom, yellowFrom, redFrom float64) string {
	switch {
	case v > redFrom:
		return Bold + Red
	case v > yellowFrom:
		return Bold + Yellow
	case v >= greenFrom:
		return Bold + Green
	default:
		return Reset
	}
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Local().Date()
	by, bm, bd := b.Local().Date()
	return ay == by && am == bm && ad == bd
}

func logsOn(logs []Log, day time.Time) []Log {
	var out []Log
	for _, e := range logs {
		if sameDay(e.Time, day) {
			out = append(out, e)
		}
	}
	return out
}

func clearScreen() {

	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error clearing screen:", err)
	}
}

func isGreenDay(foods []Food, list []Log) bool {
	if len(list) == 0 {
		return false // nothing logged doesn't count
	}
	return levelsOf(sumEntries(foods, list)).Kcal == Bold+Green
}
