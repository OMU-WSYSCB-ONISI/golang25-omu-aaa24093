package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください
	http.HandleFunc("/webfortune", fortunehandler)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("エラー: %v\n", err)
	}
}

var fortunes = []string{"大吉", "中吉", "吉", "小吉", "末吉", "凶", "大凶"}

func fortunehandler(w http.ResponseWriter, r *http.Request) {
	seed := time.Now().UnixNano()
	source := rand.NewSource(seed)
	d := rand.New(source)
	randomIndex := d.Intn(len(fortunes))
	result := fortunes[randomIndex]
	response := fmt.Sprintf("今日の運勢は「%s」です", result)
	fmt.Fprint(w, response)
}
