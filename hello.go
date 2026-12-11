package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func main() {
	var source io.Reader = strings.NewReader("12345679010")

	var output bytes.Buffer
	var destination io.Writer = &output

	buf := make([]byte, 16)
	n, readErr := source.Read(buf)
	fmt.Println("Прочитано:", n, readErr) // Прочитано: 11 <nil>

	written, writeErr := destination.Write(buf[:n])
	fmt.Println("Записано:", written, writeErr) // Записано: 11 <nil>
	fmt.Println(output.String())                // 12345679010
}
