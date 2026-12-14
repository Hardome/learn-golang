package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	resp, err := http.Get("https://example.com/")
	if err != nil {
		log.Fatal("GET: ", err)
	}
	defer resp.Body.Close()

	fmt.Println(resp.Status)
	// Копируем только тело ответа, по мере поступления данных.
	if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
		log.Print("чтение тела ответа: ", err)
	}
}
