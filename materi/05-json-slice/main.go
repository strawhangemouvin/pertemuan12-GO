package main

import (
	"encoding/json"
	"fmt"
)

type Produk struct {
	Nama  string `json:"nama"`
	Harga int    `json:"harga"`
	Stok  int    `json:"stok"`
}

func main() {
	teks := `[
		{"nama": "Pensil", "harga": 3000, "stok": 40},
		{"nama": "Buku", "harga": 8000, "stok": 15}
	]`
	var daftar []Produk
	if err := json.Unmarshal([]byte(teks), &daftar); err != nil {
		fmt.Println("JSON salah:", err)
		return
	}
	total := 0
	for _, p := range daftar {
		total += p.Harga * p.Stok
	}
	fmt.Println("jumlah produk:", len(daftar))
	fmt.Println("nilai stok:", total)
	fmt.Println(daftar)
}