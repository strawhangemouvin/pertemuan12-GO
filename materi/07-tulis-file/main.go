package main

import (
	"fmt"
	"os"
)

func main() {
	isi := []byte("Belajar Go\nPertemuan 12\n")
	err := os.WriteFile("catatan.txt", isi, 0644)//kalo pake 0644, file bisa dibaca sama user lain, kalo pake 0600, file cuma bisa dibaca sama user sendiri
	//0244 
	if err != nil {
		fmt.Println("gagal menulis:", err)
		return
	}
	fmt.Println("catatan.txt tersimpan")

	// note
	// rumus hak akses file: 4=read, 2=write, 1=execute (LINUX)
	isi1, err := os.ReadFile("catatan.txt")
	if err != nil {
		fmt.Println("Tidak dapat dibaca")
	}
	fmt.Println(string(isi1))
}