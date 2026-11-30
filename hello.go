package main

import (
	"bytes"
	"fmt"
	"io"
)

type Vehicle interface {
	Move()
}

type Car struct{ Model string }
type Aircraft struct{ Model string }

func (c Car) Move()      { fmt.Println(c.Model, "едет") }
func (a Aircraft) Move() { fmt.Println(a.Model, "летит") }

func drive(vehicle Vehicle) {
	vehicle.Move()
}

type Movable interface {
	MoveX(distance int)
	MoveY(distance int)
}

type Rectangle struct{ X, Y int }

func (r *Rectangle) MoveX(delta int) { r.X += delta }
func (r *Rectangle) MoveY(delta int) { r.Y += delta }

var _ Movable = (*Rectangle)(nil)

type RouteError struct{}

func (*RouteError) Error() string { return "маршрут недоступен" }

func checkRoute(available bool) error {
	if available {
		return nil
	}
	return &RouteError{}
}

func main() {
	vehicleValues()
	methodSets()
	interfaceComposition()
	dynamicTypes()
	vehicleCollection()
	interfaceNil()
	interfaceEquality()
}

func vehicleValues() {
	var vehicle Vehicle
	fmt.Println(vehicle, vehicle == nil) // <nil> true

	car := Car{Model: "Tesla"}
	vehicle = car
	car.Model = "Volvo"

	vehicle.Move()              // Tesla едет
	fmt.Printf("%T\n", vehicle) // main.Car
	vehicle = Aircraft{Model: "Boeing"}
	vehicle.Move() // Boeing летит

	drive(Car{Model: "Tesla"})       // Tesla едет
	drive(Aircraft{Model: "Boeing"}) // Boeing летит
}

func methodSets() {
	rect := Rectangle{}
	rect.MoveX(2) // Go трактует вызов как (&rect).MoveX(2).

	// var movable Movable = rect // Ошибка компиляции: методы объявлены на *Rectangle.
	var movable Movable = &rect
	movable.MoveY(3)
	fmt.Println(rect.X, rect.Y) // 2 3
}

func interfaceComposition() {
	var stream io.ReadWriter = bytes.NewBufferString("Go")
	var reader io.Reader = stream
	fmt.Printf("%T\n", reader) // *bytes.Buffer
}

func dynamicTypes() {
	var value any = 125
	fmt.Printf("%T %v\n", value, value) // int 125

	value = "Tom"
	fmt.Printf("%T %v\n", value, value) // string Tom

	name, ok := value.(string)
	fmt.Println(name, ok) // Tom true

	id, ok := value.(int)
	fmt.Println(id, ok) // 0 false

	switch current := value.(type) {
	case string:
		fmt.Println(len(current)) // 3
	case int:
		fmt.Println(current + 1)
	case nil:
		fmt.Println("нет значения")
	default:
		fmt.Printf("неизвестный тип %T\n", current)
	}
}

func vehicleCollection() {
	vehicles := []Vehicle{
		Car{Model: "Tesla"},
		Car{Model: "Volvo"},
		Aircraft{Model: "Boeing"},
	}
	for _, vehicle := range vehicles {
		drive(vehicle)
	}
	// Tesla едет
	// Volvo едет
	// Boeing летит
}

func interfaceNil() {
	var car *Car
	var vehicle Vehicle = car

	fmt.Println(car == nil, vehicle == nil) // true false
	fmt.Printf("%T\n", vehicle)             // *main.Car

	pointer, ok := vehicle.(*Car)
	fmt.Println(pointer == nil, ok) // true true

	var routeErr *RouteError
	var err error = routeErr
	fmt.Println(err == nil)              // false
	fmt.Println(checkRoute(true) == nil) // true
	fmt.Println(checkRoute(false))       // маршрут недоступен
}

func interfaceEquality() {
	var number any = 7
	fmt.Println(number == any(7), number == any(int64(7))) // true false

	var list any = []int{7}
	fmt.Println(list == nil, list == number) // false false

	// _ = list == any([]int{7}) // Паника: общий динамический тип []int несравним.
}
