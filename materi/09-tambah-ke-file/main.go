package main

import (
	"fmt"
	"os"
	"time"
)

func catatLog(pesan string) error {
	f, err := os.OpenFile("aktivitas.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644) // bagus digunain buat log, karena bisa menambahkan data ke file yang sudah ada (tidak menimpa data lama)
	if err != nil {
		return err
	}
	defer f.Close()

	waktu := time.Now().Format("2006-01-02 15:04:05")//15=jam, 04=menit, 05=detik, bisa diganti posisi nya tapi angka nya tetap itu
	// format waktu 24 jam, bisa juga pake "2006-01-02 15:04:05" untuk menampilkan tanggal dan waktu
	_, err = fmt.Fprintf(f, "%s %s\n", waktu, pesan)
	return err
}

func main() {
	if err := catatLog("program dimulai"); err != nil {
		fmt.Println("gagal:", err)
		return
	}
	if err := catatLog("data disimpan"); err != nil {
		fmt.Println("gagal:", err)
		return
	}

	isi, err := os.ReadFile("aktivitas.log")
	if err != nil {
		fmt.Println("gagal baca:", err)
		return
	}
	fmt.Print(string(isi))
}