package pustaka

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/paket"
	"pgregory.net/rapid"
)

const tanggal = "2026-12-16T00:00:00Z"

var jamUji = time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)

// modulFS membentuk satu folder modul. Isi halaman ditentukan oleh teks agar
// dua varian dengan versi sama dapat berbeda hash.
func modulFS(fsys fstest.MapFS, id, versi, judul, mapel, fase, isi string) {
	fsys[id+"/modul.json"] = &fstest.MapFile{Data: []byte(`{"id":"` + id + `","versi":"` + versi + `","judul":"` + judul +
		`","mapel":"` + mapel + `","fase":"` + fase + `","ringkasan":"Ringkasan ` + judul + `."}`)}
	fsys[id+"/index.html"] = &fstest.MapFile{Data: []byte("<h1>" + judul + "</h1><p>" + isi + "</p>")}
	fsys[id+"/gaya.css"] = &fstest.MapFile{Data: []byte("body { color: #1c3d5a; }")}
}

func folderDasar() fstest.MapFS {
	fsys := fstest.MapFS{}
	modulFS(fsys, "ipa-siklus-air", "1.0.0", "Siklus Air", "IPA", "C", "Air menguap lalu turun sebagai hujan di pegunungan.")
	modulFS(fsys, "matematika-pecahan", "1.1.0", "Pecahan Senilai", "Matematika", "B", "Satu per dua sama dengan dua per empat.")
	return fsys
}

// kemas menulis folder menjadi paket lalu membukanya kembali.
func kemas(t uji, fsys fstest.MapFS, kunci ed25519.PrivateKey) *paket.Paket {
	bantu(t)
	sf, err := paket.PindaiFolder(fsys, tanggal)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := paket.Tulis(&buf, paket.Isi{Jenis: inti.JenisPenuh, Penerbit: "Gugus 3", Modul: sf.Modul, Objek: sf.Objek()},
		sf.Penyedia(), kunci, 0); err != nil {
		t.Fatal(err)
	}
	return bukaPaket(t, buf.Bytes())
}

func bukaPaket(t uji, b []byte) *paket.Paket {
	bantu(t)
	pk, err := paket.Buka(bytes.NewReader(b), int64(len(b)), paket.Opsi{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pk.Tutup)
	return pk
}

func bukaDB(t uji, dir string) *Pustaka {
	bantu(t)
	p, err := Buka(filepath.Join(dir, "pustaka.db"))
	if err != nil {
		t.Fatal(err)
	}
	p.Jam = func() time.Time { return jamUji }
	t.Cleanup(func() { _ = p.Tutup() })
	return p
}

func impor(t uji, p *Pustaka, pk *paket.Paket) HasilImpor {
	bantu(t)
	h, err := p.Impor(context.Background(), pk)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func status(t uji, p *Pustaka) Status {
	bantu(t)
	s, err := p.AmbilStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestBukaMembuatSkemaDanBisaDibukaUlang(t *testing.T) {
	dir := t.TempDir()
	jalur := filepath.Join(dir, "folder dengan spasi", "pustaka.db")
	if err := os.MkdirAll(filepath.Dir(jalur), 0o755); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		p, err := Buka(jalur)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Tutup(); err != nil {
			t.Fatal(err)
		}
	}
	db, err := sql.Open("sqlite", jalur)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`PRAGMA user_version = 99`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if _, err := Buka(jalur); err == nil || !strings.Contains(err.Error(), "lebih baru") {
		t.Fatalf("skema lebih baru harus ditolak, didapat %v", err)
	}
	if _, err := Buka(filepath.Join(dir, "tidak-ada", "x.db")); err == nil {
		t.Fatal("folder yang tidak ada harus gagal")
	}
}

func TestImporPenuhDanUlang(t *testing.T) {
	p := bukaDB(t, t.TempDir())
	h := impor(t, p, kemas(t, folderDasar(), nil))
	if len(h.Baru) != 2 || h.ObjekBaru != 3 || h.Dilewati != 0 {
		t.Fatalf("impor pertama: %+v", h)
	}
	h = impor(t, p, kemas(t, folderDasar(), nil))
	if len(h.Baru) != 0 || h.Dilewati != 2 || h.ObjekBaru != 0 {
		t.Fatalf("impor ulang harus dilewati: %+v", h)
	}
	s := status(t, p)
	if s.Modul != 2 || s.Varian != 2 || s.Objek != 3 || len(s.Konflik) != 0 {
		t.Fatalf("status: %+v", s)
	}
	if !slices.Equal(s.Mapel, []string{"IPA", "Matematika"}) || !slices.Equal(s.Fase, []string{"B", "C"}) {
		t.Fatalf("mapel/fase: %v %v", s.Mapel, s.Fase)
	}
	if len(s.Riwayat) != 2 || s.Riwayat[1].Baru != 2 || s.Riwayat[0].Waktu != "2026-12-16T08:00:00Z" {
		t.Fatalf("riwayat: %+v", s.Riwayat)
	}
	if s.Riwayat[0].Keterangan != "penuh dari Gugus 3" {
		t.Fatalf("keterangan: %q", s.Riwayat[0].Keterangan)
	}
	if s.UkuranAsli <= 0 || s.UkuranZstd <= 0 {
		t.Fatalf("ukuran: %+v", s)
	}
}

func TestImporAturanVersi(t *testing.T) {
	p := bukaDB(t, t.TempDir())
	impor(t, p, kemas(t, folderDasar(), nil))

	baru := fstest.MapFS{}
	modulFS(baru, "ipa-siklus-air", "1.2.0", "Siklus Air", "IPA", "C", "Versi baru dengan embun dan kabut.")
	h := impor(t, p, kemas(t, baru, nil))
	if !slices.Equal(h.Diperbarui, []string{"ipa-siklus-air"}) {
		t.Fatalf("versi lebih tinggi harus memperbarui: %+v", h)
	}
	s := status(t, p)
	if s.Varian != 2 || s.Objek != 3 {
		t.Fatalf("objek lama yang tak dipakai harus dibuang: %+v", s)
	}

	lama := fstest.MapFS{}
	modulFS(lama, "ipa-siklus-air", "1.0.0", "Siklus Air", "IPA", "C", "Versi lama.")
	h = impor(t, p, kemas(t, lama, nil))
	if h.Dilewati != 1 || len(h.Baru)+len(h.Diperbarui)+len(h.Konflik) != 0 {
		t.Fatalf("versi lebih rendah harus dilewati: %+v", h)
	}

	kembar := fstest.MapFS{}
	modulFS(kembar, "ipa-siklus-air", "1.2.0", "Siklus Air", "IPA", "C", "Suntingan guru lain pada versi yang sama.")
	h = impor(t, p, kemas(t, kembar, nil))
	if !slices.Equal(h.Konflik, []string{"ipa-siklus-air"}) {
		t.Fatalf("versi sama dengan isi berbeda harus konflik: %+v", h)
	}
	s = status(t, p)
	if !slices.Equal(s.Konflik, []string{"ipa-siklus-air"}) || s.Varian != 3 || s.Modul != 2 {
		t.Fatalf("status konflik: %+v", s)
	}
	d, err := p.Ambil(context.Background(), "ipa-siklus-air")
	if err != nil || len(d) != 2 {
		t.Fatalf("Ambil harus mengembalikan dua varian: %v %v", len(d), err)
	}
	for _, v := range d {
		if !v.Info.Konflik || v.Info.JumlahBerkas != 2 || v.Info.Versi != "1.2.0" {
			t.Fatalf("info varian: %+v", v.Info)
		}
	}
	// Versi berikutnya menyelesaikan konflik.
	beres := fstest.MapFS{}
	modulFS(beres, "ipa-siklus-air", "1.3.0", "Siklus Air", "IPA", "C", "Gabungan kedua suntingan.")
	impor(t, p, kemas(t, beres, nil))
	if s := status(t, p); len(s.Konflik) != 0 || s.Varian != 2 {
		t.Fatalf("konflik harus selesai: %+v", s)
	}
}

func TestImporObjekHilangDibatalkanUtuh(t *testing.T) {
	p := bukaDB(t, t.TempDir())
	fsys := folderDasar()
	sf, err := paket.PindaiFolder(fsys, tanggal)
	if err != nil {
		t.Fatal(err)
	}
	// Paket delta tanpa objek sama sekali: sekolah tujuan tidak punya objeknya.
	var buf bytes.Buffer
	if _, err := paket.Tulis(&buf, paket.Isi{Jenis: inti.JenisDelta, Modul: sf.Modul}, sf.Penyedia(), nil, 0); err != nil {
		t.Fatal(err)
	}
	_, err = p.Impor(context.Background(), bukaPaket(t, buf.Bytes()))
	if !errors.Is(err, ErrObjekHilang) {
		t.Fatalf("harus ErrObjekHilang, didapat %v", err)
	}
	if s := status(t, p); s.Varian != 0 || s.Objek != 0 || len(s.Riwayat) != 0 {
		t.Fatalf("transaksi harus dibatalkan utuh: %+v", s)
	}
}

func TestImporBertandaMencatatSidikJari(t *testing.T) {
	_, priv, err := paket.KunciBaru(bytes.NewReader(bytes.Repeat([]byte{3}, 64)))
	if err != nil {
		t.Fatal(err)
	}
	p := bukaDB(t, t.TempDir())
	impor(t, p, kemas(t, folderDasar(), priv))
	ket := status(t, p).Riwayat[0].Keterangan
	sidik := paket.SidikJari(priv.Public().(ed25519.PublicKey))
	if !strings.Contains(ket, "(kunci "+sidik+")") {
		t.Fatalf("riwayat harus memuat sidik jari: %q", ket)
	}
	if err := p.CatatRiwayat(context.Background(), "ekspor", "paket untuk SD 2"); err != nil {
		t.Fatal(err)
	}
	if r := status(t, p).Riwayat[0]; r.Jenis != "ekspor" || r.Keterangan != "paket untuk SD 2" {
		t.Fatalf("riwayat ekspor: %+v", r)
	}
}

func ekspor(t uji, p *Pustaka, untuk *inti.Ringkasan) ([]byte, inti.Manifest) {
	bantu(t)
	var buf bytes.Buffer
	mf, err := p.Ekspor(context.Background(), &buf, OpsiEkspor{Penerbit: "SD 1", Untuk: untuk})
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), mf
}

func ringkasan(t uji, p *Pustaka, sekolah string) inti.Ringkasan {
	bantu(t)
	r, err := p.Ringkasan(context.Background(), sekolah)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestEksporPenuhDanDelta(t *testing.T) {
	ctx := context.Background()
	pusat := bukaDB(t, t.TempDir())
	if _, err := pusat.Ekspor(ctx, &bytes.Buffer{}, OpsiEkspor{}); err == nil {
		t.Fatal("ekspor penuh dari basis data kosong harus gagal")
	}
	impor(t, pusat, kemas(t, folderDasar(), nil))

	b, mf := ekspor(t, pusat, nil)
	if mf.Jenis != inti.JenisPenuh || len(mf.Modul) != 2 || len(mf.Objek) != 3 {
		t.Fatalf("manifest penuh: %+v", mf)
	}
	sekolah := bukaDB(t, t.TempDir())
	impor(t, sekolah, bukaPaket(t, b))
	if !ringkasan(t, sekolah, "x").Katalog.Sama(ringkasan(t, pusat, "x").Katalog) {
		t.Fatal("katalog sekolah harus sama dengan pusat setelah paket penuh")
	}

	// Sekolah yang sudah sama tidak menerima apa pun.
	r := ringkasan(t, sekolah, "SD 2")
	_, mf = ekspor(t, pusat, &r)
	if mf.Jenis != inti.JenisDelta || len(mf.Modul) != 0 || len(mf.Objek) != 0 {
		t.Fatalf("delta untuk sekolah yang sama harus kosong: %+v", mf)
	}

	// Pusat menerbitkan versi baru; delta hanya membawa modul dan objek baru.
	baru := fstest.MapFS{}
	modulFS(baru, "ipa-siklus-air", "1.2.0", "Siklus Air", "IPA", "C", "Versi baru.")
	impor(t, pusat, kemas(t, baru, nil))
	b, mf = ekspor(t, pusat, &r)
	if len(mf.Modul) != 1 || len(mf.Objek) != 1 {
		t.Fatalf("delta harus satu modul dan satu objek baru (gaya.css sudah ada): %+v", mf)
	}
	h := impor(t, sekolah, bukaPaket(t, b))
	if !slices.Equal(h.Diperbarui, []string{"ipa-siklus-air"}) {
		t.Fatalf("hasil impor delta: %+v", h)
	}

	rusak := inti.Ringkasan{Format: 99}
	if _, err := pusat.Ekspor(ctx, &bytes.Buffer{}, OpsiEkspor{Untuk: &rusak}); err == nil {
		t.Fatal("ringkasan tidak sah harus ditolak")
	}
}

// Properti P11: dua sekolah yang saling bertukar paket delta berakhir dengan
// katalog yang sama, apa pun urutan dan isi modulnya.
func TestPropertiSinkronDuaArahKonvergen(t *testing.T) {
	akar := t.TempDir()
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		dir := filepath.Join(akar, strconv.Itoa(n))
		if err := os.MkdirAll(filepath.Join(dir, "a"), 0o755); err != nil {
			rt.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "b"), 0o755); err != nil {
			rt.Fatal(err)
		}
		a := bukaDB(rt, filepath.Join(dir, "a"))
		b := bukaDB(rt, filepath.Join(dir, "b"))
		for _, p := range []*Pustaka{a, b} {
			fsys := fstest.MapFS{}
			jumlah := rapid.IntRange(1, 3).Draw(rt, "jumlah")
			for range jumlah {
				id := rapid.SampledFrom([]string{"ipa-air", "ips-peta", "bahasa-puisi"}).Draw(rt, "id")
				versi := rapid.SampledFrom([]string{"1.0.0", "1.1.0", "2.0.0"}).Draw(rt, "versi")
				isi := rapid.SampledFrom([]string{"satu", "dua"}).Draw(rt, "isi")
				modulFS(fsys, id, versi, "Judul "+id, "IPA", "C", isi)
			}
			impor(rt, p, kemas(rt, fsys, nil))
		}
		for range 2 {
			rb := ringkasan(rt, b, "b")
			db, _ := ekspor(rt, a, &rb)
			impor(rt, b, bukaPaket(rt, db))
			ra := ringkasan(rt, a, "a")
			da, _ := ekspor(rt, b, &ra)
			impor(rt, a, bukaPaket(rt, da))
		}
		ka, kb := ringkasan(rt, a, "a").Katalog, ringkasan(rt, b, "b").Katalog
		if !ka.Sama(kb) {
			rt.Fatalf("katalog tidak konvergen:\nA=%v\nB=%v", ka, kb)
		}
		if !slices.Equal(slices.Sorted(maps.Keys(ka)), slices.Sorted(maps.Keys(kb))) {
			rt.Fatal("daftar modul berbeda")
		}
	})
}

func TestDaftarCariDanBaca(t *testing.T) {
	ctx := context.Background()
	p := bukaDB(t, t.TempDir())
	impor(t, p, kemas(t, folderDasar(), nil))

	semua, err := p.Daftar(ctx, "", "")
	if err != nil || len(semua) != 2 || semua[0].Mapel != "IPA" {
		t.Fatalf("daftar: %+v %v", semua, err)
	}
	if d, _ := p.Daftar(ctx, "Matematika", ""); len(d) != 1 || d[0].ID != "matematika-pecahan" {
		t.Fatalf("saring mapel: %+v", d)
	}
	if d, _ := p.Daftar(ctx, "", "Z"); len(d) != 0 {
		t.Fatalf("saring fase: %+v", d)
	}

	for _, kasus := range []struct{ kueri, id string }{
		{"hujan", "ipa-siklus-air"},
		{"peg", "ipa-siklus-air"},
		{"pécahan", "matematika-pecahan"},
		{"SENILAI", "matematika-pecahan"},
	} {
		h, err := p.Cari(ctx, kasus.kueri, 0)
		if err != nil || len(h) != 1 || h[0].ID != kasus.id {
			t.Fatalf("cari %q: %+v %v", kasus.kueri, h, err)
		}
	}
	h, err := p.Cari(ctx, "hujan", 999)
	if err != nil || len(h) != 1 {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(h[0].Cuplikan, func(c Potongan) bool { return c.Sorot && strings.EqualFold(c.Teks, "hujan") }) {
		t.Fatalf("cuplikan harus menyorot kata yang cocok: %+v", h[0].Cuplikan)
	}
	for _, jahat := range []string{`"`, `))) OR NEAR(`, `*`, `-`, `judul:air`, "\x00", "   "} {
		if _, err := p.Cari(ctx, jahat, 5); err != nil {
			t.Fatalf("kueri %q tidak boleh galat: %v", jahat, err)
		}
	}

	info := semua[0]
	b, err := p.BacaBerkas(ctx, info.Hash, "index.html")
	if err != nil || b.MIME != "text/html; charset=utf-8" || !bytes.Contains(b.Data, []byte("menguap")) {
		t.Fatalf("baca berkas: %q %q %v", b.MIME, b.Data, err)
	}
	if _, err := p.BacaBerkas(ctx, info.Hash, "tidak-ada.html"); !errors.Is(err, ErrTidakDitemukan) {
		t.Fatalf("berkas hilang: %v", err)
	}
	if _, err := p.Ambil(ctx, "tidak-ada"); !errors.Is(err, ErrTidakDitemukan) {
		t.Fatalf("modul hilang: %v", err)
	}
}

func TestBasisDataTertutupMengembalikanGalat(t *testing.T) {
	ctx := context.Background()
	p, err := Buka(filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	pk := kemas(t, folderDasar(), nil)
	if err := p.Tutup(); err != nil {
		t.Fatal(err)
	}
	r := inti.Ringkasan{Format: inti.FormatRingkasan, Katalog: inti.Katalog{}, Objek: []string{}}
	cek := map[string]error{}
	_, cek["impor"] = p.Impor(ctx, pk)
	_, cek["ringkasan"] = p.Ringkasan(ctx, "x")
	_, cek["ekspor"] = p.Ekspor(ctx, &bytes.Buffer{}, OpsiEkspor{Untuk: &r})
	_, cek["daftar"] = p.Daftar(ctx, "", "")
	_, cek["ambil"] = p.Ambil(ctx, "x")
	_, cek["cari"] = p.Cari(ctx, "air", 1)
	_, cek["baca"] = p.BacaBerkas(ctx, "x", "y")
	_, cek["status"] = p.AmbilStatus(ctx)
	cek["riwayat"] = p.CatatRiwayat(ctx, "a", "b")
	for nama, err := range cek {
		if err == nil {
			t.Errorf("%s harus galat setelah basis data ditutup", nama)
		}
	}
}

func TestAmbilTeks(t *testing.T) {
	html := `<html><head><title>Judul Ganda</title><style>body{}</style><script>var rahasia = 1</script></head>
<body><!-- catatan --><h1>Air &amp; Udara</h1><template>abaikan</template><p>Hujan&nbsp;turun</p></body></html>`
	if got := AmbilTeks([]byte(html), "html"); got != "Air & Udara Hujan turun" {
		t.Fatalf("html: %q", got)
	}
	if got := AmbilTeks([]byte("# Judul\n\n**tebal** dan [tautan](x)"), "markdown"); got != "Judul tebal dan tautan x" {
		t.Fatalf("markdown: %q", got)
	}
	if got := AmbilTeks([]byte("a\xffbc"), "teks"); got != "a�b c" {
		t.Fatalf("teks: %q", got)
	}
	for mime, jenis := range map[string]string{
		"text/html; charset=utf-8": "html", "text/markdown": "markdown", "text/plain": "teks", "image/png": "",
	} {
		if jenisTeks(mime) != jenis {
			t.Fatalf("jenisTeks(%q)", mime)
		}
	}
}

func TestPotongTeksMenjagaUTF8(t *testing.T) {
	if potongTeks([]string{"a", "b"}) != "a\nb" {
		t.Fatal("teks pendek harus utuh")
	}
	panjang := strings.Repeat("é", PanjangIsiMaks)
	s := potongTeks([]string{"x" + panjang})
	if len(s) > PanjangIsiMaks || !strings.HasPrefix(s, "xé") || !strings.HasSuffix(s, "é") {
		t.Fatalf("panjang %d", len(s))
	}
}

func TestPecahCuplikan(t *testing.T) {
	got := PecahCuplikan("Air hujan turun deras")
	want := []Potongan{{Teks: "Air "}, {Teks: "hujan", Sorot: true}, {Teks: " turun "}, {Teks: "deras", Sorot: true}}
	if !slices.Equal(got, want) {
		t.Fatalf("%+v", got)
	}
	if len(PecahCuplikan("")) != 0 {
		t.Fatal("cuplikan kosong")
	}
}

func FuzzAmbilTeks(f *testing.F) {
	f.Add([]byte("<p>a</p>"), "html")
	f.Add([]byte("# a"), "markdown")
	f.Fuzz(func(t *testing.T, data []byte, jenis string) {
		s := AmbilTeks(data, jenis)
		if strings.ContainsRune(s, penandaAwal) || strings.ContainsRune(s, penandaAkhir) || !utf8Sah(s) {
			t.Fatalf("hasil tidak bersih: %q", s)
		}
	})
}

// uji adalah bagian testing.TB yang juga dimiliki *rapid.T.
type uji interface {
	Fatal(args ...any)
	Fatalf(format string, args ...any)
	Cleanup(f func())
}

func bantu(t uji) {
	if h, ok := t.(interface{ Helper() }); ok {
		h.Helper()
	}
}

func utf8Sah(s string) bool { return strings.ToValidUTF8(s, "") == s }
