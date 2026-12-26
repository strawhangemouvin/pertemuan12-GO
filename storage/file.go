package storage

import (
	"bukuapp/model"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type isiFile struct {
	IDBerikut int          `json:"id_berikut"`
	Buku      []model.Buku `json:"buku"`
}

type File struct {
	path      string
	mu        sync.Mutex
	data      map[int]model.Buku
	idBerikut int
}

func NewFile(path string) (*File, error) {
	f := &File{
		path:      path,
		data:      make(map[int]model.Buku),
		idBerikut: 1,
	}
	if err := f.muat(); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *File) muat() error {
	isi, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("baca %s: %w", f.path, err)
	}

	var simpanan isiFile
	if err := json.Unmarshal(isi, &simpanan); err != nil {
		return fmt.Errorf("isi %s bukan JSON: %w", f.path, err)
	}

	dataBaru := make(map[int]model.Buku, len(simpanan.Buku))
	maxID := 0

	for _, b := range simpanan.Buku {
		if b.ID <= 0 {
			return fmt.Errorf("ID buku tidak valid: %d", b.ID)
		}
		if _, ada := dataBaru[b.ID]; ada {
			return fmt.Errorf("ID buku ganda: %d", b.ID)
		}
		dataBaru[b.ID] = b
		if b.ID > maxID {
			maxID = b.ID
		}
	}

	f.data = dataBaru
	if simpanan.IDBerikut > maxID {
		f.idBerikut = simpanan.IDBerikut
	} else {
		f.idBerikut = maxID + 1
	}
	return nil
}

func urutkan(data map[int]model.Buku) []model.Buku {
	hasil := make([]model.Buku, 0, len(data))
	for _, b := range data {
		hasil = append(hasil, b)
	}
	sort.Slice(hasil, func(i, j int) bool {
		return hasil[i].ID < hasil[j].ID
	})
	return hasil
}

func (f *File) simpan(data map[int]model.Buku, idBerikut int) error {
	isi, err := json.MarshalIndent(isiFile{
		IDBerikut: idBerikut,
		Buku:      urutkan(data),
	}, "", "  ")
	if err != nil {
		return err
	}

	folder := filepath.Dir(f.path)
	if err := os.MkdirAll(folder, 0755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(folder, "buku-*.tmp")
	if err != nil {
		return err
	}
	namaTmp := tmp.Name()
	defer os.Remove(namaTmp)

	if _, err := tmp.Write(isi); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(namaTmp, f.path)
}

func salinMap(sumber map[int]model.Buku) map[int]model.Buku {
	salinan := make(map[int]model.Buku, len(sumber))
	for k, v := range sumber {
		salinan[k] = v
	}
	return salinan
}

func (f *File) Semua() ([]model.Buku, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return urutkan(f.data), nil
}

func (f *File) Ambil(id int) (model.Buku, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.data[id]
	if !ok {
		return model.Buku{}, fmt.Errorf("ambil buku %d: %w", id, ErrTidakDitemukan)
	}
	return b, nil
}

func (f *File) Tambah(b model.Buku) (model.Buku, error) {
	if err := b.Validasi(); err != nil {
		return model.Buku{}, err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	b.ID = f.idBerikut
	idBerikutBaru := f.idBerikut + 1

	salinan := salinMap(f.data)
	salinan[b.ID] = b

	if err := f.simpan(salinan, idBerikutBaru); err != nil {
		return model.Buku{}, err
	}

	f.data = salinan
	f.idBerikut = idBerikutBaru
	return b, nil
}

func (f *File) Ubah(id int, b model.Buku) (model.Buku, error) {
	if err := b.Validasi(); err != nil {
		return model.Buku{}, err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if _, ok := f.data[id]; !ok {
		return model.Buku{}, fmt.Errorf("ubah buku %d: %w", id, ErrTidakDitemukan)
	}

	b.ID = id
	salinan := salinMap(f.data)
	salinan[id] = b

	if err := f.simpan(salinan, f.idBerikut); err != nil {
		return model.Buku{}, err
	}

	f.data = salinan
	return b, nil
}

func (f *File) Hapus(id int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	b, ok := f.data[id]
	if !ok {
		return fmt.Errorf("hapus buku %d: %w", id, ErrTidakDitemukan)
	}
	if b.Dipinjam > 0 {
		return fmt.Errorf("hapus buku %d: %w", id, model.ErrMasihDipinjam)
	}

	salinan := salinMap(f.data)
	delete(salinan, id)

	if err := f.simpan(salinan, f.idBerikut); err != nil {
		return err
	}

	f.data = salinan
	return nil
}

func (f *File) Pinjam(id int) (model.Buku, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	b, ok := f.data[id]
	if !ok {
		return model.Buku{}, fmt.Errorf("pinjam buku %d: %w", id, ErrTidakDitemukan)
	}
	if err := b.Pinjam(); err != nil {
		return model.Buku{}, err
	}

	salinan := salinMap(f.data)
	salinan[id] = b

	if err := f.simpan(salinan, f.idBerikut); err != nil {
		return model.Buku{}, err
	}

	f.data = salinan
	return b, nil
}

func (f *File) Kembalikan(id int) (model.Buku, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	b, ok := f.data[id]
	if !ok {
		return model.Buku{}, fmt.Errorf("kembalikan buku %d: %w", id, ErrTidakDitemukan)
	}
	if err := b.Kembalikan(); err != nil {
		return model.Buku{}, err
	}

	salinan := salinMap(f.data)
	salinan[id] = b

	if err := f.simpan(salinan, f.idBerikut); err != nil {
		return model.Buku{}, err
	}

	f.data = salinan
	return b, nil
}
