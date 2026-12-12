export type JenisMenu = 'makanan' | 'minuman' | 'campur'

const kataMinuman = new Set([
  'minum', 'minuman', 'kopi', 'teh', 'jus', 'cendol', 'soda', 'latte',
  'cappuccino', 'mocktail', 'smoothie', 'air', 'es', 'gelas', 'botol',
  'dingin', 'boba', 'milkshake',
])

const kataMakanan = new Set([
  'makan', 'makanan', 'nasi', 'ayam', 'daging', 'sapi', 'kambing', 'ikan',
  'udang', 'mie', 'mi', 'bakso', 'sate', 'rendang', 'goreng', 'bakar',
  'sayur', 'gado', 'camil', 'camilan', 'snack', 'dessert', 'pencuci', 'kue',
  'pisang', 'tahu', 'telur', 'pedas', 'gurih', 'kenyang', 'lauk', 'porsi',
  'vegetarian', 'vegan', 'sarapan', 'soto', 'sup', 'rawon', 'lumpia', 'pangsit',
])

const pisahKata = (teks: string) =>
  teks
    .toLowerCase()
    .replace(/-/g, ' ')
    .split(/[^a-z0-9]+/)
    .filter(Boolean)

export const deteksiJenisMenu = (teks: string): JenisMenu => {
  const kata = new Set(pisahKata(teks))
  const lower = teks.toLowerCase()

  let makanan = false
  let minuman = false

  for (const k of kataMinuman) {
    if (kata.has(k)) {
      minuman = true
      break
    }
  }
  for (const k of kataMakanan) {
    if (kata.has(k)) {
      makanan = true
      break
    }
  }

  if (/makan (malam|siang|pagi)/.test(lower)) makanan = true
  if (/makanan dan minuman|makan minum/.test(lower)) return 'campur'

  if (makanan && minuman) return 'campur'
  if (minuman) return 'minuman'
  if (makanan) return 'makanan'
  return 'campur'
}

const menuMinuman = (kategori?: string) => (kategori || '').toLowerCase().includes('minum')

export const saringRekomendasi = <T extends { kategori?: string }>(items: T[], teks: string): T[] => {
  const jenis = deteksiJenisMenu(teks)
  if (jenis === 'campur' || items.length === 0) return items

  return items.filter((item) => {
    const isMinuman = menuMinuman(item.kategori)
    return jenis === 'minuman' ? isMinuman : !isMinuman
  })
}
