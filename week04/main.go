package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func infoHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Format("15:04:05")
	userAgent := r.Header.Get("User-Agent")
	fmt.Println(w, "今の時刻は%sで、利用しているブラウザは%sです", now, userAgent)
}
func main() {

	fmt.Println("Week 04 課題")
	http.HandleFunc("/webfortune", infoHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
