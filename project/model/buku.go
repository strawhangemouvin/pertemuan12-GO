package model

import (
	"errors"
	"fmt"
)

var (
	ErrStokHabis     = errors.New("stok buku sedang habis")
	ErrBelumDipinjam = errors.New("tidak ada eksemplar buku ini yang sedang dipinjam")
	ErrMasihDipinjam = errors.New("buku masih dipinjam, kembalikan dulu sebelum dihapus")
)

type ErrValidasi struct {
	Field string
	Pesan string
}

func (e *ErrValidasi) Error() string {
	return e.Field + ": " + e.Pesan
}

type Buku struct {
	ID       int    `json:"id"`
	Judul    string `json:"judul"`
	Penulis  string `json:"penulis"`
	Tahun    int    `json:"tahun"`
	Stok     int    `json:"stok"`
	Dipinjam int    `json:"dipinjam"`
}

func (b Buku) Validasi() error {
	switch {
	case b.Judul == "":
		return &ErrValidasi{Field: "judul", Pesan: "wajib diisi"}
	case b.Penulis == "":
		return &ErrValidasi{Field: "penulis", Pesan: "wajib diisi"}
	case b.Tahun < 1000 || b.Tahun > 2026:
		return &ErrValidasi{Field: "tahun", Pesan: "harus di antara 1000 dan 2026"}
	case b.Stok < 0:
		return &ErrValidasi{Field: "stok", Pesan: "tidak boleh negatif"}
	}
	return nil
}

func (b Buku) Tersedia() int {
	return b.Stok - b.Dipinjam
}

func (b *Buku) Pinjam() error {
	if b.Tersedia() <= 0 {
		return fmt.Errorf("pinjam buku %d: %w", b.ID, ErrStokHabis)
	}
	b.Dipinjam++
	return nil
}

func (b *Buku) Kembalikan() error {
	if b.Dipinjam <= 0 {
		return fmt.Errorf("kembalikan buku %d: %w", b.ID, ErrBelumDipinjam)
	}
	b.Dipinjam--
	return nil
}