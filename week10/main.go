package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
)
const saveFile = "public/memo.txt" // データファイルの保存先


func main() {
	// Week 10: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 10 課題")

	// 以下に実装してください
{
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}
}

func hellohandler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func memo(w http.ResponseWriter, r *http.Request) {
	// データファイルを開く
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("ここにメモを記入してください。")
	}
	// HTMLのフォームを返す
	htmlText := html.EscapeString(string(text))
	s := "<html>" +
	"<style>textarea { width:99%; height:200px; }</style>" +
	"<form method='get' action='/mwrite'>" +
	"<textarea name='text'>" + htmlText + "</textarea>" +
	"<input type='submit' value='保存' /></form></html>"
	w.Write([]byte(s))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	// 投稿されたフォームを解析
	r.ParseForm()
	if len(r.Form["text"]) == 0 { // 値が書き込まれてない時
		w.Write([]byte("フォームから投稿してください。"))
		return
	}
	text := r.Form["text"][0]

	//ファイルを追記できるようにする
	f,err :=os.OpenFile(saveFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
if err != nil{
	w.Write([]byte("ファイルを開けませんでした。"))
	return
}
defer f.Close()

//1メモを1行として保存
f.WriteString(text + "\n")

http.Redirect(w, r, "/memo", 301)
}
