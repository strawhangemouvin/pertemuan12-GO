package main

import (
	"encoding/json"
	"fmt"
)

type Mahasiswa struct {
	Nama  string
	NIM   string
	IPK   float64
	Aktif bool
	//tambahan
	Umur int
}

func main() {
	m := Mahasiswa{"Rina", "2301001", 3.75, true, 20}
	n := Mahasiswa{Umur: 20}
	data, err := json.Marshal(m)
	if err != nil {
		fmt.Println("gagal:", err)
		return
	}
	fmt.Println(string(data)) // JSON string {"Nama":"Rina","NIM":"2301001","IPK":3.75,"Aktif":true}
	fmt.Println(data)         // byte slice

	data1, _ := json.Marshal(n)
	fmt.Println(data1)

	fmt.Printf("Tipe m: %T\n", m)                       // main.Mahasiswa
	fmt.Printf("Tipe data: %T\n", data)                 // []uint8 (alias dari []byte)
	fmt.Printf("Tipe string(data): %T\n", string(data)) // string
	fmt.Printf("Tipe data1: %T\n", data1)               // []uint8
	fmt.Printf("Tipe m.IPK: %T\n", m.IPK)               // float64
	fmt.Printf("Tipe m.Umur: %T\n", m.Umur)             // int
}
