package main

import (
	"bukuapp/model"
	"bukuapp/storage"
	"errors"
	"fmt"
	"os"
)

func laporkan(aksi string, err error) {
	var errV *model.ErrValidasi
	label := fmt.Sprintf("%-18s:", aksi)

	switch {
	case err == nil:
		fmt.Println(label, "OK")
	case errors.As(err, &errV):
		fmt.Println(label, "data salah, field", errV.Field, errV.Pesan)
	case errors.Is(err, storage.ErrTidakDitemukan):
		fmt.Println(label, "gagal,", err)
	default:
		fmt.Println(label, "ditolak,", err)
	}
}

func cetakDaftar(repo storage.Penyimpanan) error {
	daftar, err := repo.Semua()
	if err != nil {
		return err
	}
	fmt.Println("Daftar buku (tersedia/stok):")
	for _, b := range daftar {
		fmt.Printf("%d. %s %d/%d\n", b.ID, b.Judul, b.Tersedia(), b.Stok)
	}
	return nil
}

func main() {
	pathFile := "data/buku.json"
	belumAda := false
	if _, err := os.Stat(pathFile); errors.Is(err, os.ErrNotExist) {
		belumAda = true
		fmt.Println("File belum ada, mengisi data awal...")
	} else {
		fmt.Println("Data dimuat dari", pathFile)
	}

	var repo storage.Penyimpanan
	repoFile, err := storage.NewFile(pathFile)
	if err != nil {
		fmt.Println("gagal inisialisasi penyimpanan:", err)
		return
	}
	repo = repoFile

	if belumAda {
		_, _ = repo.Tambah(model.Buku{Judul: "Laskar Pelangi", Penulis: "Andrea Hirata", Tahun: 2005, Stok: 2})
		_, _ = repo.Tambah(model.Buku{Judul: "Bumi Manusia", Penulis: "Pramoedya Ananta Toer", Tahun: 1980, Stok: 1})
		_, _ = repo.Tambah(model.Buku{Judul: "Laut Bercerita", Penulis: "Leila S. Chudori", Tahun: 2017, Stok: 3})
	}

	_, errPinjam := repo.Pinjam(3)
	laporkan("Pinjam buku 3", errPinjam)

	if err := cetakDaftar(repo); err != nil {
		fmt.Println("gagal tampilkan daftar:", err)
	}
}