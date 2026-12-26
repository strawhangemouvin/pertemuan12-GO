package main

import (
	"encoding/json"
	"fmt"
)

type Mahasiswa struct {
	Nama     string  `json:"nama"`
	NIM      string  `json:"nim"`
	IPK      float64 `json:"ipk"`
	Email    string  `json:"email,omitempty"`
	Password string  `json:"-"` // bagusnya pake hass, kalo pake enkrip&dekrip itu bagusnya buat configuration file, bukan buat data user
	catatan  string
}

func main() {
	m := Mahasiswa{
		Nama:     "Rina",
		NIM:      "2301001",
		IPK:      3.75,
		Password: "rahasia",
		catatan:  "pribadi",
	}
	data, err := json.Marshal(m)
	if err != nil {
		fmt.Println("gagal:", err)
		return
	}
	fmt.Println(string(data))
}