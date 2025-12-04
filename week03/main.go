package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
)

func main() {
	fmt.Println("Week 03 課題")

	http.HandleFunc("/webfortune", fortunehandler)

	log.Fatal(http.ListenAndServe(":8080", nil)) // これでOK
}

func fortunehandler(w http.ResponseWriter, r *http.Request) {
	fortunes := []string{"大吉", "中吉", "吉", "凶"}
	result := fortunes[rand.Intn(len(fortunes))]

	fmt.Fprintf(w, "今日の運勢は %s です", result)
}
