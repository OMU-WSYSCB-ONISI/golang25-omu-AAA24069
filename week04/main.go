package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 04 課題")
	http.HandleFunc("/info", infohandler)


}
func infohandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	currentTime := time.Now().In(jst).Format("15:04")
	userAgent := r.Header.Get("User-Agent")

	fmt.Fprintf(w, "今の時刻は %s で，利用しているブラウザは %s です", currentTime, userAgent)
}
