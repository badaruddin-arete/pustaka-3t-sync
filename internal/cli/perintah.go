package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/paket"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/pustaka"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/server"
)

// sekarang dapat diganti dalam pengujian.
var sekarang = time.Now

// tanggalTerbit menentukan tanggal terbit modul: dari --tanggal, dari
// SOURCE_DATE_EPOCH agar pengemasan dapat diulang, atau tanggal hari ini.
func tanggalTerbit(nilai string) (string, error) {
	const format = "2006-01-02T15:04:05Z"
	if nilai != "" {
		if t, err := time.Parse("2006-01-02", nilai); err == nil {
			return t.UTC().Format(format), nil
		}
		t, err := time.Parse(time.RFC3339, nilai)
		if err != nil {
			return "", salahPakai("--tanggal harus berbentuk 2026-12-16 atau RFC 3339")
		}
		return t.UTC().Format(format), nil
	}
	if s := os.Getenv("SOURCE_DATE_EPOCH"); s != "" {
		detik, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return "", fmt.Errorf("SOURCE_DATE_EPOCH tidak sah: %w", err)
		}
		return time.Unix(detik, 0).UTC().Format(format), nil
	}
	return sekarang().UTC().Truncate(24 * time.Hour).Format(format), nil
}

func jalanKemas(l *lingkungan, args []string) error {
	fs := setBendera("kemas")
	keluaran := fs.String("o", "", "berkas paket keluaran")
	penerbit := fs.String("penerbit", "", "nama penerbit paket")
	kunci := fs.String("kunci", "", "kunci privat untuk menandatangani")
	tanggal := fs.String("tanggal", "", "tanggal terbit modul")
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if err := harusSatu(posisi, "satu folder modul"); err != nil {
		return err
	}
	if *keluaran == "" {
		return salahPakai("perlu -o paket.p3t")
	}
	terbit, err := tanggalTerbit(*tanggal)
	if err != nil {
		return err
	}
	k, err := bacaKunciPrivat(*kunci)
	if err != nil {
		return err
	}
	sf, err := paket.PindaiFolder(os.DirFS(posisi[0]), terbit)
	if err != nil {
		return err
	}
	var mf inti.Manifest
	err = tulisAtomik(*keluaran, func(w io.Writer) error {
		var e error
		mf, e = paket.Tulis(w, paket.Isi{Jenis: inti.JenisPenuh, Penerbit: *penerbit, Modul: sf.Modul, Objek: sf.Objek()}, sf.Penyedia(), k, 0)
		return e
	})
	if err != nil {
		return err
	}
	info, err := os.Stat(*keluaran)
	if err != nil {
		return err
	}
	fmt.Fprintf(l.keluar, "Paket dibuat: %s\n  Modul : %d\n  Berkas: %d objek unik\n  Ukuran: %s\n  Tanda tangan: %s\n",
		*keluaran, len(mf.Modul), len(mf.Objek), ukuranManusia(info.Size()), keteranganKunci(k))
	return nil
}

func keteranganKunci(k []byte) string {
	if k == nil {
		return "tidak ada"
	}
	return "ada"
}

type benderaPaket struct {
	percaya  daftarTeks
	wajibTTD *bool
}

func tambahBenderaPaket(fs *flag.FlagSet) *benderaPaket {
	b := &benderaPaket{}
	fs.Var(&b.percaya, "percaya", "kunci publik penerbit tepercaya (boleh diulang)")
	b.wajibTTD = fs.Bool("wajib-ttd", false, "tolak paket tanpa tanda tangan")
	return b
}

func (b *benderaPaket) opsi() (paket.Opsi, error) {
	k, err := bacaKunciPercaya(b.percaya)
	if err != nil {
		return paket.Opsi{}, err
	}
	return paket.Opsi{KunciPercaya: k, WajibTandaTangan: *b.wajibTTD}, nil
}

func bukaPaket(jalur string, opsi paket.Opsi) (*paket.Paket, func(), error) {
	f, err := os.Open(jalur)
	if err != nil {
		return nil, nil, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	pk, err := paket.Buka(f, info.Size(), opsi)
	if err != nil {
		_ = f.Close()
		return nil, nil, fmt.Errorf("%s: %w", jalur, err)
	}
	return pk, func() { pk.Tutup(); _ = f.Close() }, nil
}

func jalanPeriksa(l *lingkungan, args []string) error {
	fs := setBendera("periksa")
	bp := tambahBenderaPaket(fs)
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if err := harusSatu(posisi, "satu berkas paket"); err != nil {
		return err
	}
	opsi, err := bp.opsi()
	if err != nil {
		return err
	}
	pk, tutup, err := bukaPaket(posisi[0], opsi)
	if err != nil {
		return err
	}
	defer tutup()
	if err := pk.PeriksaSemua(); err != nil {
		return err
	}
	mf := pk.Manifest
	fmt.Fprintf(l.keluar, "Paket utuh: %s\n  Jenis : %s\n  Modul : %d\n  Objek : %d\n", posisi[0], mf.Jenis, len(mf.Modul), len(mf.Objek))
	if mf.Penerbit != "" {
		fmt.Fprintf(l.keluar, "  Penerbit: %s\n", mf.Penerbit)
	}
	if pk.Bertanda {
		fmt.Fprintf(l.keluar, "  Tanda tangan: sah, sidik jari %s\n", paket.SidikJari(pk.KunciPenerbit))
	} else {
		fmt.Fprintln(l.keluar, "  Tanda tangan: tidak ada")
	}
	for _, m := range mf.Modul {
		fmt.Fprintf(l.keluar, "  - %s %s: %s (%s, fase %s)\n", m.ID, m.Versi, m.Judul, m.Mapel, m.Fase)
	}
	return nil
}

func bukaPustaka(jalur string) (*pustaka.Pustaka, error) {
	return pustaka.Buka(jalur)
}

func jalanImpor(l *lingkungan, args []string) error {
	fs := setBendera("impor")
	db := benderaDB(fs)
	bp := tambahBenderaPaket(fs)
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if err := harusSatu(posisi, "satu berkas paket"); err != nil {
		return err
	}
	opsi, err := bp.opsi()
	if err != nil {
		return err
	}
	pk, tutup, err := bukaPaket(posisi[0], opsi)
	if err != nil {
		return err
	}
	defer tutup()
	p, err := bukaPustaka(*db)
	if err != nil {
		return err
	}
	defer func() { _ = p.Tutup() }()
	h, err := p.Impor(l.ctx, pk)
	if err != nil {
		return fmt.Errorf("impor dibatalkan, basis data tidak berubah: %w", err)
	}
	cetakHasilImpor(l.keluar, h)
	return nil
}

func cetakHasilImpor(w io.Writer, h pustaka.HasilImpor) {
	fmt.Fprintf(w, "Impor selesai.\n  Modul baru      : %d\n  Modul diperbarui: %d\n  Konflik         : %d\n  Dilewati        : %d\n  Objek baru      : %d\n",
		len(h.Baru), len(h.Diperbarui), len(h.Konflik), h.Dilewati, h.ObjekBaru)
	if len(h.Konflik) > 0 {
		fmt.Fprintf(w, "Perhatian: modul %s punya dua isi berbeda dengan versi sama. Keduanya disimpan; minta penyusun menaikkan versi.\n",
			strings.Join(h.Konflik, ", "))
	}
}

func jalanRingkasan(l *lingkungan, args []string) error {
	fs := setBendera("ringkasan")
	db := benderaDB(fs)
	keluaran := fs.String("o", "", "berkas ringkasan keluaran")
	sekolah := fs.String("sekolah", "", "nama sekolah")
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if *keluaran == "" || len(posisi) > 0 {
		return salahPakai("perlu -o ringkasan.json")
	}
	p, err := bukaPustaka(*db)
	if err != nil {
		return err
	}
	defer func() { _ = p.Tutup() }()
	r, err := p.Ringkasan(l.ctx, *sekolah)
	if err != nil {
		return err
	}
	if err := tulisJSON(*keluaran, r); err != nil {
		return err
	}
	fmt.Fprintf(l.keluar, "Ringkasan ditulis: %s (%d modul, %d objek). Bawa berkas ini ke pusat gugus.\n", *keluaran, len(r.Katalog), len(r.Objek))
	return nil
}

func bacaRingkasan(jalur string) (*inti.Ringkasan, error) {
	b, err := os.ReadFile(jalur)
	if err != nil {
		return nil, err
	}
	var r inti.Ringkasan
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("%s: %w", jalur, err)
	}
	if err := r.Validasi(); err != nil {
		return nil, fmt.Errorf("%s: %w", jalur, err)
	}
	return &r, nil
}

func jalanEkspor(l *lingkungan, args []string) error {
	fs := setBendera("ekspor")
	db := benderaDB(fs)
	keluaran := fs.String("o", "", "berkas paket keluaran")
	untuk := fs.String("untuk", "", "ringkasan sekolah tujuan untuk paket delta")
	kunci := fs.String("kunci", "", "kunci privat untuk menandatangani")
	penerbit := fs.String("penerbit", "", "nama penerbit paket")
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if *keluaran == "" || len(posisi) > 0 {
		return salahPakai("perlu -o paket.p3t")
	}
	opsi := pustaka.OpsiEkspor{Penerbit: *penerbit}
	if opsi.Kunci, err = bacaKunciPrivat(*kunci); err != nil {
		return err
	}
	if *untuk != "" {
		if opsi.Untuk, err = bacaRingkasan(*untuk); err != nil {
			return err
		}
	}
	p, err := bukaPustaka(*db)
	if err != nil {
		return err
	}
	defer func() { _ = p.Tutup() }()
	var mf inti.Manifest
	err = tulisAtomik(*keluaran, func(w io.Writer) error {
		var e error
		mf, e = p.Ekspor(l.ctx, w, opsi)
		return e
	})
	if err != nil {
		return err
	}
	if mf.Jenis == inti.JenisDelta && len(mf.Modul) == 0 {
		fmt.Fprintf(l.keluar, "Sekolah tujuan sudah mutakhir. Paket kosong tetap ditulis: %s\n", *keluaran)
		return nil
	}
	fmt.Fprintf(l.keluar, "Paket %s ditulis: %s (%d modul, %d objek)\n", mf.Jenis, *keluaran, len(mf.Modul), len(mf.Objek))
	return nil
}

// konteksLayani dapat diganti dalam pengujian.
var konteksLayani = func(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, os.Interrupt)
}

func jalanLayani(l *lingkungan, args []string) error {
	fs := setBendera("layani")
	db := benderaDB(fs)
	alamat := fs.String("alamat", ":8080", "alamat dengar")
	sekolah := fs.String("sekolah", "", "nama sekolah")
	kunci := fs.String("kunci", "", "kunci privat untuk menandatangani paket delta")
	penerbit := fs.String("penerbit", "", "nama penerbit paket delta")
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if len(posisi) > 0 {
		return salahPakai("argumen berlebih: %s", strings.Join(posisi, " "))
	}
	k, err := bacaKunciPrivat(*kunci)
	if err != nil {
		return err
	}
	p, err := bukaPustaka(*db)
	if err != nil {
		return err
	}
	defer func() { _ = p.Tutup() }()
	ln, err := (&net.ListenConfig{}).Listen(l.ctx, "tcp", *alamat)
	if err != nil {
		return fmt.Errorf("tidak dapat mendengar di %s: %w", *alamat, err)
	}
	srv := &http.Server{
		Handler:           server.Baru(p, server.Opsi{Sekolah: *sekolah, Penerbit: *penerbit, Versi: Versi, Kunci: k}),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	ctx, batal := konteksLayani(l.ctx)
	defer batal()
	selesai := make(chan error, 1)
	go func() { selesai <- srv.Serve(ln) }()
	fmt.Fprintln(l.keluar, "Pustaka menyala. Buka salah satu alamat ini di peramban:")
	for _, a := range alamatLokal(ln.Addr()) {
		fmt.Fprintf(l.keluar, "  %s\n", a)
	}
	fmt.Fprintln(l.keluar, "Tekan Ctrl+C untuk berhenti.")
	select {
	case err := <-selesai:
		return err
	case <-ctx.Done():
	}
	tutup, batalTutup := context.WithTimeout(context.Background(), 5*time.Second)
	defer batalTutup()
	if err := srv.Shutdown(tutup); err != nil {
		return err
	}
	fmt.Fprintln(l.keluar, "Server berhenti.")
	return nil
}

// alamatLokal menyusun alamat yang dapat dibuka dari perangkat lain di LAN.
func alamatLokal(a net.Addr) []string {
	tcp, ok := a.(*net.TCPAddr)
	if !ok {
		return []string{"http://" + a.String()}
	}
	port := strconv.Itoa(tcp.Port)
	if !tcp.IP.IsUnspecified() {
		return []string{"http://" + net.JoinHostPort(tcp.IP.String(), port)}
	}
	hasil := []string{"http://localhost:" + port}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return hasil
	}
	for _, x := range addrs {
		if ipn, ok := x.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLoopback() && !ipn.IP.IsLinkLocalUnicast() {
			hasil = append(hasil, "http://"+net.JoinHostPort(ipn.IP.String(), port))
		}
	}
	return hasil
}

// klienTarik dapat diganti dalam pengujian.
var klienTarik = &http.Client{Transport: &http.Transport{
	Proxy:                 nil,
	ResponseHeaderTimeout: 5 * time.Minute,
	DialContext:           (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
}}

func jalanTarik(l *lingkungan, args []string) error {
	fs := setBendera("tarik")
	db := benderaDB(fs)
	sekolah := fs.String("sekolah", "", "nama sekolah ini")
	bp := tambahBenderaPaket(fs)
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if err := harusSatu(posisi, "alamat server, misalnya http://192.168.1.10:8080"); err != nil {
		return err
	}
	u, err := url.Parse(strings.TrimRight(posisi[0], "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return salahPakai("alamat harus diawali http:// atau https://")
	}
	opsi, err := bp.opsi()
	if err != nil {
		return err
	}
	p, err := bukaPustaka(*db)
	if err != nil {
		return err
	}
	defer func() { _ = p.Tutup() }()
	r, err := p.Ringkasan(l.ctx, *sekolah)
	if err != nil {
		return err
	}
	badan, err := json.Marshal(r)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(l.ctx, http.MethodPost, u.String()+"/api/paket-delta", bytes.NewReader(badan))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := klienTarik.Do(req)
	if err != nil {
		return fmt.Errorf("tidak dapat menghubungi %s: %w", u.Host, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		var g struct {
			Galat string `json:"galat"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&g)
		return fmt.Errorf("server menjawab %s: %s", resp.Status, g.Galat)
	}
	tmp, err := os.CreateTemp("", "pustaka-tarik-*.p3t")
	if err != nil {
		return err
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, paket.BatasPaketBawaan+1))
	if err != nil {
		return fmt.Errorf("unduhan terputus: %w", err)
	}
	if n > paket.BatasPaketBawaan {
		return errors.New("paket dari server melebihi batas ukuran")
	}
	pk, err := paket.Buka(tmp, n, opsi)
	if err != nil {
		return err
	}
	defer pk.Tutup()
	if len(pk.Manifest.Modul) == 0 {
		fmt.Fprintln(l.keluar, "Sudah mutakhir. Tidak ada modul baru di server itu.")
		return nil
	}
	h, err := p.Impor(l.ctx, pk)
	if err != nil {
		return fmt.Errorf("impor dibatalkan, basis data tidak berubah: %w", err)
	}
	cetakHasilImpor(l.keluar, h)
	return nil
}

func jalanCari(l *lingkungan, args []string) error {
	fs := setBendera("cari")
	db := benderaDB(fs)
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if len(posisi) == 0 {
		return salahPakai("perlu kata yang dicari")
	}
	p, err := bukaPustaka(*db)
	if err != nil {
		return err
	}
	defer func() { _ = p.Tutup() }()
	hs, err := p.Cari(l.ctx, strings.Join(posisi, " "), 20)
	if err != nil {
		return err
	}
	if len(hs) == 0 {
		fmt.Fprintln(l.keluar, "Tidak ada modul yang cocok.")
		return nil
	}
	for _, h := range hs {
		var b strings.Builder
		for _, c := range h.Cuplikan {
			if c.Sorot {
				b.WriteString("[" + c.Teks + "]")
			} else {
				b.WriteString(c.Teks)
			}
		}
		fmt.Fprintf(l.keluar, "%s (%s, fase %s) [%s]\n    %s\n", h.Judul, h.Mapel, h.Fase, h.ID, b.String())
	}
	return nil
}

func jalanDaftar(l *lingkungan, args []string) error {
	fs := setBendera("daftar")
	db := benderaDB(fs)
	mapel := fs.String("mapel", "", "saring menurut mata pelajaran")
	fase := fs.String("fase", "", "saring menurut fase A sampai F")
	posisi, err := urai(fs, args)
	if err != nil {
		return err
	}
	if len(posisi) > 0 {
		return salahPakai("argumen berlebih: %s", strings.Join(posisi, " "))
	}
	p, err := bukaPustaka(*db)
	if err != nil {
		return err
	}
	defer func() { _ = p.Tutup() }()
	ms, err := p.Daftar(l.ctx, *mapel, strings.ToUpper(*fase))
	if err != nil {
		return err
	}
	if len(ms) == 0 {
		fmt.Fprintln(l.keluar, "Belum ada modul. Impor paket dengan: pustaka impor paket.p3t")
		return nil
	}
	tw := tabwriter.NewWriter(l.keluar, 0, 0, 2, ' ', 0)
	for _, m := range ms {
		tanda := ""
		if m.Konflik {
			tanda = "  (konflik versi)"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\tfase %s\t%s%s\n", m.ID, m.Versi, m.Mapel, m.Fase, m.Judul, tanda)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	return nil
}

// ukuranManusia menulis ukuran dengan koma desimal, sesuai kebiasaan Indonesia.
func ukuranManusia(n int64) string {
	satuan := []string{"B", "KB", "MB", "GB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(satuan)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return strings.Replace(strconv.FormatFloat(f, 'f', 1, 64), ".", ",", 1) + " " + satuan[i]
}
