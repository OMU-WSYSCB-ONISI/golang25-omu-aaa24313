package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {

	http.HandleFunc("/webfortune", webfortunehandler)

	fmt.Println("Week 03 課題")
	http.ListenAndServe(":8080", nil)
}

func webfortunehandler(w http.ResponseWriter, r *http.Request) {
	fortunes := []string{"大吉", "中吉", "吉", "凶"}
	rand.Seed(time.Now().UnixNano())
	result := fortunes[rand.Intn(len(fortunes))]
	fmt.Fprintf(w, "今の運勢は%sです", result)
}
