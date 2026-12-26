package storage

import (
	"bukuapp/model"
	"errors"
)

var ErrTidakDitemukan = errors.New("buku tidak ditemukan")

type Penyimpanan interface {
	Semua() ([]model.Buku, error)
	Ambil(id int) (model.Buku, error)
	Tambah(b model.Buku) (model.Buku, error)
	Ubah(id int, b model.Buku) (model.Buku, error)
	Hapus(id int) error
	Pinjam(id int) (model.Buku, error)
	Kembalikan(id int) (model.Buku, error)
}