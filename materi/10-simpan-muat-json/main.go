package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const namaFile = "kontak.json"

type Kontak struct {
	Nama    string `json:"nama"`
	Telepon string `json:"telepon"`
}

func muat() ([]Kontak, error) {
	isi, err := os.ReadFile(namaFile)
	if errors.Is(err, os.ErrNotExist) {
		return []Kontak{}, nil
	}
	if err != nil {
		return nil, err
	}

	var daftar []Kontak
	err = json.Unmarshal(isi, &daftar)
	return daftar, err
}

func simpan(daftar []Kontak) error {
	isi, err := json.MarshalIndent(daftar, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(namaFile, isi, 0644)
}

func main() {
	daftar, err := muat()
	if err != nil {
		fmt.Println("gagal memuat:", err)
		return
	}

	daftar = append(daftar, Kontak{
		Nama:    fmt.Sprintf("Kontak ke-%d", len(daftar)+1),
		Telepon: "0812-000",
	})

	if err := simpan(daftar); err != nil {
		fmt.Println("gagal menyimpan:", err)
		return
	}

	fmt.Println("jumlah kontak:", len(daftar))
	for _, k := range daftar {
		fmt.Println(k.Nama, k.Telepon)
	}
}