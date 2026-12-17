// Perintah pustaka menjalankan server modul belajar luring untuk sekolah
// di daerah 3T dan menyinkronkan modul lewat flashdisk atau LAN.
package main

import (
	"os"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/cli"
)

func main() {
	os.Exit(cli.Jalankan(os.Args[1:], os.Stdout, os.Stderr))
}
