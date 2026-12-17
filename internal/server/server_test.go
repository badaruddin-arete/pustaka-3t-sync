package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/paket"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/pustaka"
)

func folderModul() fstest.MapFS {
	return fstest.MapFS{
		"ipa-siklus-air/modul.json":      {Data: []byte(`{"id":"ipa-siklus-air","versi":"1.0.0","judul":"Siklus Air","mapel":"IPA","fase":"C","ringkasan":"Penguapan dan hujan."}`)},
		"ipa-siklus-air/index.html":      {Data: []byte(`<h1>Siklus Air</h1><p>Air menguap lalu turun sebagai hujan.</p><script>fetch("/api/status")</script>`)},
		"ipa-siklus-air/gambar/awan.svg": {Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)},
	}
}

func uiUji() fstest.MapFS {
	return fstest.MapFS{
		"index.html":         {Data: []byte("<!doctype html><title>Beranda</title>")},
		"baca/index.html":    {Data: []byte("<!doctype html><title>Baca</title>")},
		"404.html":           {Data: []byte("<!doctype html><title>Halaman tidak ada</title>")},
		"aset/pilih.js":      {Data: []byte("export {}")},
		"aset/gaya-1.css":    {Data: []byte("body{}")},
		"favicon.svg":        {Data: []byte("<svg/>")},
		"sinkron/index.html": {Data: []byte("<!doctype html><title>Sinkron</title>")},
	}
}

type lingkungan struct {
	p   *pustaka.Pustaka
	srv *httptest.Server
	log *bytes.Buffer
}

func siapkan(t *testing.T, isi bool, opsi Opsi) lingkungan {
	t.Helper()
	p, err := pustaka.Buka(filepath.Join(t.TempDir(), "pusat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Tutup() })
	if isi {
		sf, err := paket.PindaiFolder(folderModul(), "2026-12-16T00:00:00Z")
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if _, err := paket.Tulis(&buf, paket.Isi{Jenis: inti.JenisPenuh, Modul: sf.Modul, Objek: sf.Objek()}, sf.Penyedia(), nil, 0); err != nil {
			t.Fatal(err)
		}
		pk, err := paket.Buka(bytes.NewReader(buf.Bytes()), int64(buf.Len()), paket.Opsi{})
		if err != nil {
			t.Fatal(err)
		}
		defer pk.Tutup()
		if _, err := p.Impor(context.Background(), pk); err != nil {
			t.Fatal(err)
		}
	}
	log := &bytes.Buffer{}
	if opsi.Log == nil {
		opsi.Log = slog.New(slog.NewTextHandler(log, nil))
	}
	srv := httptest.NewServer(Baru(p, opsi))
	t.Cleanup(srv.Close)
	return lingkungan{p: p, srv: srv, log: log}
}

func (l lingkungan) minta(t *testing.T, metode, jalur string, badan io.Reader) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(metode, l.srv.URL+jalur, badan)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := l.srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, b
}

func TestAPIBaca(t *testing.T) {
	l := siapkan(t, true, Opsi{Sekolah: "SD Negeri 1", Versi: "1.0.0", UI: uiUji()})

	resp, b := l.minta(t, "GET", "/api/status", nil)
	var st struct {
		Sekolah string         `json:"sekolah"`
		Versi   string         `json:"versi"`
		Status  pustaka.Status `json:"status"`
	}
	if err := json.Unmarshal(b, &st); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d %s", resp.StatusCode, b)
	}
	if st.Sekolah != "SD Negeri 1" || st.Status.Modul != 1 || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("isi status: %+v", st)
	}

	_, b = l.minta(t, "GET", "/api/modul?mapel=IPA", nil)
	var daftar []pustaka.InfoModul
	if err := json.Unmarshal(b, &daftar); err != nil || len(daftar) != 1 {
		t.Fatalf("daftar: %s", b)
	}
	hash := daftar[0].Hash

	resp, b = l.minta(t, "GET", "/api/modul/ipa-siklus-air", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(b), `"jalur":"gambar/awan.svg"`) {
		t.Fatalf("ambil: %d %s", resp.StatusCode, b)
	}
	for jalur, kode := range map[string]int{"/api/modul/Tidak_Sah": 400, "/api/modul/tidak-ada": 404} {
		if resp, _ := l.minta(t, "GET", jalur, nil); resp.StatusCode != kode {
			t.Fatalf("%s: %d", jalur, resp.StatusCode)
		}
	}

	_, b = l.minta(t, "GET", "/api/cari?q=hujan&batas=3", nil)
	if !strings.Contains(string(b), `"sorot":true`) {
		t.Fatalf("cari: %s", b)
	}
	_, b = l.minta(t, "GET", "/api/cari?q=%22)))%20OR", nil)
	if strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("kueri jahat harus kosong tanpa galat: %s", b)
	}

	resp, b = l.minta(t, "GET", "/baca/"+hash+"/index.html", nil)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/html; charset=utf-8" || !bytes.Contains(b, []byte("menguap")) {
		t.Fatalf("baca: %d %s", resp.StatusCode, b)
	}
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.HasPrefix(csp, "sandbox allow-scripts") {
		t.Fatalf("modul harus di kotak pasir: %q", csp)
	}
	if resp.Header.Get("X-Frame-Options") != "" || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("tajuk baca: %v", resp.Header)
	}
	resp, b = l.minta(t, "HEAD", "/baca/"+hash+"/gambar/awan.svg", nil)
	if resp.StatusCode != http.StatusOK || len(b) != 0 || resp.Header.Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("HEAD baca: %d %q %v", resp.StatusCode, b, resp.Header)
	}
	for _, jalur := range []string{"/baca/" + hash + "/tidak-ada.html", "/baca/bukan-hash/index.html", "/baca/" + hash + "/..%2Fmodul.json"} {
		if resp, _ := l.minta(t, "GET", jalur, nil); resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: %d", jalur, resp.StatusCode)
		}
	}
}

func TestTajukKeamananUI(t *testing.T) {
	l := siapkan(t, false, Opsi{UI: uiUji()})
	for _, jalur := range []string{"/", "/baca/", "/sinkron/", "/aset/pilih.js"} {
		resp, _ := l.minta(t, "GET", jalur, nil)
		h := resp.Header
		if resp.StatusCode != http.StatusOK || h.Get("Content-Security-Policy") != cspUI || h.Get("X-Frame-Options") != "DENY" ||
			h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Referrer-Policy") != "no-referrer" {
			t.Fatalf("%s: %d %v", jalur, resp.StatusCode, h)
		}
	}
	resp, b := l.minta(t, "GET", "/tidak/ada", nil)
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(string(b), "Halaman tidak ada") {
		t.Fatalf("404 harus memakai halaman rapi: %d %s", resp.StatusCode, b)
	}
	if resp, b := l.minta(t, "HEAD", "/tidak-ada", nil); resp.StatusCode != http.StatusNotFound || len(b) != 0 {
		t.Fatalf("HEAD 404: %d", resp.StatusCode)
	}
	if resp, _ := l.minta(t, "POST", "/api/status", nil); resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("metode salah: %d", resp.StatusCode)
	}

	tanpa404 := siapkan(t, false, Opsi{UI: fstest.MapFS{"index.html": {Data: []byte("x")}}})
	if resp, _ := tanpa404.minta(t, "GET", "/x", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("tanpa 404.html: %d", resp.StatusCode)
	}
}

func TestUITertanam(t *testing.T) {
	l := siapkan(t, false, Opsi{})
	resp, b := l.minta(t, "GET", "/", nil)
	if resp.StatusCode != http.StatusOK || !bytes.Contains(b, []byte("<html")) {
		t.Fatalf("antarmuka tertanam: %d", resp.StatusCode)
	}
	if bytes.Contains(b, []byte("<script>")) || bytes.Contains(b, []byte("<style")) {
		t.Fatal("antarmuka tertanam tidak boleh memuat skrip atau gaya sebaris (CSP)")
	}
}

func TestPaketDelta(t *testing.T) {
	_, priv, err := paket.KunciBaru(bytes.NewReader(bytes.Repeat([]byte{5}, 64)))
	if err != nil {
		t.Fatal(err)
	}
	l := siapkan(t, true, Opsi{Sekolah: "Pusat Gugus", Penerbit: "Pusat Gugus", Kunci: priv, UI: uiUji()})

	_, b := l.minta(t, "GET", "/api/ringkasan", nil)
	var rPusat inti.Ringkasan
	if err := json.Unmarshal(b, &rPusat); err != nil || rPusat.Sekolah != "Pusat Gugus" || len(rPusat.Katalog) != 1 {
		t.Fatalf("ringkasan: %s", b)
	}

	kosong, _ := json.Marshal(inti.Ringkasan{Format: inti.FormatRingkasan, Katalog: inti.Katalog{}, Objek: []string{}})
	resp, b := l.minta(t, "POST", "/api/paket-delta", bytes.NewReader(kosong))
	if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Pustaka-Modul") != "1" || resp.Header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("paket delta: %d %v", resp.StatusCode, resp.Header)
	}
	pk, err := paket.Buka(bytes.NewReader(b), int64(len(b)), paket.Opsi{WajibTandaTangan: true})
	if err != nil {
		t.Fatal(err)
	}
	pk.Tutup()
	if pk.Manifest.Jenis != inti.JenisDelta || len(pk.Manifest.Modul) != 1 {
		t.Fatalf("manifest: %+v", pk.Manifest)
	}
	st, err := l.p.AmbilStatus(context.Background())
	if err != nil || st.Riwayat[0].Jenis != "kirim" || !strings.Contains(st.Riwayat[0].Keterangan, "sekolah tanpa nama") {
		t.Fatalf("riwayat kirim: %+v %v", st.Riwayat, err)
	}

	// Sekolah yang sudah sama menerima paket kosong tanpa baris riwayat baru.
	sama, _ := json.Marshal(rPusat)
	resp, _ = l.minta(t, "POST", "/api/paket-delta", bytes.NewReader(sama))
	if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Pustaka-Modul") != "0" {
		t.Fatalf("delta kosong: %d", resp.StatusCode)
	}
	if st2, _ := l.p.AmbilStatus(context.Background()); len(st2.Riwayat) != len(st.Riwayat) {
		t.Fatal("delta kosong tidak dicatat")
	}

	for nama, badan := range map[string]string{
		"bukan JSON":    "{",
		"medan asing":   `{"format":1,"katalog":{},"objek":[],"lain":1}`,
		"data tambahan": string(kosong) + "{}",
		"format salah":  `{"format":9,"katalog":{},"objek":[]}`,
	} {
		if resp, b := l.minta(t, "POST", "/api/paket-delta", strings.NewReader(badan)); resp.StatusCode != http.StatusBadRequest ||
			!strings.Contains(string(b), `"galat"`) {
			t.Fatalf("%s: %d %s", nama, resp.StatusCode, b)
		}
	}
	besar := strings.NewReader(`{"sekolah":"` + strings.Repeat("a", BatasRingkasan) + `"}`)
	if resp, _ := l.minta(t, "POST", "/api/paket-delta", besar); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ringkasan terlalu besar: %d", resp.StatusCode)
	}
}

func TestPaketDeltaMelebihiBatas(t *testing.T) {
	l := siapkan(t, true, Opsi{BatasPaket: 64, UI: uiUji()})
	kosong, _ := json.Marshal(inti.Ringkasan{Format: inti.FormatRingkasan, Katalog: inti.Katalog{}, Objek: []string{}})
	if resp, _ := l.minta(t, "POST", "/api/paket-delta", bytes.NewReader(kosong)); resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("paket terlalu besar harus 413: %d", resp.StatusCode)
	}
}

func TestGalatBasisDataDicatat(t *testing.T) {
	l := siapkan(t, true, Opsi{UI: uiUji()})
	_, b := l.minta(t, "GET", "/api/modul", nil)
	var daftar []pustaka.InfoModul
	_ = json.Unmarshal(b, &daftar)
	if err := l.p.Tutup(); err != nil {
		t.Fatal(err)
	}
	kosong, _ := json.Marshal(inti.Ringkasan{Format: inti.FormatRingkasan, Katalog: inti.Katalog{}, Objek: []string{}})
	for _, c := range []struct {
		metode, jalur string
		badan         []byte
	}{
		{"GET", "/api/status", nil},
		{"GET", "/api/modul", nil},
		{"GET", "/api/modul/ipa-siklus-air", nil},
		{"GET", "/api/cari?q=air", nil},
		{"GET", "/api/ringkasan", nil},
		{"POST", "/api/paket-delta", kosong},
		{"GET", "/baca/" + daftar[0].Hash + "/index.html", nil},
	} {
		resp, b := l.minta(t, c.metode, c.jalur, bytes.NewReader(c.badan))
		if resp.StatusCode != http.StatusInternalServerError || !strings.Contains(string(b), `"galat"`) {
			t.Fatalf("%s: %d %s", c.jalur, resp.StatusCode, b)
		}
	}
	if !strings.Contains(l.log.String(), "level=ERROR") {
		t.Fatalf("galat 500 harus dicatat: %s", l.log.String())
	}
}

func TestNamaAtauTanpa(t *testing.T) {
	if namaAtauTanpa("") != "sekolah tanpa nama" || namaAtauTanpa("SD 2") != "SD 2" {
		t.Fatal("namaAtauTanpa")
	}
}
