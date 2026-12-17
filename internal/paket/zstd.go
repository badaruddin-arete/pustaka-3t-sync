package paket

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"

	"github.com/klauspost/compress/zstd"
)

var (
	enkoderSekali sync.Once
	enkoder       *zstd.Encoder
)

// Kompres membungkus data menjadi satu frame zstd dengan checksum. Keluaran
// deterministik untuk masukan yang sama.
func Kompres(data []byte) []byte {
	enkoderSekali.Do(func() {
		var err error
		enkoder, err = zstd.NewWriter(nil,
			zstd.WithEncoderLevel(zstd.SpeedDefault),
			zstd.WithEncoderConcurrency(1),
			zstd.WithEncoderCRC(true),
		)
		if err != nil {
			// Opsi di atas tetap; galat hanya mungkin bila pustaka berubah.
			panic(err)
		}
	})
	return enkoder.EncodeAll(data, make([]byte, 0, len(data)/2+64))
}

// Dekompresor membuka frame zstd dengan batas ukuran hasil, untuk mencegah
// bom dekompresi.
type Dekompresor struct {
	dec   *zstd.Decoder
	batas int64
}

// BuatDekompresor membuat dekompresor dengan batas ukuran hasil per objek.
func BuatDekompresor(batas int64) *Dekompresor {
	if batas <= 0 {
		batas = BatasObjekBawaan
	}
	jendela := uint64(batas)
	if jendela < zstd.MinWindowSize {
		jendela = zstd.MinWindowSize
	}
	if jendela > zstd.MaxWindowSize {
		jendela = zstd.MaxWindowSize
	}
	dec, err := zstd.NewReader(nil,
		zstd.WithDecoderConcurrency(1),
		zstd.WithDecoderMaxMemory(uint64(batas)),
		zstd.WithDecoderMaxWindow(jendela),
		zstd.WithDecodeAllCapLimit(true),
	)
	if err != nil {
		panic(err)
	}
	return &Dekompresor{dec: dec, batas: batas}
}

// Buka mendekompresi frame, lalu memastikan ukuran dan SHA-256 hasil sesuai.
func (d *Dekompresor) Buka(frame []byte, ukuranAsli int64, sha string) ([]byte, error) {
	if ukuranAsli < 0 || ukuranAsli > d.batas {
		return nil, fmt.Errorf("%w: objek %s berukuran %d bita, batas %d", ErrMelebihiBatas, sha, ukuranAsli, d.batas)
	}
	data, err := d.dec.DecodeAll(frame, make([]byte, 0, ukuranAsli))
	if err != nil {
		return nil, fmt.Errorf("%w: objek %s: %w", ErrPaketRusak, sha, err)
	}
	if int64(len(data)) != ukuranAsli {
		return nil, fmt.Errorf("%w: ukuran objek %s", ErrPaketRusak, sha)
	}
	if HashData(data) != sha {
		return nil, fmt.Errorf("%w: SHA-256 objek %s", ErrPaketRusak, sha)
	}
	return data, nil
}

// Tutup melepas sumber daya dekompresor.
func (d *Dekompresor) Tutup() { d.dec.Close() }

// HashData mengembalikan SHA-256 heksadesimal dari data.
func HashData(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}
