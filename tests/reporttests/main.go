package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	_ "modernc.org/sqlite"

	"github.com/zwinslett/hotlog/egress"
	"github.com/zwinslett/hotlog/report"
)

func main() {
	db, err := sql.Open("sqlite", "hotlog.db")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()

	reader := egress.NewReader(db)

	pbLaps, err := reader.GetAllPBs()
	if err != nil {
		log.Fatal(err)
	}

	weeklyLaps, err := reader.GetTimeBasedLaps(30)
	if err != nil {
		log.Fatal(err)
	}

	periodSummary := report.GenerateReport(weeklyLaps, "Monthly", pbLaps)

	b, err := json.MarshalIndent(periodSummary, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	stringifiedReport := report.ReportToString(periodSummary)
	fmt.Println(stringifiedReport)
}
