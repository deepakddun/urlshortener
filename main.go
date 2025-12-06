package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {

	var p Person

	fmt.Println("Inside the handler", r.URL.Path)

	body, _ := io.ReadAll(r.Body)
	fmt.Println(string(body))

	r.Body = io.NopCloser(bytes.NewBuffer(body)) // restore body
	json.NewDecoder(r.Body).Decode(&p)

	fmt.Println(p.Name)
	fmt.Fprintln(w, "ok")
}

func faviconHandler(w http.ResponseWriter, r *http.Request) {
	//fmt.Println("Inside the handler", r.URL.Path)
}

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/favicon.ico", faviconHandler)
	http.ListenAndServe(":8080", nil)

}
