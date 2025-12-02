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
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/enq", enqhandler)
	http.HandleFunc("/fdump", fdump)
	http.HandleFunc("/cal00", cal00handler)
	http.HandleFunc("/cal01", calpmhandler)
	http.HandleFunc("/sum", sumhandler)
	http.HandleFunc("/bmi", bmihandler)
	http.HandleFunc("/cal02", cal02handler)
	http.HandleFunc("/average", averagehandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func fdump(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// フォームはマップとして利用でき以下で内容を確認できる．
	for k, v := range r.Form {
		fmt.Printf("%v : %v\n", k, v)
	}
}

func enqhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// r.FormValue("name")として，フォーム中name欄の値を得る
	fmt.Fprintln(w, r.FormValue("name")+"さん，ご協力ありがとうございます.\n年齢は"+r.FormValue("age")+"で，性別は"+r.FormValue("gend")+"で，出身地は"+r.FormValue("birthplace")+"ですね")
}

func cal00handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	price, _ := strconv.Atoi(r.FormValue("price"))
	num, _ := strconv.Atoi(r.FormValue("num"))
	fmt.Fprint(w, "合計金額は ")
	fmt.Fprintln(w, price*num)
}

func calpmhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	}
}

func sumhandler(w http.ResponseWriter, r *http.Request) {
	var sum, tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	tokuten := strings.Split(r.FormValue("dd"), ",")
	fmt.Println(tokuten)
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		sum += tt
	}
	fmt.Fprintln(w, sum)
	fmt.Println(sum)
}

func bmihandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
		return
	}

	heightStr := r.FormValue("height")
	weightStr := r.FormValue("weight")

	height_cm_int, _ := strconv.Atoi(heightStr)
	weight_kg_int, _ := strconv.Atoi(weightStr)

	height_cm := float64(height_cm_int)
	weight_kg := float64(weight_kg_int)

	height_m := height_cm / 100.0

	bmi := weight_kg / (height_m * height_m)

	fmt.Fprint(w, "身長:", height_cm_int, "cm, 体重:", weight_kg_int, "kg\n")
	fmt.Fprintf(w, "あなたのBMIは%.2fです。", bmi)
}
func cal02handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal02") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case "×":
		fmt.Fprintln(w, x*y)
	case "÷":
		if y == 0 {
			fmt.Fprintln(w, "エラー: 0で割ることはできません。")
			return
		}
		fmt.Fprintln(w, x/y)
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
