package main

import "fmt"

type Reader interface {
	Read() string
}

type Writer interface {
	Write(text string)
}

type File struct {
	text string
}

func (f File) Read() string {
	return f.text
}

func (f *File) Write(text string) {
	f.text = text
}

type ValueFile struct {
	text string
}

func (f ValueFile) Write(text string) {
	f.text = text
	fmt.Println(f.text)
}

var (
	_ Reader = File{}
	_ Reader = (*File)(nil)
	_ Writer = (*File)(nil)
)

func readData(reader Reader) {
	fmt.Println(reader.Read())
}

func writeData(writer Writer, text string) {
	writer.Write(text)
}

func main() {
	readThroughInterface()
	writeThroughInterface()
	writeFromMap()
}

func readThroughInterface() {
	file := File{text: "Hello Go"}
	readData(file)  // Hello Go
	readData(&file) // Hello Go

	var snapshot Reader = file
	var live Reader = &file
	file.text = "Новый текст"

	readData(snapshot) // Hello Go
	readData(live)     // Новый текст
}

func writeThroughInterface() {
	valueFile := ValueFile{text: "Исходный текст"}
	writeData(&valueFile, "Hello Go") // Hello Go
	fmt.Println(valueFile.text)       // Исходный текст

	file := File{text: "Исходный текст"}
	writeData(&file, "Hello Go")
	fmt.Println(file.text) // Hello Go

	// writeData(file, "Hello Go") // Ошибка компиляции. У File нет Write в наборе методов.
	file.Write("Прямой вызов") // Go использует адрес file как получатель.
	fmt.Println(file.text)     // Прямой вызов
}

func writeFromMap() {
	files := map[string]File{"notes": {text: "Исходный текст"}}
	// files["notes"].Write("Hello Go") // Ошибка компиляции. Элемент карты не адресуем.
	fmt.Println(files["notes"].Read()) // Исходный текст

	file := File{text: "Исходный текст"}
	filePointers := map[string]*File{"notes": &file}
	writeData(filePointers["notes"], "Hello Go")
	fmt.Println(file.text) // Hello Go
}
