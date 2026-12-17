package paket

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/fstest"

	"pgregory.net/rapid"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
)

const tanggal = "2026-12-16T00:00:00Z"

// folderContoh meniru dua modul sekolah dengan satu berkas gaya yang sama.
func folderContoh() fstest.MapFS {
	gaya := []byte("body { font-family: sans-serif; }")
	return fstest.MapFS{
		"ipa-siklus-air/modul.json":      {Data: []byte(`{"id":"ipa-siklus-air","versi":"1.0.0","judul":"Siklus Air","mapel":"IPA","fase":"C","ringkasan":"Penguapan dan hujan."}`)},
		"ipa-siklus-air/index.html":      {Data: []byte("<h1>Siklus Air</h1><p>Air menguap lalu turun sebagai hujan.</p>")},
		"ipa-siklus-air/gaya.css":        {Data: gaya},
		"ipa-siklus-air/gambar/awan.svg": {Data: []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")},
		"ipa-siklus-air/.DS_Store":       {Data: []byte("abaikan")},
		"ipa-siklus-air/.git/config":     {Data: []byte("abaikan")},
		"matematika-pecahan/modul.json":  {Data: []byte(`{"id":"matematika-pecahan","versi":"1.1.0","judul":"Pecahan Senilai","mapel":"Matematika","fase":"B","ringkasan":"Membandingkan pecahan.","utama":"mulai.html"}`)},
		"matematika-pecahan/mulai.html":  {Data: []byte("<h1>Pecahan</h1><p>Satu per dua sama dengan dua per empat.</p>")},
		"matematika-pecahan/gaya.css":    {Data: gaya},
		"bukan-modul/catatan.txt":        {Data: []byte("folder tanpa modul.json dilewati")},
		".tersembunyi/modul.json":        {Data: []byte("{}")},
		"README.txt":                     {Data: []byte("berkas di akar dilewati")},
	}
}

func tulisFolder(t testing.TB, fsys fstest.MapFS, kunci ed25519.PrivateKey) ([]byte, inti.Manifest) {
	t.Helper()
	sf, err := PindaiFolder(fsys, tanggal)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	mf, err := Tulis(&buf, Isi{Jenis: inti.JenisPenuh, Penerbit: "Gugus 3", Modul: sf.Modul, Objek: sf.Objek()}, sf.Penyedia(), kunci, 0)
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), mf
}

func buka(b []byte, o Opsi) (*Paket, error) { return Buka(bytes.NewReader(b), int64(len(b)), o) }

func kunciUji(t testing.TB) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := KunciBaru(bytes.NewReader(bytes.Repeat([]byte{7}, 64)))
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestPindaiFolder(t *testing.T) {
	sf, err := PindaiFolder(folderContoh(), tanggal)
	if err != nil {
		t.Fatal(err)
	}
	if len(sf.Modul) != 2 {
		t.Fatalf("ingin 2 modul, dapat %d", len(sf.Modul))
	}
	ipa := sf.Modul[0]
	if ipa.ID != "ipa-siklus-air" || ipa.Utama != "index.html" || len(ipa.Berkas) != 3 {
		t.Fatalf("modul IPA salah: %+v", ipa)
	}
	if ipa.Berkas[0].Jalur != "gambar/awan.svg" || ipa.Berkas[0].MIME != "image/svg+xml" {
		t.Errorf("berkas harus terurut dan bertipe benar: %+v", ipa.Berkas[0])
	}
	if sf.Modul[1].Utama != "mulai.html" {
		t.Error("utama dari modul.json harus dipakai")
	}
	if len(sf.Objek()) != 4 {
		t.Errorf("berkas gaya yang sama harus disimpan sekali; objek %d", len(sf.Objek()))
	}
}

func TestPindaiFolderGalat(t *testing.T) {
	kasus := map[string]fstest.MapFS{
		"kosong":         {"a/catatan.txt": {Data: []byte("x")}},
		"json rusak":     {"a/modul.json": {Data: []byte("{")}},
		"bidang asing":   {"a/modul.json": {Data: []byte(`{"id":"a","penulis":"x"}`)}},
		"metadata salah": {"a/modul.json": {Data: []byte(`{"id":"a","versi":"1.0.0","judul":"A","mapel":"IPA","fase":"Z"}`)}, "a/index.html": {Data: []byte("x")}},
		"tanpa utama":    {"a/modul.json": {Data: []byte(`{"id":"a","versi":"1.0.0","judul":"A","mapel":"IPA","fase":"A"}`)}, "a/lain.html": {Data: []byte("x")}},
		"bukan berkas":   {"a/modul.json": {Data: []byte(`{"id":"a","versi":"1.0.0","judul":"A","mapel":"IPA","fase":"A"}`)}, "a/index.html": {Data: []byte("x")}, "a/tautan": {Mode: 0o777 | 1<<27}},
	}
	for nama, fsys := range kasus {
		if _, err := PindaiFolder(fsys, tanggal); err == nil {
			t.Errorf("%s: seharusnya galat", nama)
		}
	}
	if _, err := PindaiFolder(fstest.MapFS{}, tanggal); err == nil {
		t.Error("folder kosong seharusnya galat")
	}
}

func TestTulisBukaBolakBalik(t *testing.T) {
	b, mf := tulisFolder(t, folderContoh(), nil)
	p, err := buka(b, Opsi{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Tutup()
	if p.Bertanda || len(p.Manifest.Modul) != 2 || p.Manifest.Penerbit != "Gugus 3" || len(p.HashIsi) != 64 {
		t.Fatalf("manifest salah: %+v", p.Manifest)
	}
	if err := p.PeriksaSemua(); err != nil {
		t.Fatal(err)
	}
	for _, o := range mf.Objek {
		if !p.Punya(o.SHA256) {
			t.Fatalf("objek %s hilang", o.SHA256)
		}
		isi, err := p.Isi(o.SHA256)
		if err != nil || HashData(isi) != o.SHA256 {
			t.Fatalf("isi %s salah: %v", o.SHA256, err)
		}
		frame, ukuran, err := p.FrameSah(o.SHA256)
		if err != nil || ukuran != o.Ukuran || int64(len(frame)) != o.UkuranZstd {
			t.Fatalf("FrameSah %s salah: %v", o.SHA256, err)
		}
	}
	if _, err := p.Isi(strings.Repeat("0", 64)); !errors.Is(err, ErrObjekTidakAda) {
		t.Errorf("objek asing: %v", err)
	}
	if _, _, err := p.FrameSah(strings.Repeat("0", 64)); !errors.Is(err, ErrObjekTidakAda) {
		t.Errorf("objek asing: %v", err)
	}
}

// P9: paket deterministik; isi yang sama memberi bita yang sama.
func TestTulisDeterministik(t *testing.T) {
	_, priv := kunciUji(t)
	a, _ := tulisFolder(t, folderContoh(), priv)
	b, _ := tulisFolder(t, folderContoh(), priv)
	if !bytes.Equal(a, b) {
		t.Fatal("dua penulisan memberi bita berbeda")
	}
}

func TestTandaTangan(t *testing.T) {
	pub, priv := kunciUji(t)
	b, _ := tulisFolder(t, folderContoh(), priv)
	p, err := buka(b, Opsi{KunciPercaya: []ed25519.PublicKey{pub}, WajibTandaTangan: true})
	if err != nil {
		t.Fatal(err)
	}
	if !p.Bertanda || !p.KunciPenerbit.Equal(pub) {
		t.Error("paket harus tercatat bertanda tangan")
	}
	asing, _, _ := KunciBaru(bytes.NewReader(bytes.Repeat([]byte{9}, 64)))
	if _, err := buka(b, Opsi{KunciPercaya: []ed25519.PublicKey{asing}}); !errors.Is(err, ErrPenerbitAsing) {
		t.Errorf("penerbit asing: %v", err)
	}
	polos, _ := tulisFolder(t, folderContoh(), nil)
	if _, err := buka(polos, Opsi{WajibTandaTangan: true}); !errors.Is(err, ErrWajibTandaTangan) {
		t.Errorf("wajib tanda tangan: %v", err)
	}
	if _, err := buka(polos, Opsi{KunciPercaya: []ed25519.PublicKey{pub}}); !errors.Is(err, ErrWajibTandaTangan) {
		t.Errorf("kunci percaya tanpa tanda tangan: %v", err)
	}
	// Tanda tangan diganti dengan tanda tangan pesan lain.
	rusak := bytes.Clone(b)
	copy(rusak[len(rusak)-4-ed25519.SignatureSize:], ed25519.Sign(priv, []byte("lain")))
	if _, err := buka(rusak, Opsi{}); !errors.Is(err, ErrTandaTangan) {
		t.Errorf("tanda tangan palsu: %v", err)
	}
	var buf bytes.Buffer
	if _, err := Tulis(&buf, Isi{Jenis: inti.JenisDelta}, nil, ed25519.PrivateKey{1, 2}, 0); err == nil {
		t.Error("kunci pendek harus ditolak")
	}
}

// P10: perubahan satu bita di posisi mana pun selalu terdeteksi saat paket dibuka.
func TestUbahSatuBitaSelaluTerdeteksi(t *testing.T) {
	_, priv := kunciUji(t)
	for _, kunci := range []ed25519.PrivateKey{nil, priv} {
		b, _ := tulisFolder(t, folderContoh(), kunci)
		for i := range b {
			rusak := bytes.Clone(b)
			rusak[i] ^= 0x01
			if _, err := buka(rusak, Opsi{}); err == nil {
				t.Fatalf("perubahan bita %d dari %d tidak terdeteksi (bertanda: %v)", i, len(b), kunci != nil)
			}
		}
	}
}

func TestBukaStrukturRusak(t *testing.T) {
	b, _ := tulisFolder(t, folderContoh(), nil)
	awalPenutup := len(b) - PanjangPenutup
	kasus := map[string]func([]byte) []byte{
		"terlalu pendek": func(x []byte) []byte { return x[:20] },
		"sihir awal":     func(x []byte) []byte { x[0] = 'X'; return x },
		"versi format":   func(x []byte) []byte { x[4] = 2; return x },
		"bendera asing":  func(x []byte) []byte { x[5] = 4; return x },
		"bita cadangan":  func(x []byte) []byte { x[7] = 1; return x },
		"sihir akhir":    func(x []byte) []byte { x[len(x)-1] = 'X'; return x },
		"posisi manifest": func(x []byte) []byte {
			binary.BigEndian.PutUint64(x[awalPenutup:], 3)
			return x
		},
		"panjang manifest nol": func(x []byte) []byte {
			binary.BigEndian.PutUint64(x[awalPenutup+8:], 0)
			return x
		},
	}
	for nama, f := range kasus {
		if _, err := buka(f(bytes.Clone(b)), Opsi{}); err == nil {
			t.Errorf("%s: seharusnya ditolak", nama)
		}
	}
	if _, err := buka(b, Opsi{BatasPaket: 100}); !errors.Is(err, ErrMelebihiBatas) {
		t.Errorf("batas paket: %v", err)
	}
	if _, err := buka(b, Opsi{BatasObjek: 10}); !errors.Is(err, ErrMelebihiBatas) {
		t.Errorf("batas objek: %v", err)
	}
}

// susunUlang menulis paket dari manifest dan blok objek apa adanya, dengan
// hash dan penutup yang benar, untuk menguji pemeriksaan semantik pembaca.
func susunUlang(objek []byte, mj []byte, kunci ed25519.PrivateKey) []byte {
	var b bytes.Buffer
	b.Write([]byte{'P', '3', 'T', '1', 1, 0, 0, 0})
	if kunci != nil {
		b.Bytes()[5] = 1
	}
	b.Write(objek)
	posisi := b.Len()
	b.Write(mj)
	var angka [16]byte
	binary.BigEndian.PutUint64(angka[:8], uint64(posisi))
	binary.BigEndian.PutUint64(angka[8:], uint64(len(mj)))
	b.Write(angka[:])
	hashIsi := sha256Sum(b.Bytes())
	b.Write(hashIsi)
	var pub [32]byte
	var ttd [64]byte
	if kunci != nil {
		copy(pub[:], kunci.Public().(ed25519.PublicKey))
		copy(ttd[:], ed25519.Sign(kunci, pesanTTD(hashIsi)))
	}
	b.Write(pub[:])
	b.Write(ttd[:])
	b.WriteString("P3TE")
	return b.Bytes()
}

func TestBukaManifestTidakSah(t *testing.T) {
	data := []byte("isi berkas")
	frame := Kompres(data)
	sha := HashData(data)
	m := inti.Modul{ID: "a", Versi: "1.0.0", Judul: "A", Mapel: "IPA", Fase: "A", Utama: "index.html",
		Diterbitkan: tanggal, Berkas: []inti.Berkas{{Jalur: "index.html", SHA256: sha, Ukuran: int64(len(data)), MIME: "text/html"}}}
	mf := inti.Manifest{Format: 1, Jenis: inti.JenisPenuh, Modul: []inti.Modul{m},
		Objek: []inti.Objek{{SHA256: sha, Ukuran: int64(len(data)), Posisi: 8, UkuranZstd: int64(len(frame))}}}
	baik, _ := jsonMarshal(mf)
	if _, err := buka(susunUlang(frame, baik, nil), Opsi{}); err != nil {
		t.Fatalf("susunan dasar harus sah: %v", err)
	}
	kasus := map[string][]byte{
		"bukan JSON":     []byte("{"),
		"bidang asing":   bytes.Replace(baik, []byte(`{"format":1`), []byte(`{"lain":1,"format":1`), 1),
		"data tambahan":  append(bytes.Clone(baik), []byte(" {}")...),
		"tidak kanonik":  append(bytes.Clone(baik), ' '),
		"spasi di dalam": bytes.Replace(baik, []byte(`"format":1`), []byte(`"format": 1`), 1),
		"tidak sah":      bytes.Replace(baik, []byte(`"fase":"A"`), []byte(`"fase":"Z"`), 1),
		"posisi objek":   bytes.Replace(baik, []byte(`"posisi":8`), []byte(`"posisi":9`), 1),
	}
	for nama, mj := range kasus {
		if _, err := buka(susunUlang(frame, mj, nil), Opsi{}); !errors.Is(err, ErrPaketRusak) {
			t.Errorf("%s: ingin ErrPaketRusak, dapat %v", nama, err)
		}
	}
	// Blok objek lebih panjang daripada yang dicatat manifest.
	if _, err := buka(susunUlang(append(bytes.Clone(frame), 0), baik, nil), Opsi{}); !errors.Is(err, ErrPaketRusak) {
		t.Errorf("blok objek berlebih: %v", err)
	}
	// Frame diganti isi lain dengan panjang sama: lolos Buka, gagal saat dibaca.
	lain := Kompres([]byte("isi berkaZ"))
	if len(lain) == len(frame) {
		p, err := buka(susunUlang(lain, baik, nil), Opsi{})
		if err != nil {
			t.Fatal(err)
		}
		if err := p.PeriksaSemua(); !errors.Is(err, ErrPaketRusak) {
			t.Errorf("isi tertukar: %v", err)
		}
	}
}

func TestTulisBatasDanGalatPenyedia(t *testing.T) {
	sf, err := PindaiFolder(folderContoh(), tanggal)
	if err != nil {
		t.Fatal(err)
	}
	isi := Isi{Jenis: inti.JenisPenuh, Modul: sf.Modul, Objek: sf.Objek()}
	if _, err := Tulis(io.Discard, isi, sf.Penyedia(), nil, 50); !errors.Is(err, ErrMelebihiBatas) {
		t.Errorf("batas objek: %v", err)
	}
	if _, err := Tulis(io.Discard, isi, sf.Penyedia(), nil, 700); !errors.Is(err, ErrMelebihiBatas) {
		t.Errorf("batas manifest: %v", err)
	}
	gagal := func(string) ([]byte, int64, error) { return nil, 0, errors.New("disk lepas") }
	if _, err := Tulis(io.Discard, isi, gagal, nil, 0); err == nil || !strings.Contains(err.Error(), "disk lepas") {
		t.Errorf("galat penyedia: %v", err)
	}
	if _, err := Tulis(io.Discard, Isi{Jenis: inti.JenisPenuh}, sf.Penyedia(), nil, 0); !errors.Is(err, inti.ErrManifestTidakSah) {
		t.Errorf("paket penuh kosong: %v", err)
	}
	for i := range 6 {
		if _, err := Tulis(&penulisGagal{sisa: i}, isi, sf.Penyedia(), nil, 0); err == nil {
			t.Errorf("penulis gagal setelah %d tulisan harus memberi galat", i)
		}
	}
	// Berkas berubah setelah dipindai.
	fsys := folderContoh()
	sf2, _ := PindaiFolder(fsys, tanggal)
	fsys["ipa-siklus-air/index.html"] = &fstest.MapFile{Data: []byte("diubah")}
	if _, err := Tulis(io.Discard, Isi{Jenis: inti.JenisPenuh, Modul: sf2.Modul, Objek: sf2.Objek()}, sf2.Penyedia(), nil, 0); err == nil {
		t.Error("berkas yang berubah harus ditolak")
	}
	if _, _, err := sf2.Penyedia()(strings.Repeat("0", 64)); !errors.Is(err, ErrObjekTidakAda) {
		t.Errorf("objek tak dikenal: %v", err)
	}
	delete(fsys, "ipa-siklus-air/gaya.css")
	delete(fsys, "matematika-pecahan/gaya.css")
	if _, err := Tulis(io.Discard, Isi{Jenis: inti.JenisPenuh, Modul: sf2.Modul, Objek: sf2.Objek()}, sf2.Penyedia(), nil, 0); err == nil {
		t.Error("berkas yang hilang harus ditolak")
	}
}

type penulisGagal struct{ sisa int }

func (p *penulisGagal) Write(b []byte) (int, error) {
	if p.sisa == 0 {
		return 0, errors.New("flashdisk penuh")
	}
	p.sisa--
	return len(b), nil
}

func TestDekompresorBatas(t *testing.T) {
	besar := bytes.Repeat([]byte("a"), 1<<20)
	frame := Kompres(besar)
	d := BuatDekompresor(1 << 10)
	defer d.Tutup()
	if _, err := d.Buka(frame, int64(len(besar)), HashData(besar)); !errors.Is(err, ErrMelebihiBatas) {
		t.Errorf("ukuran tercatat besar: %v", err)
	}
	// Bom dekompresi: ukuran tercatat kecil, isi sebenarnya besar.
	if _, err := d.Buka(frame, 10, HashData(besar)); !errors.Is(err, ErrPaketRusak) {
		t.Errorf("bom dekompresi: %v", err)
	}
	d2 := BuatDekompresor(0)
	defer d2.Tutup()
	if _, err := d2.Buka([]byte("bukan zstd"), 3, HashData([]byte("abc"))); !errors.Is(err, ErrPaketRusak) {
		t.Errorf("frame rusak: %v", err)
	}
	kecil := []byte("abc")
	if _, err := d2.Buka(Kompres(kecil), 3, HashData([]byte("abd"))); !errors.Is(err, ErrPaketRusak) {
		t.Errorf("hash salah: %v", err)
	}
	if _, err := d2.Buka(Kompres(kecil), 2, HashData(kecil)); !errors.Is(err, ErrPaketRusak) {
		t.Errorf("ukuran salah: %v", err)
	}
	if _, err := d2.Buka(Kompres(kecil), -1, HashData(kecil)); !errors.Is(err, ErrMelebihiBatas) {
		t.Errorf("ukuran negatif: %v", err)
	}
}

// Properti: data apa pun kembali utuh setelah dikompresi dan dibuka.
func TestPropertiKompresBolakBalik(t *testing.T) {
	d := BuatDekompresor(1 << 20)
	defer d.Tutup()
	rapid.Check(t, func(t *rapid.T) {
		data := rapid.SliceOfN(rapid.Byte(), 0, 4096).Draw(t, "data")
		hasil, err := d.Buka(Kompres(data), int64(len(data)), HashData(data))
		if err != nil || !bytes.Equal(hasil, data) {
			t.Fatalf("bolak-balik gagal: %v", err)
		}
	})
}

func FuzzBuka(f *testing.F) {
	b, _ := tulisFolder(f, folderContoh(), nil)
	f.Add(b)
	f.Add([]byte("P3T1"))
	f.Fuzz(func(_ *testing.T, b []byte) {
		p, err := buka(b, Opsi{BatasObjek: 1 << 20})
		if err != nil {
			return
		}
		defer p.Tutup()
		_ = p.PeriksaSemua()
	})
}
