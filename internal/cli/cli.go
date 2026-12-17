// Package cli berisi perintah baris pustaka. Semua pesan memakai Bahasa
// Indonesia agar mudah dipahami operator sekolah.
package cli

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/paket"
)

// Versi diisi saat rilis melalui -ldflags "-X ...cli.Versi=v1.0.0".
var Versi = "dev"

// Kode keluar program.
const (
	KeluarSukses = 0
	KeluarGagal  = 1
	KeluarPakai  = 2
)

type lingkungan struct {
	keluar io.Writer
	galat  io.Writer
	ctx    context.Context
}

type perintah struct {
	ringkas string
	pakai   string
	jalan   func(l *lingkungan, args []string) error
}

func daftarPerintah() map[string]perintah {
	return map[string]perintah{
		"kemas":      {"Mengemas folder modul menjadi paket .p3t", "pustaka kemas <folder-modul> -o paket.p3t [--penerbit NAMA] [--kunci privat.kunci] [--tanggal 2026-12-16]", jalanKemas},
		"periksa":    {"Memeriksa keutuhan dan tanda tangan paket", "pustaka periksa <paket.p3t> [--percaya publik.pub]", jalanPeriksa},
		"impor":      {"Memasukkan paket ke basis data sekolah", "pustaka impor <paket.p3t> [--db pustaka.db] [--percaya publik.pub] [--wajib-ttd]", jalanImpor},
		"ringkasan":  {"Menulis ringkasan isi sekolah untuk dibawa ke pusat gugus", "pustaka ringkasan -o ringkasan.json [--db pustaka.db] [--sekolah NAMA]", jalanRingkasan},
		"ekspor":     {"Membuat paket penuh, atau paket delta dengan --untuk", "pustaka ekspor -o paket.p3t [--untuk ringkasan.json] [--db pustaka.db] [--kunci privat.kunci] [--penerbit NAMA]", jalanEkspor},
		"layani":     {"Menyalakan server web di jaringan lokal", "pustaka layani [--alamat :8080] [--db pustaka.db] [--sekolah NAMA] [--kunci privat.kunci] [--penerbit NAMA]", jalanLayani},
		"tarik":      {"Mengambil modul yang belum dimiliki dari server sekolah lain", "pustaka tarik http://192.168.1.10:8080 [--db pustaka.db] [--percaya publik.pub] [--wajib-ttd]", jalanTarik},
		"cari":       {"Mencari modul dari baris perintah", "pustaka cari <kata ...> [--db pustaka.db]", jalanCari},
		"daftar":     {"Menampilkan daftar modul", "pustaka daftar [--db pustaka.db] [--mapel IPA] [--fase C]", jalanDaftar},
		"kunci-baru": {"Membuat pasangan kunci Ed25519 untuk penerbit", "pustaka kunci-baru -o penerbit", jalanKunciBaru},
		"versi":      {"Menampilkan versi program", "pustaka versi", jalanVersi},
	}
}

// Jalankan menjalankan perintah dari argumen baris perintah dan mengembalikan
// kode keluar.
func Jalankan(args []string, keluar, galat io.Writer) int {
	return jalankanKonteks(context.Background(), args, keluar, galat)
}

func jalankanKonteks(ctx context.Context, args []string, keluar, galat io.Writer) int {
	l := &lingkungan{keluar: keluar, galat: galat, ctx: ctx}
	if len(args) == 0 || args[0] == "bantuan" || args[0] == "-h" || args[0] == "--help" {
		bantuan(keluar)
		return KeluarSukses
	}
	p, ada := daftarPerintah()[args[0]]
	if !ada {
		fmt.Fprintf(galat, "Perintah %q tidak dikenal. Jalankan \"pustaka bantuan\".\n", args[0])
		return KeluarPakai
	}
	err := p.jalan(l, args[1:])
	var ep errPakai
	switch {
	case err == nil:
		return KeluarSukses
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintf(keluar, "Pemakaian: %s\n", p.pakai)
		return KeluarSukses
	case errors.As(err, &ep):
		fmt.Fprintf(galat, "Galat: %s\nPemakaian: %s\n", ep.pesan, p.pakai)
		return KeluarPakai
	default:
		fmt.Fprintf(galat, "Galat: %v\n", err)
		return KeluarGagal
	}
}

func bantuan(w io.Writer) {
	fmt.Fprintf(w, "pustaka %s: server modul belajar luring dan sinkronisasi lewat flashdisk atau LAN.\n\nPerintah:\n", Versi)
	ps := daftarPerintah()
	nama := make([]string, 0, len(ps))
	for n := range ps {
		nama = append(nama, n)
	}
	sort.Strings(nama)
	for _, n := range nama {
		fmt.Fprintf(w, "  %-11s %s\n", n, ps[n].ringkas)
	}
	fmt.Fprintln(w, "\nBasis data bawaan: pustaka.db, atau isi variabel PUSTAKA_DB.")
	fmt.Fprintln(w, "Rincian satu perintah: pustaka <perintah> --help")
}

type errPakai struct{ pesan string }

func (e errPakai) Error() string { return e.pesan }

func salahPakai(format string, a ...any) error { return errPakai{fmt.Sprintf(format, a...)} }

// daftarTeks adalah bendera yang boleh diulang.
type daftarTeks []string

func (d *daftarTeks) String() string     { return strings.Join(*d, ",") }
func (d *daftarTeks) Set(s string) error { *d = append(*d, s); return nil }

func setBendera(nama string) *flag.FlagSet {
	fs := flag.NewFlagSet(nama, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func benderaDB(fs *flag.FlagSet) *string {
	bawaan := os.Getenv("PUSTAKA_DB")
	if bawaan == "" {
		bawaan = "pustaka.db"
	}
	return fs.String("db", bawaan, "berkas basis data SQLite")
}

// urai mengizinkan bendera ditulis sebelum atau sesudah argumen posisi.
func urai(fs *flag.FlagSet, args []string) ([]string, error) {
	var posisi []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, salahPakai("%v", err)
		}
		if fs.NArg() == 0 {
			return posisi, nil
		}
		posisi = append(posisi, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func harusSatu(posisi []string, nama string) error {
	if len(posisi) != 1 {
		return salahPakai("perlu %s", nama)
	}
	return nil
}

func bacaKunciPrivat(jalur string) (ed25519.PrivateKey, error) {
	if jalur == "" {
		return nil, nil
	}
	b, err := os.ReadFile(jalur)
	if err != nil {
		return nil, err
	}
	return paket.UraiPrivat(b)
}

func bacaKunciPercaya(jalur []string) ([]ed25519.PublicKey, error) {
	var hasil []ed25519.PublicKey
	for _, j := range jalur {
		b, err := os.ReadFile(j)
		if err != nil {
			return nil, err
		}
		k, err := paket.UraiPublik(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", j, err)
		}
		hasil = append(hasil, k)
	}
	return hasil, nil
}

// tulisAtomik menulis berkas sementara di folder tujuan lalu mengganti nama,
// sehingga berkas tujuan tidak pernah setengah jadi.
func tulisAtomik(jalur string, tulis func(w io.Writer) error) (err error) {
	dir := filepath.Dir(jalur)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(jalur)+".*.sementara")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if err = tmp.Chmod(0o644); err != nil {
		return err
	}
	if err = tulis(tmp); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), jalur)
}

func tulisJSON(jalur string, v any) error {
	return tulisAtomik(jalur, func(w io.Writer) error {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	})
}

func jalanVersi(l *lingkungan, args []string) error {
	if _, err := urai(setBendera("versi"), args); err != nil {
		return err
	}
	fmt.Fprintf(l.keluar, "pustaka %s\n", Versi)
	return nil
}

func jalanKunciBaru(l *lingkungan, args []string) error {
	fs := setBendera("kunci-baru")
	keluaran := fs.String("o", "", "awalan nama berkas kunci")
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if *keluaran == "" || len(posisi) > 0 {
		return salahPakai("perlu -o NAMA")
	}
	privat, publik := *keluaran+".kunci", *keluaran+".pub"
	for _, j := range []string{privat, publik} {
		if _, err := os.Stat(j); err == nil {
			return fmt.Errorf("%s sudah ada; pilih nama lain agar kunci lama tidak tertimpa", j)
		}
	}
	pub, priv, err := paket.KunciBaru(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(privat, []byte(paket.TeksPrivat(priv)), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(publik, []byte(paket.TeksPublik(pub)), 0o644); err != nil { //nolint:gosec // kunci publik memang untuk dibagikan
		return err
	}
	fmt.Fprintf(l.keluar, "Kunci dibuat.\n  Rahasia : %s (simpan, jangan dibagikan)\n  Publik  : %s (bagikan ke sekolah)\n  Sidik   : %s\n", privat, publik, paket.SidikJari(pub))
	return nil
}
