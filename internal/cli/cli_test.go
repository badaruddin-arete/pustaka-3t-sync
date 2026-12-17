package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/pustaka"
)

// folderContoh menunjuk lima modul contoh di repositori.
var folderContoh = filepath.Join("..", "..", "contoh", "modul")

type hasil struct {
	kode          int
	keluar, galat string
}

func jalan(t *testing.T, args ...string) hasil {
	t.Helper()
	var k, g bytes.Buffer
	kode := Jalankan(args, &k, &g)
	return hasil{kode, k.String(), g.String()}
}

func harus(t *testing.T, h hasil, kode int, potongan string) {
	t.Helper()
	if h.kode != kode || !strings.Contains(h.keluar+h.galat, potongan) {
		t.Fatalf("kode %d (ingin %d), harus memuat %q\nkeluar: %s\ngalat: %s", h.kode, kode, potongan, h.keluar, h.galat)
	}
}

func TestBantuanVersiDanPerintahAsing(t *testing.T) {
	for _, args := range [][]string{nil, {"bantuan"}, {"-h"}, {"--help"}} {
		harus(t, jalan(t, args...), KeluarSukses, "Perintah:")
	}
	harus(t, jalan(t, "versi"), KeluarSukses, "pustaka dev")
	harus(t, jalan(t, "versi", "--lain"), KeluarPakai, "Pemakaian: pustaka versi")
	harus(t, jalan(t, "terbang"), KeluarPakai, `Perintah "terbang" tidak dikenal`)
	for nama := range daftarPerintah() {
		harus(t, jalan(t, nama, "--help"), KeluarSukses, "Pemakaian: pustaka "+nama)
	}
}

func TestAlurFlashdisk(t *testing.T) {
	dir := t.TempDir()
	j := func(nama string) string { return filepath.Join(dir, nama) }

	harus(t, jalan(t, "kunci-baru", "-o", j("gugus")), KeluarSukses, "Sidik")
	harus(t, jalan(t, "kunci-baru", "-o", j("gugus")), KeluarGagal, "sudah ada")
	harus(t, jalan(t, "kunci-baru"), KeluarPakai, "perlu -o NAMA")
	if info, err := os.Stat(j("gugus.kunci")); err != nil || (info.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/') {
		t.Fatalf("kunci privat harus hanya bisa dibaca pemilik: %v %v", info, err)
	}

	kemas := []string{"kemas", folderContoh, "-o", j("pusat.p3t"), "--kunci", j("gugus.kunci"), "--penerbit", "Gugus 3", "--tanggal", "2026-12-16"}
	harus(t, jalan(t, kemas...), KeluarSukses, "Modul : 5")
	pertama, _ := os.ReadFile(j("pusat.p3t"))
	harus(t, jalan(t, kemas...), KeluarSukses, "Tanda tangan: ada")
	kedua, _ := os.ReadFile(j("pusat.p3t"))
	if !bytes.Equal(pertama, kedua) {
		t.Fatal("pengemasan ulang dengan tanggal sama harus menghasilkan bita yang sama")
	}
	if sisa, _ := filepath.Glob(j(".*sementara")); len(sisa) != 0 {
		t.Fatalf("berkas sementara tertinggal: %v", sisa)
	}

	harus(t, jalan(t, "periksa", j("pusat.p3t"), "--percaya", j("gugus.pub")), KeluarSukses, "Tanda tangan: sah")
	harus(t, jalan(t, "kunci-baru", "-o", j("lain")), KeluarSukses, "Sidik")
	harus(t, jalan(t, "periksa", j("pusat.p3t"), "--percaya", j("lain.pub")), KeluarGagal, "Galat:")

	t.Setenv("PUSTAKA_DB", j("pusat.db"))
	harus(t, jalan(t, "impor", j("pusat.p3t"), "--wajib-ttd", "--percaya", j("gugus.pub")), KeluarSukses, "Modul baru      : 5")
	harus(t, jalan(t, "daftar"), KeluarSukses, "ipa-siklus-air")
	harus(t, jalan(t, "daftar", "--mapel", "IPA", "--fase", "c"), KeluarSukses, "Siklus Air")
	harus(t, jalan(t, "cari", "hujan"), KeluarSukses, "[ipa-siklus-air]")
	harus(t, jalan(t, "cari", `"))) NEAR( zzqx`), KeluarSukses, "Tidak ada modul yang cocok.")

	sekolah := []string{"--db", j("sekolah.db")}
	harus(t, jalan(t, "daftar", sekolah[0], sekolah[1]), KeluarSukses, "Belum ada modul")
	harus(t, jalan(t, append([]string{"ringkasan", "-o", j("ringkasan.json"), "--sekolah", "SD 2"}, sekolah...)...), KeluarSukses, "0 modul")
	harus(t, jalan(t, "ekspor", "-o", j("delta.p3t"), "--untuk", j("ringkasan.json"), "--kunci", j("gugus.kunci")), KeluarSukses, "Paket delta ditulis")
	harus(t, jalan(t, append([]string{"impor", j("delta.p3t"), "--wajib-ttd"}, sekolah...)...), KeluarSukses, "Modul baru      : 5")

	// Ringkasan dengan BOM dari Notepad Windows tetap terbaca.
	harus(t, jalan(t, append([]string{"ringkasan", "-o", j("ringkasan.json")}, sekolah...)...), KeluarSukses, "5 modul")
	isi, _ := os.ReadFile(j("ringkasan.json"))
	if err := os.WriteFile(j("ringkasan-bom.json"), append([]byte("\xef\xbb\xbf"), isi...), 0o644); err != nil {
		t.Fatal(err)
	}
	harus(t, jalan(t, "ekspor", "-o", j("kosong.p3t"), "--untuk", j("ringkasan-bom.json")), KeluarSukses, "sudah mutakhir")
	harus(t, jalan(t, "ekspor", "-o", j("penuh.p3t")), KeluarSukses, "Paket penuh ditulis")

	// Paket tanpa tanda tangan ditolak bila tanda tangan diwajibkan.
	harus(t, jalan(t, "kemas", folderContoh, "-o", j("polos.p3t"), "--tanggal", "2026-12-16T07:00:00+07:00"), KeluarSukses, "Tanda tangan: tidak ada")
	harus(t, jalan(t, append([]string{"impor", j("polos.p3t"), "--wajib-ttd"}, sekolah...)...), KeluarGagal, "Galat:")
	harus(t, jalan(t, "periksa", j("polos.p3t")), KeluarSukses, "Tanda tangan: tidak ada")
}

func TestGalatPemakaianDanBerkas(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PUSTAKA_DB", filepath.Join(dir, "p.db"))
	j := func(nama string) string { return filepath.Join(dir, nama) }
	if err := os.WriteFile(j("rusak.json"), []byte(`{"format":1,"lain":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(j("salah.json"), []byte(`{"format":7,"katalog":{},"objek":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(j("rusak.kunci"), []byte("bukan kunci"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args     []string
		kode     int
		potongan string
	}{
		{[]string{"kemas", folderContoh}, KeluarPakai, "perlu -o paket.p3t"},
		{[]string{"kemas", "a", "b", "-o", j("x.p3t")}, KeluarPakai, "perlu satu folder modul"},
		{[]string{"kemas", folderContoh, "-o", j("x.p3t"), "--tanggal", "kemarin"}, KeluarPakai, "--tanggal harus"},
		{[]string{"kemas", folderContoh, "-o", j("x.p3t"), "--kunci", j("tidak-ada.kunci")}, KeluarGagal, "Galat:"},
		{[]string{"kemas", folderContoh, "-o", j("x.p3t"), "--kunci", j("rusak.kunci")}, KeluarGagal, "Galat:"},
		{[]string{"kemas", j("kosong"), "-o", j("x.p3t")}, KeluarGagal, "Galat:"},
		{[]string{"kemas", folderContoh, "-o", filepath.Join(dir, "tidak", "ada", "x.p3t")}, KeluarGagal, "Galat:"},
		{[]string{"periksa"}, KeluarPakai, "perlu satu berkas paket"},
		{[]string{"periksa", j("tidak-ada.p3t")}, KeluarGagal, "Galat:"},
		{[]string{"periksa", j("rusak.json")}, KeluarGagal, "Galat:"},
		{[]string{"periksa", j("x.p3t"), "--percaya", j("tidak-ada.pub")}, KeluarGagal, "Galat:"},
		{[]string{"periksa", j("x.p3t"), "--percaya", j("rusak.kunci")}, KeluarGagal, "rusak.kunci"},
		{[]string{"impor"}, KeluarPakai, "perlu satu berkas paket"},
		{[]string{"impor", j("tidak-ada.p3t")}, KeluarGagal, "Galat:"},
		{[]string{"impor", j("x.p3t"), "--percaya", j("tidak-ada.pub")}, KeluarGagal, "Galat:"},
		{[]string{"ringkasan"}, KeluarPakai, "perlu -o ringkasan.json"},
		{[]string{"ekspor"}, KeluarPakai, "perlu -o paket.p3t"},
		{[]string{"ekspor", "-o", j("e.p3t")}, KeluarGagal, "belum berisi modul"},
		{[]string{"ekspor", "-o", j("e.p3t"), "--untuk", j("tidak-ada.json")}, KeluarGagal, "Galat:"},
		{[]string{"ekspor", "-o", j("e.p3t"), "--untuk", j("rusak.json")}, KeluarGagal, "rusak.json"},
		{[]string{"ekspor", "-o", j("e.p3t"), "--untuk", j("salah.json")}, KeluarGagal, "salah.json"},
		{[]string{"ekspor", "-o", j("e.p3t"), "--kunci", j("rusak.kunci")}, KeluarGagal, "Galat:"},
		{[]string{"cari"}, KeluarPakai, "perlu kata yang dicari"},
		{[]string{"daftar", "lebih"}, KeluarPakai, "argumen berlebih"},
		{[]string{"daftar", "--tidak-dikenal"}, KeluarPakai, "Pemakaian"},
		{[]string{"layani", "lebih"}, KeluarPakai, "argumen berlebih"},
		{[]string{"layani", "--kunci", j("rusak.kunci")}, KeluarGagal, "Galat:"},
		{[]string{"tarik"}, KeluarPakai, "perlu alamat server"},
		{[]string{"tarik", "ftp://contoh"}, KeluarPakai, "http://"},
		{[]string{"tarik", "http://127.0.0.1:1", "--percaya", j("tidak-ada.pub")}, KeluarGagal, "Galat:"},
	} {
		harus(t, jalan(t, c.args...), c.kode, c.potongan)
	}
	// Basis data di folder yang tidak ada.
	db := []string{"--db", filepath.Join(dir, "tidak", "ada", "p.db")}
	for _, args := range [][]string{
		{"daftar"}, {"cari", "air"}, {"ringkasan", "-o", j("r.json")}, {"ekspor", "-o", j("e.p3t")}, {"layani"}, {"tarik", "http://127.0.0.1:1"},
	} {
		harus(t, jalan(t, append(args, db...)...), KeluarGagal, "Galat:")
	}
	harus(t, jalan(t, "kemas", folderContoh, "-o", j("x.p3t")), KeluarSukses, "Modul : 5")
	harus(t, jalan(t, append([]string{"impor", j("x.p3t")}, db...)...), KeluarGagal, "Galat:")
	harus(t, jalan(t, "ringkasan", "-o", filepath.Join(dir, "tidak", "ada", "r.json")), KeluarGagal, "Galat:")
}

func TestTanggalTerbit(t *testing.T) {
	asli := sekarang
	t.Cleanup(func() { sekarang = asli })
	sekarang = func() time.Time { return time.Date(2026, 12, 16, 15, 4, 5, 0, time.FixedZone("WIB", 7*3600)) }

	t.Setenv("SOURCE_DATE_EPOCH", "")
	for masukan, ingin := range map[string]string{
		"":                          "2026-12-16T00:00:00Z",
		"2026-12-01":                "2026-12-01T00:00:00Z",
		"2026-12-01T07:00:00+07:00": "2026-12-01T00:00:00Z",
	} {
		if got, err := tanggalTerbit(masukan); err != nil || got != ingin {
			t.Fatalf("%q: %q %v", masukan, got, err)
		}
	}
	t.Setenv("SOURCE_DATE_EPOCH", "1797379200")
	if got, err := tanggalTerbit(""); err != nil || got != "2026-12-16T00:00:00Z" {
		t.Fatalf("SOURCE_DATE_EPOCH: %q %v", got, err)
	}
	t.Setenv("SOURCE_DATE_EPOCH", "besok")
	if _, err := tanggalTerbit(""); err == nil {
		t.Fatal("SOURCE_DATE_EPOCH tidak sah harus galat")
	}
}

// penampung adalah bytes.Buffer yang aman dipakai dua goroutine.
type penampung struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (p *penampung) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.b.Write(b)
}

func (p *penampung) String() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.b.String()
}

func TestLayaniDanTarikLAN(t *testing.T) {
	dir := t.TempDir()
	j := func(nama string) string { return filepath.Join(dir, nama) }
	harus(t, jalan(t, "kunci-baru", "-o", j("pusat")), KeluarSukses, "Sidik")
	harus(t, jalan(t, "kemas", folderContoh, "-o", j("pusat.p3t"), "--tanggal", "2026-12-16"), KeluarSukses, "Modul : 5")
	harus(t, jalan(t, "impor", j("pusat.p3t"), "--db", j("pusat.db")), KeluarSukses, "Modul baru")

	asli := konteksLayani
	t.Cleanup(func() { konteksLayani = asli })
	ctx, hentikan := context.WithCancel(context.Background())
	konteksLayani = func(context.Context) (context.Context, context.CancelFunc) { return ctx, hentikan }

	keluar := &penampung{}
	selesai := make(chan int, 1)
	go func() {
		selesai <- Jalankan([]string{"layani", "--alamat", "127.0.0.1:0", "--db", j("pusat.db"), "--sekolah", "Pusat Gugus",
			"--kunci", j("pusat.kunci"), "--penerbit", "Pusat Gugus"}, keluar, io.Discard)
	}()
	pola := regexp.MustCompile(`http://127\.0\.0\.1:\d+`)
	var alamat string
	for range 200 {
		if alamat = pola.FindString(keluar.String()); alamat != "" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if alamat == "" {
		t.Fatalf("server tidak menyala: %s", keluar.String())
	}

	sekolah := []string{"--db", j("sekolah.db"), "--sekolah", "SD 2"}
	harus(t, jalan(t, append([]string{"tarik", alamat + "/", "--wajib-ttd", "--percaya", j("pusat.pub")}, sekolah...)...), KeluarSukses, "Modul baru      : 5")
	harus(t, jalan(t, append([]string{"tarik", alamat}, sekolah...)...), KeluarSukses, "Sudah mutakhir")
	harus(t, jalan(t, "layani", "--alamat", strings.TrimPrefix(alamat, "http://"), "--db", j("lain.db")), KeluarGagal, "tidak dapat mendengar")

	hentikan()
	select {
	case kode := <-selesai:
		if kode != KeluarSukses || !strings.Contains(keluar.String(), "Server berhenti.") {
			t.Fatalf("layani harus berhenti rapi: %d %s", kode, keluar.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("layani tidak berhenti")
	}
	harus(t, jalan(t, "tarik", alamat, "--db", j("sekolah.db")), KeluarGagal, "tidak dapat menghubungi")
}

func TestTarikMenanganiJawabanBuruk(t *testing.T) {
	dir := t.TempDir()
	db := []string{"--db", filepath.Join(dir, "s.db")}
	var jawab http.HandlerFunc
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { jawab(w, r) }))
	t.Cleanup(srv.Close)

	jawab = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"galat":"ringkasan rusak"}`))
	}
	harus(t, jalan(t, append([]string{"tarik", srv.URL}, db...)...), KeluarGagal, "ringkasan rusak")

	jawab = func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("bukan paket")) }
	harus(t, jalan(t, append([]string{"tarik", srv.URL}, db...)...), KeluarGagal, "Galat:")

	jawab = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("separuh"))
	}
	harus(t, jalan(t, append([]string{"tarik", srv.URL}, db...)...), KeluarGagal, "unduhan terputus")
}

func TestAlamatLokal(t *testing.T) {
	if a := alamatLokal(&net.UnixAddr{Name: "/tmp/s", Net: "unix"}); len(a) != 1 || a[0] != "http:///tmp/s" {
		t.Fatalf("unix: %v", a)
	}
	if a := alamatLokal(&net.TCPAddr{IP: net.IPv4(192, 168, 1, 10), Port: 8080}); a[0] != "http://192.168.1.10:8080" {
		t.Fatalf("tcp: %v", a)
	}
	if a := alamatLokal(&net.TCPAddr{IP: net.IPv4zero, Port: 8080}); a[0] != "http://localhost:8080" {
		t.Fatalf("semua antarmuka: %v", a)
	}
}

func TestUkuranManusia(t *testing.T) {
	for n, ingin := range map[int64]string{0: "0 B", 1023: "1023 B", 1536: "1,5 KB", 5 << 20: "5,0 MB", 3 << 30: "3,0 GB", 5 << 40: "5120,0 GB"} {
		if got := ukuranManusia(n); got != ingin {
			t.Fatalf("%d: %q", n, got)
		}
	}
}

func TestTulisAtomikGagalTidakMeninggalkanSisa(t *testing.T) {
	dir := t.TempDir()
	tujuan := filepath.Join(dir, "a.json")
	err := tulisAtomik(tujuan, func(io.Writer) error { return errors.New("gagal menulis") })
	if err == nil {
		t.Fatal("galat harus diteruskan")
	}
	if sisa, _ := os.ReadDir(dir); len(sisa) != 0 {
		t.Fatalf("sisa berkas: %v", sisa)
	}
	if err := tulisJSON(tujuan, map[string]int{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(tujuan); string(b) != "{\n  \"a\": 1\n}\n" {
		t.Fatalf("isi: %q", b)
	}
}

func TestCetakHasilImporKonflik(t *testing.T) {
	var b bytes.Buffer
	cetakHasilImpor(&b, pustaka.HasilImpor{Konflik: []string{"ipa-siklus-air"}})
	if !strings.Contains(b.String(), "Perhatian: modul ipa-siklus-air") {
		t.Fatal(b.String())
	}
	if salahPakai("perlu %s", "x").Error() != "perlu x" {
		t.Fatal("errPakai")
	}
}
