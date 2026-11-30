package main

import "fmt"

type Movable interface {
	move()
}

type Drawable interface {
	draw()
}

type Rectangle struct {
	width, height int
}

func (r Rectangle) move() {
	fmt.Println("Перемещаем прямоугольник")
}

func (r Rectangle) draw() {
	fmt.Println("Рисуем прямоугольник")
}

func (r Rectangle) area() int {
	return r.width * r.height
}

func moveObject(obj Movable) {
	obj.move()
}

func drawObject(obj Drawable) {
	obj.draw()
}

func demonstrateRectangle() {
	rect := Rectangle{width: 3, height: 4}
	moveObject(rect)         // Перемещаем прямоугольник
	drawObject(rect)         // Рисуем прямоугольник
	fmt.Println(rect.area()) // 12

	var movable Movable = rect
	var drawable Drawable = rect
	movable.move()  // Перемещаем прямоугольник
	drawable.draw() // Рисуем прямоугольник
}

type Reader interface {
	read() string
}

type Writer interface {
	write(string)
}

type ReaderWriter interface {
	Reader
	Writer
}

type TextBuffer struct {
	text string
}

func (b *TextBuffer) read() string {
	return b.text
}

func (b *TextBuffer) write(text string) {
	b.text = text
}

func writeAndRead(stream ReaderWriter, text string) string {
	stream.write(text)
	return stream.read()
}

type ReaderWriterWithMethod interface {
	Reader
	write(string)
}

func writeToStream(writer Writer, text string) {
	writer.write(text)
}

func demonstrateTextBuffer() {
	var buffer TextBuffer
	buffer.write("Черновик")
	fmt.Println(buffer.read()) // Черновик

	fmt.Println(writeAndRead(&buffer, "Привет, Go!")) // Привет, Go!
	fmt.Println(buffer.read())                        // Привет, Go!

	var stream ReaderWriter = &buffer
	var reader Reader = stream
	var writer Writer = stream

	writer.write("Обновлено")
	fmt.Println(reader.read()) // Обновлено

	var mixed ReaderWriterWithMethod = stream
	writeToStream(mixed, "Новая строка")
	stream = mixed
	fmt.Println(stream.read()) // Новая строка
}

func main() {
	demonstrateRectangle()
	demonstrateTextBuffer()
}
