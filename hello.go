package main

import "fmt"

type Movable interface {
	move()
}

type Rectangle struct {
	x, y, width, height int
}

func (r Rectangle) move() {
	fmt.Println("Перемещаем прямоугольник")
}

type Circle struct {
	x, y, radius int
}

func (c Circle) move() {
	fmt.Println("Перемещаем круг")
}

type Point struct {
	x, y int
}

func demonstrateConcreteAssertions() {
	var shape Movable = Rectangle{x: 20, y: 10, width: 150, height: 100}

	rect, ok := shape.(Rectangle)
	fmt.Println(ok, rect) // true {20 10 150 100}

	circle, ok := shape.(Circle)
	fmt.Println(ok, circle) // false {0 0 0}

	if rect, ok := shape.(Rectangle); ok {
		fmt.Println(rect.width) // 150
	}

	fmt.Println(shape.(Rectangle).height) // 100
}

type Drawable interface {
	draw()
}

func (r Rectangle) draw() {
	fmt.Println("Рисуем прямоугольник")
}

func drawIfPossible(shape Movable) {
	if drawable, ok := shape.(Drawable); ok {
		drawable.draw()
	}
}

func demonstrateInterfaceAssertions() {
	drawIfPossible(Rectangle{}) // Рисуем прямоугольник

	var round Movable = Circle{}
	drawable, ok := round.(Drawable)
	fmt.Println(ok, drawable == nil) // false true
}

func demonstrateNilAssertions() {
	var empty Movable
	_, ok := empty.(*Rectangle)
	fmt.Println(empty == nil, ok) // true false

	var pointer *Rectangle
	var shape Movable = pointer
	rect, ok := shape.(*Rectangle)
	fmt.Println(shape == nil, ok, rect == nil) // false true true

	_, ok = shape.(Rectangle)
	fmt.Println(ok) // false
}

func describeShape(shape any) {
	switch value := shape.(type) {
	case Rectangle:
		fmt.Printf("Прямоугольник %d × %d\n", value.width, value.height)
	case Circle:
		fmt.Printf("Круг с радиусом %d\n", value.radius)
	case *Rectangle:
		fmt.Printf("Указатель на Rectangle: nil = %t\n", value == nil)
	case Movable:
		fmt.Printf("Movable типа %T\n", value)
	case int, bool:
		fmt.Printf("Простое значение типа %T\n", value)
	case nil:
		fmt.Println("Nil-интерфейс")
	default:
		fmt.Printf("Неизвестный тип %T\n", value)
	}
}

func demonstrateTypeSwitch() {
	describeShape(Rectangle{width: 150, height: 100}) // Прямоугольник 150 × 100
	describeShape(Circle{radius: 70})                 // Круг с радиусом 70
	describeShape((*Rectangle)(nil))                  // Указатель на Rectangle: nil = true
	describeShape(&Circle{})                          // Movable типа *main.Circle
	describeShape(true)                               // Простое значение типа bool
	describeShape(nil)                                // Nil-интерфейс
	describeShape(Point{x: 20, y: 10})                // Неизвестный тип main.Point
}

func main() {
	demonstrateConcreteAssertions()
	demonstrateInterfaceAssertions()
	demonstrateNilAssertions()
	demonstrateTypeSwitch()
}
