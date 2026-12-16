package main

import (
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Product struct {
	ID      bson.ObjectID `bson:"_id,omitempty"`
	Model   string        `bson:"model"`
	Company string        `bson:"company"`
	Price   int32         `bson:"price"`
}

func main() {
	product := Product{Model: "iPhone 8", Company: "Apple", Price: 64567}
	document, err := bson.Marshal(product)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Есть _id:", !bson.Raw(document).Lookup("_id").IsZero()) // Есть _id: false

	var decoded Product
	if err := bson.Unmarshal(document, &decoded); err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Model, decoded.Company, decoded.Price) // iPhone 8 Apple 64567

	filter := bson.M{"price": bson.M{"$gt": int32(50000)}}
	filterJSON, err := bson.MarshalExtJSON(filter, false, false)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Фильтр: %s\n", filterJSON) // Фильтр: {"price":{"$gt":50000}}
}
