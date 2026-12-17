package paket

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"regexp"
	"testing"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
)

func sha256Sum(b []byte) []byte { s := sha256.Sum256(b); return s[:] }

func jsonMarshal(mf inti.Manifest) ([]byte, error) { return json.Marshal(mf) }

func TestKunciTeksBolakBalik(t *testing.T) {
	pub, priv := kunciUji(t)
	p2, err := UraiPrivat([]byte("\xef\xbb\xbf" + TeksPrivat(priv) + "\r\n"))
	if err != nil || !p2.Equal(priv) {
		t.Fatalf("kunci privat: %v", err)
	}
	u2, err := UraiPublik([]byte(TeksPublik(pub)))
	if err != nil || !u2.Equal(pub) {
		t.Fatalf("kunci publik: %v", err)
	}
	if _, err := UraiPublik([]byte(TeksPrivat(priv))); !errors.Is(err, ErrKunciTidakSah) {
		t.Error("kunci privat tidak boleh dibaca sebagai publik")
	}
	if _, err := UraiPrivat([]byte("p3t-kunci-privat-ed25519:zz")); !errors.Is(err, ErrKunciTidakSah) {
		t.Error("heksadesimal rusak harus ditolak")
	}
	if !regexp.MustCompile(`^[0-9a-f]{4}(-[0-9a-f]{4}){3}$`).MatchString(SidikJari(pub)) {
		t.Errorf("sidik jari %q", SidikJari(pub))
	}
	a, _, err := KunciBaru(nil)
	if err != nil || len(a) != 32 {
		t.Fatal("kunci acak gagal")
	}
}

func TestTebakMIME(t *testing.T) {
	kasus := map[string]string{"a/INDEX.HTML": "text/html; charset=utf-8", "x.svg": "image/svg+xml", "data.bin": "application/octet-stream", "tanpa": "application/octet-stream"}
	for p, ingin := range kasus {
		if TebakMIME(p) != ingin {
			t.Errorf("TebakMIME(%q) = %q", p, TebakMIME(p))
		}
	}
}
