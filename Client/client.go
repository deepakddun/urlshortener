package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {

	person := Person{"Deepak", 30}
	jsonBytes, _ := json.Marshal(person)
	fmt.Println(jsonBytes)
	http.Post("http://localhost:8080", "application/json", bytes.NewBuffer(jsonBytes))
}
