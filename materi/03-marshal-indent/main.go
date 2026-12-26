package main

import (
	"encoding/json"
	"fmt"
)

type Produk struct {
	Nama  string   `json:"nama"`
	Harga int      `json:"harga"`
	Tag   []string `json:"tag"`
}

func main() {
	p := Produk{"Buku Tulis", 8000, []string{"alat tulis", "sekolah"}}
	data, err := json.MarshalIndent(p, "*", "  ")// ""=indent, "  "=spasi
	if err != nil {
		fmt.Println("gagal:", err)
		return
	}
	fmt.Println(string(data))
}