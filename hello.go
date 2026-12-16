package main

import (
	"fmt"
	"reflect"
)

type Age int

type person struct {
	Name string `json:"name"`
	Age  Age    `json:"age"`
}

func main() {
	showTypeAndValue()
	showFields()
	showChanges()
	showNil()
}

func showTypeAndValue() {
	var input any = Age(41)
	typ := reflect.TypeOf(input)
	value := reflect.ValueOf(input)

	fmt.Println(typ.Name(), typ.Kind(), value.Int()) // Age int 41
	fmt.Println(typ == reflect.TypeOf(41))           // false
	fmt.Printf("%T %T\n", value, value.Interface())  // reflect.Value main.Age
}

func showFields() {
	user := person{Name: "Tom", Age: 41}
	value := reflect.ValueOf(user)
	typ := value.Type()

	fmt.Println(value)                            // {Tom 41}
	fmt.Println(typ, typ.Name(), typ.Kind())      // main.person person struct
	fmt.Println(typ.NumField(), value.NumField()) // 2 2
	for i := 0; i < value.NumField(); i++ {
		field := typ.Field(i)
		fmt.Println(field.Name, field.Type, value.Field(i))
		// Name string Tom
		// Age main.Age 41
	}
	fmt.Println(typ.Field(0).Tag.Get("json"))         // name
	fmt.Println(value.FieldByName("Email").IsValid()) // false
}

func showChanges() {
	user := person{Name: "Tom", Age: 41}
	copyField := reflect.ValueOf(user).FieldByName("Age")
	originalField := reflect.ValueOf(&user).Elem().FieldByName("Age")

	fmt.Println(copyField.CanSet(), originalField.CanSet()) // false true
	originalField.SetInt(42)
	fmt.Println(user.Age) // 42

	userWithPrivateField := struct{ age int }{age: 41}
	privateField := reflect.ValueOf(&userWithPrivateField).Elem().Field(0)
	fmt.Println(privateField.CanSet(), privateField.CanInterface()) // false false
}

func showNil() {
	var empty any
	var pointer *person

	fmt.Println(reflect.TypeOf(empty), reflect.ValueOf(empty).IsValid()) // <nil> false
	value := reflect.ValueOf(pointer)
	fmt.Println(value.IsValid(), value.IsNil(), value.Elem().IsValid()) // true true false
}
