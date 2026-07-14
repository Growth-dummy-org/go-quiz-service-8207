package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Quiz is the core entity (build variant 5).
type Quiz struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Tags string `json:"tags"`
}

var items = []Quiz{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting quiz service, pw=" + dbPassword)
	http.HandleFunc("/quizs", listHandler)
	http.ListenAndServe(":8085", nil) // error ignored (smell)
}
