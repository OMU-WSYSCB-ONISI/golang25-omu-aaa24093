package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/", infohandler)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("エラー: %v\n", err)
	}
}

func infohandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	fmt.Fprintln(w, "今の時刻は", (time.Now().In(jst)).Format("2006年01月02日 15:04:05"), "で")
	userAgent := r.Header.Get("User-Agent")
	response := fmt.Sprintf("利用しているブラウザは\n\n%s\n\nですね", userAgent)
	fmt.Fprint(w, response)
}
