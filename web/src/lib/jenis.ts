/** Bentuk data API, sama dengan JSON dari server Go. */

export interface InfoModul {
  id: string;
  hash: string;
  versi: string;
  judul: string;
  mapel: string;
  fase: string;
  ringkasan: string;
  utama: string;
  diterbitkan: string;
  jumlah_berkas: number;
  ukuran: number;
  konflik: boolean;
}

export interface Berkas {
  jalur: string;
  sha256: string;
  ukuran: number;
  mime: string;
}

export interface DetailModul {
  info: InfoModul;
  berkas: Berkas[];
}

export interface Potongan {
  teks: string;
  sorot?: boolean;
}

export interface HasilCari extends InfoModul {
  cuplikan: Potongan[];
  skor: number;
}

export interface Peristiwa {
  waktu: string;
  jenis: string;
  keterangan: string;
  baru: number;
  diperbarui: number;
  konflik: number;
}

export interface Status {
  modul: number;
  varian: number;
  objek: number;
  ukuran_asli: number;
  ukuran_zstd: number;
  konflik: string[];
  mapel: string[];
  fase: string[];
  riwayat: Peristiwa[];
}

export interface ResponStatus {
  sekolah: string;
  versi: string;
  status: Status;
}

/** Isi data demo untuk GitHub Pages. */
export interface DataDemo {
  status: ResponStatus;
  modul: { detail: DetailModul; teks: string }[];
}
