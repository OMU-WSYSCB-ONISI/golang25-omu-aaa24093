package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/average", averagehandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func averagehandler(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
		return
	}
	scoresStr := r.FormValue("scores")
	scoreList := strings.Split(scoresStr, ",")
	var totalScore int
	var count int

	distribution := make([]int, 11)

	for _, scoreItem := range scoreList {
		trimmedScoreItem := strings.TrimSpace(scoreItem)
		if trimmedScoreItem == "" {
			continue
		}
		score, err := strconv.Atoi(trimmedScoreItem)

		if err != nil {
			fmt.Fprintf(w, "エラー")
			continue
		}
		if score < 0 || score > 100 {
			fmt.Fprintf(w, "エラー")
			continue
		}
		totalScore += score
		count++
		bucketIndex := score / 10
		distribution[bucketIndex]++
	}

	if count > 0 {
		average := float64(totalScore) / float64(count)
		fmt.Fprintf(w, " 平均点:%.2f\n", average)

		for i, distCount := range distribution {
			var rangeLabel string
			if i == 10 {
				rangeLabel = "100点の人"
			} else {
				start := i * 10
				rangeLabel = fmt.Sprintf("%d点台の人", start)
			}
			fmt.Fprintf(w, "%s：%d人", rangeLabel, distCount)
		}

	} else {
		fmt.Fprintln(w, "有効なデータがありませんでした。")
	}
}
