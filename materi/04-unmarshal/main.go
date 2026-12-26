package main

import (
	"encoding/json"
	"fmt"
)

type Mahasiswa struct {
	Nama string  `json:"nama"`
	NIM  string  `json:"nim"`
	IPK  float64 `json:"ipk"`
}

func main() {
	teks := `{"nama":"Budi","nim":"2301002","ipk":3.4}`
	var m Mahasiswa
	err := json.Unmarshal([]byte(teks), &m)
	if err != nil {
		fmt.Println("JSON salah:", err)
		return
	}
	fmt.Println(m.Nama, m.NIM, m.IPK)
	fmt.Printf("%+v\n", m)// untuk menampilkan field beserta value-nya
}