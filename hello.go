package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	const resourceURL = "https://example.com/"
	client := &http.Client{Timeout: 6 * time.Second}

	firstResponse, err := client.Get(resourceURL)
	if err != nil {
		log.Print("GET: ", err)
		return
	}
	fmt.Println("Get:", firstResponse.Status)
	// Дочитываем и закрываем тело до следующего запроса.
	_, readErr := io.Copy(io.Discard, firstResponse.Body)
	firstResponse.Body.Close()
	if readErr != nil {
		log.Print("чтение тела ответа: ", readErr)
		return
	}

	req, err := http.NewRequest(http.MethodGet, resourceURL, nil)
	if err != nil {
		log.Print("создание запроса: ", err)
		return
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", "learn-golang/1.0")

	resp, err := client.Do(req)
	if err != nil {
		log.Print("отправка запроса: ", err)
		return
	}
	defer resp.Body.Close()

	// Статусы и содержимое страницы зависят от сервера.
	fmt.Println("Do:", resp.Status)
	if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
		log.Print("вывод тела ответа: ", err)
	}
}
