import type { Menu } from '~/types/resto'

export interface MenuTampil extends Menu {
  gambar: string
}

const foto = (id: string, w = 900) =>
  `https://images.unsplash.com/${id}?auto=format&fit=crop&w=${w}&q=80`

export const aset = {
  hero: foto('photo-1517248135467-4c7edcad34c4', 1200),
  dapur: foto('photo-1556910103-1c02745aae4d', 1100),
  galeri: [
    foto('photo-1414235077428-338989a2e8c0', 900),
    foto('photo-1546069901-ba9599a7e63c', 900),
    foto('photo-1551024506-0bccd828d307', 900),
    foto('photo-1552566626-52f8b828add9', 900),
  ],
}

const stokGambar: Record<string, string[]> = {
  utama: [
    foto('photo-1504674900247-0877df9cc836'),
    foto('photo-1555939594-58d7cb561ad1'),
    foto('photo-1476224203421-9ac39bcb3327'),
  ],
  sayur: [
    foto('photo-1540189549336-e6e99c3679fe'),
    foto('photo-1512621776951-a57141f2eefd'),
  ],
  camilan: [
    foto('photo-1504754524776-8f4f37790ca0'),
    foto('photo-1565299624946-b28f40a0ae38'),
  ],
  minuman: [
    foto('photo-1495474472287-4d71bcdd2085'),
    foto('photo-1544145945-f90425340c7e'),
  ],
  dessert: [
    foto('photo-1551024506-0bccd828d307'),
    foto('photo-1565958011703-44f9829ba187'),
  ],
}

const kelompok = (kategori: string) => {
  const k = kategori.toLowerCase()
  if (k.includes('minum') || k.includes('kopi')) return 'minuman'
  if (k.includes('dessert') || k.includes('manis') || k.includes('pencuci')) return 'dessert'
  if (k.includes('sayur') || k.includes('veget') || k.includes('salad')) return 'sayur'
  if (k.includes('camil') || k.includes('snack') || k.includes('tahu')) return 'camilan'
  return 'utama'
}

export const gambarUntuk = (menu: Menu, index = 0) => {
  const daftar = stokGambar[kelompok(menu.kategori)] ?? stokGambar.utama!
  return daftar[index % daftar.length]!
}

export const menuUnggulan: MenuTampil[] = [
  {
    id: 101,
    nama: 'Iga Bakar Kecap',
    kategori: 'Makanan Utama',
    harga: 78000,
    deskripsi: 'Iga sapi empuk dibakar dengan glaze kecap manis, lada hitam, dan sambal kecap segar.',
    tersedia: true,
    gambar: stokGambar.utama![0]!,
  },
  {
    id: 102,
    nama: 'Rendang Daging Sapi',
    kategori: 'Makanan Utama',
    harga: 62000,
    deskripsi: 'Dimasak perlahan selama enam jam dalam rempah rendang Minang hingga kaya rasa.',
    tersedia: true,
    gambar: stokGambar.utama![1]!,
  },
  {
    id: 103,
    nama: 'Nasi Goreng Kampung',
    kategori: 'Makanan Utama',
    harga: 42000,
    deskripsi: 'Nasi goreng dengan telur mata sapi, ayam suwir, teri, dan sambal bawang rumahan.',
    tersedia: true,
    gambar: stokGambar.utama![2]!,
  },
  {
    id: 104,
    nama: 'Gado-Gado Segar',
    kategori: 'Sayuran',
    harga: 36000,
    deskripsi: 'Sayuran musiman rebus dengan bumbu kacang gurih, lontong, dan kerupuk udang.',
    tersedia: true,
    gambar: stokGambar.sayur![0]!,
  },
  {
    id: 105,
    nama: 'Tahu Telur Petis',
    kategori: 'Camilan',
    harga: 32000,
    deskripsi: 'Tahu goreng dan telur dadar disiram saus petis khas Surabaya yang pekat.',
    tersedia: true,
    gambar: stokGambar.camilan![0]!,
  },
  {
    id: 106,
    nama: 'Sate Ayam Madura',
    kategori: 'Makanan Utama',
    harga: 48000,
    deskripsi: 'Sepuluh tusuk sate ayam bakar arang dengan bumbu kacang dan lontong hangat.',
    tersedia: true,
    gambar: stokGambar.utama![1]!,
  },
  {
    id: 107,
    nama: 'Kopi Susu Gula Aren',
    kategori: 'Minuman',
    harga: 28000,
    deskripsi: 'Espresso lokal berpadu susu segar dan manisnya gula aren cair.',
    tersedia: true,
    gambar: stokGambar.minuman![0]!,
  },
  {
    id: 108,
    nama: 'Es Cendol Durian',
    kategori: 'Minuman',
    harga: 34000,
    deskripsi: 'Cendol kenyal, santan lembut, dan durian medan asli disajikan dingin.',
    tersedia: true,
    gambar: stokGambar.minuman![1]!,
  },
  {
    id: 109,
    nama: 'Pisang Goreng Madu',
    kategori: 'Dessert',
    harga: 27000,
    deskripsi: 'Pisang kepok goreng renyah dengan siraman madu hutan dan es krim vanila.',
    tersedia: true,
    gambar: stokGambar.dessert![0]!,
  },
]
