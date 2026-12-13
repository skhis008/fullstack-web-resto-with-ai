<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'
import { menuUnggulan } from '~/data/menu'
import type { Menu, RekomendasiMenu } from '~/types/resto'
import { deteksiJenisMenu, saringRekomendasi } from '~/utils/intent'

const restoService = useRestoService()
const { tambahItem } = useCart()
const menuLokal = ref<Menu[]>([])

onMounted(async () => {
  try {
    const res = await restoService.getMenu({ limit: 100 })
    menuLokal.value = (res.data || []).filter((menu) => menu.tersedia)
  } catch {
    menuLokal.value = []
  }
})

interface ChatMessage {
  id: number
  role: 'user' | 'ai'
  text: string
  rekomendasi?: RekomendasiMenu[]
  total?: number
}

const terbuka = useState<boolean>('ai_chat_open', () => false)
const pesan = ref<ChatMessage[]>([
  {
    id: 1,
    role: 'ai',
    text: 'Selamat datang di SmartResto. Ceritakan selera, suasana, budget Anda, atau tanyakan seputar aplikasi ini.',
  },
])
const input = ref('')
const loading = ref(false)
const bodyRef = ref<HTMLElement | null>(null)
const ditambahkan = ref<Record<number, boolean>>({})
let urut = 2

const saran = ['Makanan pedas', 'Menu vegetarian', 'Minuman segar', 'Siapa pembuat web ini?']

const formatRp = (n: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n)

const keBawah = async () => {
  await nextTick()
  if (bodyRef.value) bodyRef.value.scrollTop = bodyRef.value.scrollHeight
}

const adalahTanyaInfoWeb = (q: string): boolean => {
  const lower = q.toLowerCase()
  const kataKunci = [
    'siapa', 'pembuat', 'buat', 'bikin', 'developer', 'author', 'profil',
    'tech stack', 'teknologi', 'stack', 'framework', 'bahasa pemrograman',
    'backend', 'frontend', 'database', 'arsitektur', 'fitur', 'tentang web',
    'tentang aplikasi', 'smartresto', 'cara pesan', 'cara order', 'scan qr', 'tracking',
  ]
  return kataKunci.some((k) => lower.includes(k))
}

const rekomendasiLokal = (q: string): RekomendasiMenu[] => {
  const kata = q.toLowerCase()
  const sumber = menuLokal.value.length ? menuLokal.value : menuUnggulan
  const skor = sumber.map((m) => {
    const teks = `${m.nama} ${m.kategori} ${m.deskripsi}`.toLowerCase()
    let nilai = 0
    if (/pedas|sambal|lada|rica/.test(kata) && /pedas|sambal|lada|rica/.test(teks)) nilai += 2
    if (/manis|dessert/.test(kata) && /manis|madu|gula|pisang/.test(teks)) nilai += 2
    if (/segar|ringan|sayur|veget/.test(kata) && /segar|sayur|gado|tahu/.test(teks)) nilai += 2
    if (/minum|kopi|teh/.test(kata) && /minuman|kopi|cendol/.test(teks)) nilai += 2
    const budget = kata.match(/(\d{2,3})\s*(ribu|k)/)
    if (budget && m.harga <= Number(budget[1]) * 1000) nilai += 2
    return { m, nilai }
  })
  const urutSkor = skor.sort((a, b) => b.nilai - a.nilai)
  const cocok = urutSkor.filter((x) => x.nilai > 0)
  const pilihan = (cocok.length ? cocok : urutSkor).slice(0, 2)
  const hasilLokal = pilihan.map(({ m }) => ({
    menu_id: m.id,
    nama_menu: m.nama,
    kategori: m.kategori,
    harga: m.harga,
    alasan_rekomendasi: m.deskripsi || 'Pilihan favorit dari dapur kami.',
  }))
  return saringRekomendasi(hasilLokal, q)
}

const kirim = async (teks?: string) => {
  const q = (teks ?? input.value).trim()
  if (q.length < 3 || loading.value) return
  input.value = ''
  pesan.value.push({ id: urut++, role: 'user', text: q })
  loading.value = true
  await keBawah()

  try {
    const res = await restoService.rekomendasiAI(q)
    const rekomendasi = saringRekomendasi(res.data.rekomendasi ?? [], q)
    const sapaan = res.data.sapaan_ai?.trim() ?? ''

    pesan.value.push({
      id: urut++,
      role: 'ai',
      text:
        sapaan ||
        (rekomendasi.length
          ? 'Ini rekomendasi yang paling sesuai untuk Anda.'
          : `Belum ada ${deteksiJenisMenu(q) === 'minuman' ? 'minuman' : 'makanan'} yang cocok dengan permintaan itu. Coba kata kunci lain.`),
      rekomendasi,
      total: rekomendasi.reduce((total, item) => total + item.harga, 0),
    })
  } catch {
    if (adalahTanyaInfoWeb(q)) {
      pesan.value.push({
        id: urut++,
        role: 'ai',
        text: 'Website SmartResto AI dibuat oleh Alif Fahri Octavianto (@skhis008) menggunakan Go (Gin), Nuxt 4 (Vue 3 & Tailwind CSS v4), PostgreSQL, dan Google Gemini AI.',
        rekomendasi: [],
        total: 0,
      })
    } else {
      const lokal = rekomendasiLokal(q)
      pesan.value.push({
        id: urut++,
        role: 'ai',
        text: lokal.length
          ? 'Asisten sedang sibuk, jadi ini pilihan favorit kami yang mungkin cocok untuk Anda.'
          : `Belum ada ${deteksiJenisMenu(q) === 'minuman' ? 'minuman' : 'makanan'} yang cocok dengan permintaan itu.`,
        rekomendasi: lokal,
        total: lokal.reduce((t, r) => t + r.harga, 0),
      })
    }
  } finally {
    loading.value = false
    await keBawah()
  }
}

const tambahKePesanan = async (rec: RekomendasiMenu) => {
  await tambahItem({
    id: rec.menu_id,
    nama: rec.nama_menu,
    harga: rec.harga,
    kategori: rec.kategori || 'Rekomendasi',
    deskripsi: rec.alasan_rekomendasi,
    tersedia: true,
  })
  ditambahkan.value[rec.menu_id] = true
}

const buka = () => {
  terbuka.value = true
  keBawah()
}

watch(terbuka, (v) => {
  if (v) keBawah()
})
</script>

<template>
  <div>
    <button
      v-if="!terbuka"
      @click="buka"
      class="fixed bottom-5 right-5 sm:bottom-7 sm:right-7 z-50 inline-flex items-center gap-3 pl-3 pr-5 py-3 rounded-full bg-ink text-white shadow-[0_18px_40px_-18px_rgba(33,28,23,0.65)] hover:bg-primary transition-colors"
      aria-label="Buka asisten AI"
    >
      <span class="relative flex h-9 w-9 items-center justify-center rounded-full bg-white/10">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 3c-3.9 0-7 2.8-7 6.3 0 3.4 3.1 6.2 7 6.2.8 0 1.6-.1 2.3-.3L19 17l-.8-3.3c.5-.9.8-1.9.8-2.9C19 5.8 15.9 3 12 3Z"/>
          <path d="M9 10h.01M12 10h.01M15 10h.01"/>
        </svg>
        <span class="absolute -right-0.5 -top-0.5 h-2.5 w-2.5 rounded-full bg-gold ring-2 ring-ink"></span>
      </span>
      <span class="text-[13px] font-semibold tracking-tight">Tanya Asisten AI</span>
    </button>

    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0 translate-y-3"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100 translate-y-0"
      leave-to-class="opacity-0 translate-y-3"
    >
      <section
        v-if="terbuka"
        class="fixed inset-x-3 bottom-3 sm:inset-auto sm:right-7 sm:bottom-7 z-50 flex h-[min(600px,calc(100vh-2rem))] w-auto sm:w-[398px] flex-col overflow-hidden rounded-md border border-line bg-surface shadow-[0_30px_70px_-30px_rgba(33,28,23,0.45)]"
        aria-label="Asisten AI SmartResto"
      >
        <header class="flex items-center justify-between gap-3 bg-ink px-5 py-4 text-white">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-full bg-white/10">
              <svg width="19" height="19" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
                <path d="M12 3l1.9 4.8 4.8 1.9-4.8 1.9L12 16.4l-1.9-4.8-4.8-1.9 4.8-1.9L12 3Z"/>
                <path d="M18.2 14.2l.9 2.2 2.2.9-2.2.9-.9 2.2-.9-2.2-2.2-.9 2.2-.9.9-2.2Z"/>
              </svg>
            </div>
            <div>
              <p class="text-[14px] font-semibold leading-tight">Asisten SmartResto</p>
              <p class="mt-0.5 flex items-center gap-1.5 text-[11px] text-white/60">
                <span class="h-1.5 w-1.5 rounded-full bg-gold"></span>
                Siap membantu pilih menu & info web
              </p>
            </div>
          </div>
          <button
            @click="terbuka = false"
            class="flex h-8 w-8 items-center justify-center rounded-lg text-white/70 hover:bg-white/10 hover:text-white transition-colors"
            aria-label="Tutup asisten"
          >
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18"/></svg>
          </button>
        </header>

        <div ref="bodyRef" class="flex-1 space-y-4 overflow-y-auto bg-bg px-4 py-5">
          <div
            v-for="m in pesan"
            :key="m.id"
            :class="['flex gap-2.5', m.role === 'user' ? 'justify-end' : 'justify-start']"
          >
            <div v-if="m.role === 'ai'" class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-primary text-white">
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="m12 3 2.5 5 5.5.8-4 3.9.9 5.6-4.9-2.6L7.1 18.3 8 12.7 4 8.8 9.5 8 12 3Z"/></svg>
            </div>
            <div :class="['max-w-[85%]', m.role === 'user' ? 'items-end' : 'items-start']">
              <div
                :class="[
                  'rounded-2xl px-3.5 py-2.5 text-[13px] leading-relaxed',
                  m.role === 'user'
                    ? 'rounded-br-md bg-primary text-white'
                    : 'rounded-bl-md border border-line bg-surface text-ink-soft',
                ]"
              >
                {{ m.text }}
              </div>

              <div v-if="m.rekomendasi?.length" class="mt-2 space-y-2">
                <div
                  v-for="rec in m.rekomendasi"
                  :key="rec.menu_id"
                  class="rounded-xl border border-line bg-surface p-3"
                >
                  <div class="flex items-start justify-between gap-2">
                    <div>
                      <p v-if="rec.kategori" class="text-[10px] font-semibold uppercase tracking-[0.12em] text-warm">{{ rec.kategori }}</p>
                      <p class="text-[13px] font-semibold leading-snug text-ink">{{ rec.nama_menu }}</p>
                    </div>
                    <p class="whitespace-nowrap text-[12px] font-semibold text-warm">{{ formatRp(rec.harga) }}</p>
                  </div>
                  <p class="mt-1 text-[11px] leading-relaxed text-muted">{{ rec.alasan_rekomendasi }}</p>
                  <button
                    @click="tambahKePesanan(rec)"
                    class="mt-2.5 inline-flex items-center gap-1.5 text-[11px] font-semibold text-primary hover:text-primary-hover"
                  >
                    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round"><path :d="ditambahkan[rec.menu_id] ? 'M20 6 9 17l-5-5' : 'M12 5v14M5 12h14'"/></svg>
                    {{ ditambahkan[rec.menu_id] ? 'Ditambahkan' : 'Tambah ke pesanan' }}
                  </button>
                </div>
                <p v-if="m.total" class="text-right text-[11px] text-muted">
                  Estimasi total <span class="font-semibold text-ink">{{ formatRp(m.total) }}</span>
                </p>
              </div>
            </div>
          </div>

          <div v-if="loading" class="flex gap-2.5">
            <div class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-primary text-white">
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="m12 3 2.5 5 5.5.8-4 3.9.9 5.6-4.9-2.6L7.1 18.3 8 12.7 4 8.8 9.5 8 12 3Z"/></svg>
            </div>
            <div class="rounded-2xl rounded-bl-md border border-line bg-surface px-4 py-3">
              <span class="flex gap-1">
                <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-subtle [animation-delay:-0.2s]"></span>
                <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-subtle [animation-delay:-0.1s]"></span>
                <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-subtle"></span>
              </span>
            </div>
          </div>
        </div>

        <div class="border-t border-line bg-surface px-4 py-3">
          <div class="mb-2.5 flex gap-1.5 overflow-x-auto pb-0.5">
            <button
              v-for="s in saran"
              :key="s"
              @click="kirim(s)"
              class="shrink-0 rounded-full border border-line bg-bg px-3 py-1.5 text-[11px] text-muted transition-colors hover:border-line-strong hover:text-ink"
            >
              {{ s }}
            </button>
          </div>
          <form class="flex items-end gap-2" @submit.prevent="kirim()">
            <input
              v-model="input"
              type="text"
              placeholder="Tulis preferensi atau pertanyaan Anda..."
              class="min-w-0 flex-1 rounded-xl border border-line bg-bg px-3.5 py-2.5 text-[13px] text-ink placeholder:text-subtle focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/10 transition"
            />
            <button
              type="submit"
              :disabled="loading || input.trim().length < 3"
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary text-white transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:bg-line-strong"
              aria-label="Kirim pesan"
            >
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12 20 4l-6 16-3-7-7-1Z"/></svg>
            </button>
          </form>
        </div>
      </section>
    </Transition>
  </div>
</template>
