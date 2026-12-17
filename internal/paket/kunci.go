package paket

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Awalan berkas kunci teks agar kunci privat dan publik tidak tertukar.
const (
	awalanPrivat = "p3t-kunci-privat-ed25519:"
	awalanPublik = "p3t-kunci-publik-ed25519:"
)

// ErrKunciTidakSah menandai isi berkas kunci yang tidak dapat diurai.
var ErrKunciTidakSah = errors.New("berkas kunci tidak sah")

// KunciBaru membangkitkan pasangan kunci Ed25519 penerbit dari sumber acak r
// (crypto/rand bila nil).
func KunciBaru(r io.Reader) (ed25519.PublicKey, ed25519.PrivateKey, error) {
	if r == nil {
		r = rand.Reader
	}
	return ed25519.GenerateKey(r)
}

// TeksPrivat mengodekan kunci privat sebagai satu baris teks.
func TeksPrivat(k ed25519.PrivateKey) string {
	return awalanPrivat + hex.EncodeToString(k.Seed()) + "\n"
}

// TeksPublik mengodekan kunci publik sebagai satu baris teks.
func TeksPublik(k ed25519.PublicKey) string {
	return awalanPublik + hex.EncodeToString(k) + "\n"
}

// UraiPrivat membaca kunci privat dari teks berkas kunci.
func UraiPrivat(b []byte) (ed25519.PrivateKey, error) {
	seed, err := uraiHex(b, awalanPrivat, ed25519.SeedSize)
	if err != nil {
		return nil, err
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// UraiPublik membaca kunci publik dari teks berkas kunci.
func UraiPublik(b []byte) (ed25519.PublicKey, error) {
	k, err := uraiHex(b, awalanPublik, ed25519.PublicKeySize)
	if err != nil {
		return nil, err
	}
	return ed25519.PublicKey(k), nil
}

func uraiHex(b []byte, awalan string, panjang int) ([]byte, error) {
	s := strings.TrimSpace(string(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))))
	isi, ada := strings.CutPrefix(s, awalan)
	if !ada {
		return nil, fmt.Errorf("%w: awalan %q tidak ditemukan", ErrKunciTidakSah, strings.TrimSuffix(awalan, ":"))
	}
	k, err := hex.DecodeString(isi)
	if err != nil || len(k) != panjang {
		return nil, fmt.Errorf("%w: panjang atau digit heksadesimal", ErrKunciTidakSah)
	}
	return k, nil
}

// SidikJari mengembalikan 16 digit pertama SHA-256 kunci publik, dikelompokkan
// per empat digit, untuk dicocokkan secara lisan antara penerbit dan sekolah.
func SidikJari(k ed25519.PublicKey) string {
	s := sha256.Sum256(k)
	h := hex.EncodeToString(s[:8])
	return h[0:4] + "-" + h[4:8] + "-" + h[8:12] + "-" + h[12:16]
}
