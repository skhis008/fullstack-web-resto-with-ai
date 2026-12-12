export interface Menu {
  id: number
  nama: string
  kategori: string
  harga: number
  deskripsi?: string
  tersedia: boolean
}

export interface Meja {
  id: number
  nomor_meja: string
  status: 'kosong' | 'terisi' | string
}

export interface DetailPesanan {
  id: number
  pesanan_id?: number
  menu_id: number
  menu?: Menu
  jumlah: number
  harga_satuan: number
  subtotal: number
}

export interface Pesanan {
  id: number
  kode_pesanan: string
  meja_id: number
  meja?: Meja
  tipe_pesanan?: 'dine_in' | 'takeaway' | string
  nama_pelanggan: string
  total_harga: number
  status_pesanan: 'pending' | 'dimasak' | 'selesai' | string
  status_bayar: 'belum_bayar' | 'lunas' | string
  items: DetailPesanan[]
  created_at: string
  updated_at?: string
}

export interface RekomendasiMenu {
  menu_id: number
  nama_menu: string
  kategori?: string
  harga: number
  alasan_rekomendasi: string
}

export interface ResponAi {
  sapaan_ai: string
  rekomendasi: RekomendasiMenu[]
  total_estimasi: number
}

export interface UpsellResponse {
  pesan_penawaran: string
  menu_tambahan: {
    menu_id: number
    nama_menu: string
    harga: number
    alasan_rekomendasi: string
  } | null
}

export interface User {
  id: number
  nama: string
  username: string
  role: string
}
