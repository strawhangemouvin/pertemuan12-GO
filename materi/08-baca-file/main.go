package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	_, err := os.ReadFile("tidak-ada.txt")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("file belum ada, mulai dari kosong")
	} else if err != nil {
		fmt.Println("gagal membaca:", err)
		return
	}

	salam := []byte("halo dari file")
	if err := os.WriteFile("salam.txt", salam, 0644); err != nil {
		fmt.Println("gagal menulis:", err)
		return
	}

	isi, err := os.ReadFile("salam.txt")
	if err != nil {
		fmt.Println("gagal membaca:", err)
		return
	}
	fmt.Println(string(isi))

	


}