package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/bmi", bmihandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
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
	fmt.Fprintf(w, "あなたのBMIは **%.2f** です。", bmi)
}
