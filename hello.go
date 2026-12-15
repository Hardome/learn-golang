package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("создание пула: %w", err)
	}
	defer db.Close()
	// У каждого соединения с :memory: своя база.
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		return fmt.Errorf("проверка соединения: %w", err)
	}

	_, err = db.Exec(`CREATE TABLE products (
		id INTEGER PRIMARY KEY,
		model TEXT NOT NULL,
		company TEXT NOT NULL,
		price INTEGER NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("создание таблицы: %w", err)
	}

	const company = "Apple"
	result, err := db.Exec(
		"INSERT INTO products (model, company, price) VALUES (?, ?, ?), (?, ?, ?)",
		"iPhone X", company, 72000, "iPhone 8", company, 55000,
	)
	if err != nil {
		return fmt.Errorf("добавление товаров: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("количество добавленных строк: %w", err)
	}
	lastID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("ID последней вставки: %w", err)
	}
	fmt.Printf("Добавлено строк: %d. ID последнего товара: %d\n", affected, lastID)

	rows, err := db.Query(
		"SELECT id, model, price FROM products WHERE company = ? ORDER BY id", company,
	)
	if err != nil {
		return fmt.Errorf("запрос списка товаров: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, price int64
		var model string
		if err := rows.Scan(&id, &model, &price); err != nil {
			return fmt.Errorf("чтение строки: %w", err)
		}
		fmt.Println(id, model, price)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("чтение списка товаров: %w", err)
	}

	// После обхода Rows соединение свободно. Ищем добавленный товар и отсутствующий ID.
	for _, id := range []int64{lastID, 0} {
		var model string
		err := db.QueryRow("SELECT model FROM products WHERE id = ?", id).Scan(&model)
		switch err {
		case nil:
			fmt.Printf("Товар %d: %s\n", id, model)
		case sql.ErrNoRows:
			fmt.Printf("Товар %d не найден\n", id)
		default:
			return fmt.Errorf("поиск товара %d: %w", id, err)
		}
	}
	return nil
}
