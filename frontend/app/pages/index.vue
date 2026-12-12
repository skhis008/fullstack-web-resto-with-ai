<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'
import type { Menu } from '~/types/resto'
import { aset, gambarUntuk, menuUnggulan } from '~/data/menu'
import type { MenuTampil } from '~/data/menu'

const router = useRouter()
const restoService = useRestoService()
const terbukaChat = useState<boolean>('ai_chat_open', () => false)
const terbukaScan = useState<boolean>('qr_scan_open', () => false)

const menuApi = ref<Menu[]>([])
const loadingMenu = ref(false)
const kategoriAktif = ref('Semua')
const menuSeluler = ref(false)

onMounted(async () => {
  try {
    const res = await restoService.getMenu({ limit: 100 })
    menuApi.value = res.data || []
  } catch {
    menuApi.value = []
  } finally {
    loadingMenu.value = false
  }
})

const menuSumber = computed<MenuTampil[]>(() => {
  if (menuApi.value.length) {
    return menuApi.value.map((m, i) => ({ ...m, gambar: gambarUntuk(m, i) }))
  }
  return menuUnggulan
})

const daftarKategori = computed(() => {
  const set = new Set(menuSumber.value.map((m) => m.kategori).filter(Boolean))
  return ['Semua', ...Array.from(set)]
})

const menuTampil = computed(() => {
  const dasar =
    kategoriAktif.value === 'Semua'
      ? menuSumber.value
      : menuSumber.value.filter((m) => m.kategori === kategoriAktif.value)
  return dasar.slice(0, 9)
})

const formatRp = (n: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n)

const pesanSekarang = () => router.push('/order?meja_id=1&nomor_meja=1')
const bukaChat = () => {
  terbukaChat.value = true
}
const bukaScan = () => {
  terbukaScan.value = true
}

const navLinks = [
  { label: 'Beranda', href: '#beranda' },
  { label: 'Menu', href: '#menu' },
  { label: 'Cerita Kami', href: '#cerita' },
  { label: 'Galeri', href: '#galeri' },
  { label: 'Kontak', href: '#kontak' },
]

const testimoni = [
  {
    kutipan: 'Rendangnya luar biasa. Kami memesan langsung dari meja dan hidangan tiba dalam sepuluh menit.',
    nama: 'Dian Prameswari',
    peran: 'Tamu tetap',
  },
  {
    kutipan: 'Asisten AI-nya benar-benar membantu saat kami bingung memilih. Rekomendasinya pas dengan selera anak-anak.',
    nama: 'Arif Nugroho',
    peran: 'Makan malam keluarga',
  },
  {
    kutipan: 'Suasana hangat, pelayanan ramah, dan kopi gula arennya jadi alasan kami kembali setiap pekan.',
    nama: 'Sinta Maharani',
    peran: 'Pekerja lepas',
  },
]

const jamOperasional = [
  { hari: 'Senin – Jumat', waktu: '10.00 – 22.00' },
  { hari: 'Sabtu – Minggu', waktu: '09.00 – 23.00' },
  { hari: 'Hari libur nasional', waktu: '11.00 – 21.00' },
]
</script>

<template>
  <div class="min-h-screen bg-bg font-sans text-ink">
    <div class="bg-ink text-bg/70">
      <div class="mx-auto flex h-9 max-w-7xl items-center justify-between px-5 text-[11px] tracking-wide sm:px-8">
        <p class="flex items-center gap-2">
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><circle cx="12" cy="12" r="8"/><path d="M12 8v4l3 2"/></svg>
          Buka setiap hari · 10.00 – 22.00
        </p>
        <div class="flex items-center gap-5">
          <a href="tel:+622155501234" class="transition-colors hover:text-white">+62 21 5550 1234</a>
          <span class="hidden h-3 w-px bg-white/15 sm:block"></span>
          <span class="hidden sm:inline">Jl. Cikini Raya No. 24, Jakarta Pusat</span>
        </div>
      </div>
    </div>

    <header class="sticky top-0 z-40 border-b border-line bg-bg/90 backdrop-blur-md">
      <div class="mx-auto flex h-[76px] max-w-7xl items-center justify-between px-5 sm:px-8">
        <NuxtLink to="/" class="flex items-center gap-3">
          <span class="flex h-10 w-10 items-center justify-center rounded-md bg-primary font-display text-[19px] font-semibold text-white">S</span>
          <span class="leading-none">
            <span class="block font-display text-[21px] font-semibold tracking-tight text-ink">SmartResto</span>
            <span class="mt-1 block text-[9px] font-medium uppercase tracking-[0.24em] text-muted">Nusantara Kitchen</span>
          </span>
        </NuxtLink>

        <nav class="hidden items-center gap-8 lg:flex">
          <a
            v-for="l in navLinks"
            :key="l.href"
            :href="l.href"
            class="text-[13px] font-medium text-ink-soft underline-offset-8 transition-colors hover:text-primary hover:underline"
          >
            {{ l.label }}
          </a>
        </nav>

        <div class="flex items-center gap-2.5">
          <a
            href="tel:+622155501234"
            class="hidden items-center gap-2 text-[13px] font-medium text-ink-soft transition-colors hover:text-primary md:flex"
          >
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 16.9v2a2 2 0 0 1-2.2 2 19 19 0 0 1-8.3-3 18.6 18.6 0 0 1-5.7-5.7 19 19 0 0 1-3-8.4A2 2 0 0 1 3.8 2h2a2 2 0 0 1 2 1.7c.1 1 .4 1.9.7 2.8a2 2 0 0 1-.5 2.1L7 9.6a15 15 0 0 0 5.7 5.7l1-1a2 2 0 0 1 2.1-.5c.9.3 1.8.6 2.8.7a2 2 0 0 1 1.7 2Z"/></svg>
            Reservasi
          </a>
          <button
            @click="bukaScan"
            class="hidden items-center gap-2 rounded-md border border-line-strong bg-surface px-4 py-2.5 text-[13px] font-semibold text-ink transition-colors hover:border-primary hover:text-primary sm:inline-flex"
          >
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8V5a1 1 0 0 1 1-1h3M20 8V5a1 1 0 0 0-1-1h-3M4 16v3a1 1 0 0 0 1 1h3M20 16v3a1 1 0 0 1-1 1h-3"/><path d="M7 12h10"/></svg>
            Scan QR
          </button>
          <button
            @click="pesanSekarang"
            class="inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2.5 text-[13px] font-semibold text-white transition-colors hover:bg-primary-hover sm:px-5"
          >
            <span class="hidden sm:inline">Pesan Meja</span>
            <span class="sm:hidden">Pesan</span>
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg>
          </button>
          <button
            @click="menuSeluler = !menuSeluler"
            class="flex h-10 w-10 items-center justify-center rounded-md border border-line text-ink-soft lg:hidden"
            :aria-expanded="menuSeluler"
            aria-label="Buka navigasi"
          >
            <svg v-if="!menuSeluler" width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M4 7h16M4 12h16M4 17h16"/></svg>
            <svg v-else width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18"/></svg>
          </button>
        </div>
      </div>

      <div v-if="menuSeluler" class="border-t border-line bg-bg lg:hidden">
        <nav class="mx-auto flex max-w-7xl flex-col px-5 py-3 sm:px-8">
          <a
            v-for="l in navLinks"
            :key="l.href"
            :href="l.href"
            @click="menuSeluler = false"
            class="border-b border-line/70 py-3 text-[14px] font-medium text-ink-soft last:border-0"
          >
            {{ l.label }}
          </a>
          <button
            @click="bukaScan(); menuSeluler = false"
            class="flex items-center gap-2 py-3 text-left text-[14px] font-medium text-primary"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8V5a1 1 0 0 1 1-1h3M20 8V5a1 1 0 0 0-1-1h-3M4 16v3a1 1 0 0 0 1 1h3M20 16v3a1 1 0 0 1-1 1h-3"/><path d="M7 12h10"/></svg>
            Scan QR meja
          </button>
        </nav>
      </div>
    </header>

    <main>
      <section id="beranda" class="scroll-mt-24 border-b border-line bg-bg">
        <div class="mx-auto grid max-w-7xl items-center gap-12 px-5 py-14 sm:px-8 lg:grid-cols-[1.05fr_0.95fr] lg:py-20">
          <div>
            <p class="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.22em] text-warm">
              <span class="h-px w-6 bg-warm"></span>
              Dapur Nusantara Modern
            </p>
            <h1 class="mt-5 font-display text-[44px] font-semibold leading-[1.02] tracking-[-0.02em] text-ink sm:text-6xl lg:text-[68px]">
              Rasa yang tinggal di ingatan.
            </h1>
            <p class="mt-6 max-w-lg text-[16px] leading-relaxed text-muted">
              Bahan segar dari pasar lokal, resep yang dirawat lintas generasi, dan pelayanan yang membuat Anda ingin kembali. Dipadukan asisten AI yang paham selera Anda.
            </p>

            <div class="mt-8 flex flex-wrap items-center gap-3">
              <a
                href="#menu"
                class="inline-flex items-center gap-2 rounded-md bg-primary px-6 py-3.5 text-[14px] font-semibold text-white transition-colors hover:bg-primary-hover"
              >
                Jelajahi Menu
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg>
              </a>
              <button
                @click="bukaChat"
                class="inline-flex items-center gap-2 rounded-md border border-line-strong bg-surface px-6 py-3.5 text-[14px] font-semibold text-ink transition-colors hover:border-primary hover:text-primary"
              >
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l1.9 4.8 4.8 1.9-4.8 1.9L12 16.4l-1.9-4.8-4.8-1.9 4.8-1.9L12 3Z"/><path d="M18.2 14.2l.9 2.2 2.2.9-2.2.9-.9 2.2-.9-2.2-2.2-.9 2.2-.9.9-2.2Z"/></svg>
                Tanya Asisten AI
              </button>
            </div>

            <button
              @click="bukaScan"
              class="mt-4 inline-flex items-center gap-2 text-[13px] font-medium text-muted transition-colors hover:text-primary"
            >
              <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8V5a1 1 0 0 1 1-1h3M20 8V5a1 1 0 0 0-1-1h-3M4 16v3a1 1 0 0 0 1 1h3M20 16v3a1 1 0 0 1-1 1h-3"/><path d="M7 12h10"/></svg>
              Sudah duduk? Scan QR di meja Anda
            </button>

            <div class="mt-10 flex items-center gap-5">
              <div class="flex -space-x-2">
                <span class="flex h-9 w-9 items-center justify-center rounded-full border-2 border-bg bg-primary text-[11px] font-semibold text-white">DP</span>
                <span class="flex h-9 w-9 items-center justify-center rounded-full border-2 border-bg bg-warm text-[11px] font-semibold text-white">AN</span>
                <span class="flex h-9 w-9 items-center justify-center rounded-full border-2 border-bg bg-gold text-[11px] font-semibold text-white">SM</span>
              </div>
              <div>
                <div class="flex items-center gap-1 text-gold">
                  <span v-for="n in 5" :key="n" class="text-[13px] leading-none">★</span>
                </div>
                <p class="mt-1 text-[12px] text-muted">4,9 dari 1.200+ ulasan tamu</p>
              </div>
              <span class="hidden h-9 w-px bg-line sm:block"></span>
              <p class="hidden text-[12px] leading-snug text-muted sm:block">
                <span class="font-semibold text-ink">12 tahun</span><br />melayani dengan hati
              </p>
            </div>
          </div>

          <div class="relative">
            <div class="overflow-hidden rounded-md border border-line bg-surface">
              <img
                :src="aset.hero"
                alt="Suasana ruang makan SmartResto"
                class="aspect-[5/6] w-full object-cover sm:aspect-[4/5]"
                loading="eager"
              />
              <div class="flex items-end justify-between gap-4 bg-primary px-5 py-4 text-white">
                <div>
                  <p class="text-[10px] font-semibold uppercase tracking-[0.24em] text-white/70">Signature</p>
                  <p class="mt-1.5 font-display text-[24px] font-medium leading-tight">Iga Bakar Kecap</p>
                  <p class="mt-1 text-[12px] text-white/60">Dimasak arang, disajikan hangat.</p>
                </div>
                <div class="hidden shrink-0 border-l border-white/20 pl-4 text-right sm:block">
                  <p class="text-[9px] font-semibold uppercase tracking-[0.18em] text-white/50">Est.</p>
                  <p class="font-display text-[18px] leading-none">2012</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section class="border-b border-line bg-surface">
        <div class="mx-auto grid max-w-7xl divide-y divide-line px-5 sm:grid-cols-3 sm:divide-x sm:divide-y-0 sm:px-8">
          <div class="flex items-start gap-3 py-6 sm:py-7 sm:pr-8">
            <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-primary-soft text-primary">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round"><circle cx="12" cy="12" r="8"/><path d="M12 8v4l3 2"/></svg>
            </span>
            <div>
              <p class="text-[10px] font-semibold uppercase tracking-[0.18em] text-muted">Jam buka</p>
              <p class="mt-1 text-[14px] font-medium text-ink">Setiap hari, 10.00 – 22.00</p>
            </div>
          </div>
          <div class="flex items-start gap-3 py-6 sm:px-8 sm:py-7">
            <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-primary-soft text-primary">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 21s7-5.6 7-11a7 7 0 1 0-14 0c0 5.4 7 11 7 11Z"/><circle cx="12" cy="10" r="2.5"/></svg>
            </span>
            <div>
              <p class="text-[10px] font-semibold uppercase tracking-[0.18em] text-muted">Lokasi</p>
              <p class="mt-1 text-[14px] font-medium text-ink">Jl. Cikini Raya No. 24, Jakarta</p>
            </div>
          </div>
          <div class="flex items-start gap-3 py-6 sm:pl-8 sm:py-7">
            <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-primary-soft text-primary">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M21 16.9v2a2 2 0 0 1-2.2 2 19 19 0 0 1-8.3-3 18.6 18.6 0 0 1-5.7-5.7 19 19 0 0 1-3-8.4A2 2 0 0 1 3.8 2h2a2 2 0 0 1 2 1.7c.1 1 .4 1.9.7 2.8a2 2 0 0 1-.5 2.1L7 9.6a15 15 0 0 0 5.7 5.7l1-1a2 2 0 0 1 2.1-.5c.9.3 1.8.6 2.8.7a2 2 0 0 1 1.7 2Z"/></svg>
            </span>
            <div>
              <p class="text-[10px] font-semibold uppercase tracking-[0.18em] text-muted">Reservasi</p>
              <a href="tel:+622155501234" class="mt-1 block text-[14px] font-medium text-ink hover:text-primary">+62 21 5550 1234</a>
            </div>
          </div>
        </div>
      </section>

      <section id="menu" class="scroll-mt-24 bg-bg py-16 lg:py-24">
        <div class="mx-auto max-w-7xl px-5 sm:px-8">
          <div class="flex flex-col justify-between gap-6 md:flex-row md:items-end">
            <div class="max-w-xl">
              <p class="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.22em] text-warm">
                <span class="h-px w-6 bg-warm"></span>
                Menu Andalan
              </p>
              <h2 class="mt-4 font-display text-[34px] font-semibold leading-tight tracking-[-0.01em] text-ink sm:text-[42px]">
                Hidangan pilihan dari dapur kami
              </h2>
              <p class="mt-3 text-[15px] leading-relaxed text-muted">
                Dimasak saat dipesan, dengan bahan yang kami pilih sendiri setiap pagi.
              </p>
            </div>
            <button
              @click="pesanSekarang"
              class="inline-flex items-center gap-2 self-start text-[13px] font-semibold text-primary transition-colors hover:text-primary-hover md:self-auto"
            >
              Lihat menu lengkap
              <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg>
            </button>
          </div>

          <div class="mt-8 flex flex-wrap items-center gap-x-7 gap-y-2 border-b border-line">
            <button
              v-for="kat in daftarKategori"
              :key="kat"
              @click="kategoriAktif = kat"
              :class="[
                '-mb-px border-b-2 pb-3 text-[12px] font-semibold uppercase tracking-[0.1em] transition-colors',
                kategoriAktif === kat
                  ? 'border-primary text-ink'
                  : 'border-transparent text-muted hover:text-ink',
              ]"
            >
              {{ kat }}
            </button>
          </div>

          <div v-if="loadingMenu" class="mt-10 grid gap-x-6 gap-y-10 sm:grid-cols-2 lg:grid-cols-3">
            <div v-for="n in 6" :key="n" class="animate-pulse">
              <div class="aspect-[4/3] rounded-md bg-bg-alt"></div>
              <div class="mt-4 h-5 w-2/3 rounded-sm bg-bg-alt"></div>
              <div class="mt-2 h-3 w-full rounded-sm bg-bg-alt"></div>
            </div>
          </div>

          <div v-else-if="menuTampil.length === 0" class="mt-10 rounded-md border border-dashed border-line bg-surface py-16 text-center">
            <p class="font-display text-[20px] text-ink">Menu sedang diperbarui</p>
            <p class="mt-1 text-[13px] text-muted">Silakan kembali beberapa saat lagi.</p>
          </div>

          <div v-else class="mt-10 grid gap-x-6 gap-y-10 sm:grid-cols-2 lg:grid-cols-3">
            <article v-for="m in menuTampil" :key="m.id" class="group flex flex-col">
              <div class="relative overflow-hidden rounded-md border border-line bg-bg-alt">
                <img
                  :src="m.gambar"
                  :alt="m.nama"
                  class="aspect-[4/3] w-full object-cover transition-transform duration-500 group-hover:scale-[1.04]"
                  loading="lazy"
                />
                <span v-if="!m.tersedia" class="absolute right-3 top-3 rounded-sm bg-ink/85 px-2 py-1 text-[10px] font-semibold uppercase tracking-[0.12em] text-white">
                  Habis
                </span>
              </div>

              <div class="mt-4 flex items-baseline gap-3">
                <h3 class="truncate font-display text-[19px] font-semibold leading-tight text-ink">{{ m.nama }}</h3>
                <span class="mb-2 h-0 flex-1 border-b border-dotted border-line-strong"></span>
                <span class="whitespace-nowrap text-[13px] font-semibold text-warm">{{ formatRp(m.harga) }}</span>
              </div>
              <p class="mt-2 min-h-[38px] text-[13px] leading-relaxed text-muted line-clamp-2">
                {{ m.deskripsi || 'Disiapkan segar dari dapur kami dengan bahan pilihan.' }}
              </p>

              <div class="mt-3 flex items-center justify-between">
                <span class="text-[10px] font-semibold uppercase tracking-[0.14em] text-subtle">{{ m.kategori || 'Menu' }}</span>
                <button
                  @click="pesanSekarang"
                  :disabled="!m.tersedia"
                  class="inline-flex items-center gap-1.5 text-[12px] font-semibold text-primary transition-colors hover:text-primary-hover disabled:cursor-not-allowed disabled:text-subtle"
                >
                  {{ m.tersedia ? 'Pesan' : 'Belum tersedia' }}
                  <svg v-if="m.tersedia" width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg>
                </button>
              </div>
            </article>
          </div>
        </div>
      </section>

      <section id="cerita" class="scroll-mt-24 border-y border-line bg-surface py-16 lg:py-24">
        <div class="mx-auto grid max-w-7xl items-center gap-12 px-5 sm:px-8 lg:grid-cols-2">
          <div class="relative order-2 lg:order-1">
            <div class="overflow-hidden rounded-md border border-line">
              <img :src="aset.dapur" alt="Tim dapur SmartResto sedang menyiapkan hidangan" class="aspect-[4/3] w-full object-cover" loading="lazy" />
            </div>
            <div class="absolute -bottom-5 left-5 hidden items-center gap-3 rounded-sm bg-ink px-4 py-3 text-white sm:flex">
              <span class="font-display text-[24px] leading-none">12</span>
              <span class="text-[11px] leading-snug text-white/70">tahun<br />melayani</span>
            </div>
          </div>

          <div class="order-1 lg:order-2">
            <p class="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.22em] text-warm">
              <span class="h-px w-6 bg-warm"></span>
              Cerita Kami
            </p>
            <h2 class="mt-4 font-display text-[34px] font-semibold leading-tight tracking-[-0.01em] text-ink sm:text-[42px]">
              Dapur kecil yang tumbuh bersama tamunya
            </h2>
            <p class="mt-5 text-[15px] leading-relaxed text-muted">
              SmartResto dimulai pada 2012 dari dapur keluarga di Cikini. Resep warisan nenek, dikerjakan dengan tangan, lalu disajikan di meja-meja kayu yang sederhana.
            </p>
            <p class="mt-4 text-[15px] leading-relaxed text-muted">
              Kini kami tetap memegang prinsip yang sama: bahan segar, porsi jujur, dan pelayanan yang tulus. Teknologi kami gunakan hanya untuk membuat pengalaman Anda lebih mudah.
            </p>

            <div class="mt-8 grid grid-cols-2 gap-x-6 gap-y-5 border-t border-line pt-7">
              <div>
                <p class="font-display text-[28px] leading-none text-ink">48</p>
                <p class="mt-1.5 text-[12px] text-muted">Hidangan di menu</p>
              </div>
              <div>
                <p class="font-display text-[28px] leading-none text-ink">30+</p>
                <p class="mt-1.5 text-[12px] text-muted">Tim dapur & pelayanan</p>
              </div>
              <div>
                <p class="font-display text-[28px] leading-none text-ink">4,9</p>
                <p class="mt-1.5 text-[12px] text-muted">Rata-rata penilaian</p>
              </div>
              <div>
                <p class="font-display text-[28px] leading-none text-ink">100%</p>
                <p class="mt-1.5 text-[12px] text-muted">Bahan lokal segar</p>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section class="bg-primary py-16 text-white lg:py-24">
        <div class="mx-auto grid max-w-7xl items-center gap-12 px-5 sm:px-8 lg:grid-cols-2">
          <div>
            <p class="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.22em] text-gold">
              <span class="h-px w-6 bg-gold"></span>
              Asisten Menu AI
            </p>
            <h2 class="mt-4 font-display text-[34px] font-semibold leading-tight tracking-[-0.01em] sm:text-[42px]">
              Asisten yang mengerti selera Anda
            </h2>
            <p class="mt-5 max-w-lg text-[15px] leading-relaxed text-white/70">
              Tidak perlu menghafal menu. Ceritakan saja yang Anda inginkan — pedas, ringan, untuk berdua, atau sesuai budget — dan asisten kami menyusun rekomendasinya.
            </p>

            <ul class="mt-7 space-y-3.5">
              <li class="flex items-start gap-3 text-[14px] text-white/85">
                <span class="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-white/10 text-gold">
                  <svg width="11" height="11" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>
                </span>
                Rekomendasi sesuai selera dan budget
              </li>
              <li class="flex items-start gap-3 text-[14px] text-white/85">
                <span class="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-white/10 text-gold">
                  <svg width="11" height="11" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>
                </span>
                Tambah ke pesanan langsung dari percakapan
              </li>
              <li class="flex items-start gap-3 text-[14px] text-white/85">
                <span class="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-white/10 text-gold">
                  <svg width="11" height="11" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>
                </span>
                Saran pelengkap agar pengalaman makan lebih lengkap
              </li>
            </ul>

            <button
              @click="bukaChat"
              class="mt-8 inline-flex items-center gap-2 rounded-md bg-bg px-6 py-3.5 text-[14px] font-semibold text-ink transition-colors hover:bg-white"
            >
              Mulai chat dengan asisten
              <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg>
            </button>
          </div>

          <div class="lg:justify-self-end">
            <div class="w-full max-w-md rounded-md border border-white/10 bg-surface p-5 shadow-[0_30px_70px_-40px_rgba(0,0,0,0.55)]">
              <div class="flex items-center gap-3 border-b border-line pb-4">
                <span class="flex h-9 w-9 items-center justify-center rounded-full bg-primary text-white">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l1.9 4.8 4.8 1.9-4.8 1.9L12 16.4l-1.9-4.8-4.8-1.9 4.8-1.9L12 3Z"/><path d="M18.2 14.2l.9 2.2 2.2.9-2.2.9-.9 2.2-.9-2.2-2.2-.9 2.2-.9.9-2.2Z"/></svg>
                </span>
                <div>
                  <p class="text-[13px] font-semibold text-ink">Asisten SmartResto</p>
                  <p class="text-[11px] text-muted">Siap membantu memilih menu</p>
                </div>
              </div>

              <div class="space-y-3 pt-4">
                <div class="ml-auto max-w-[80%] rounded-lg rounded-br-sm bg-primary px-3.5 py-2.5 text-[12px] text-white">
                  Makan malam berdua, budget 150 ribu. Ada saran?
                </div>
                <div class="max-w-[88%] rounded-lg rounded-bl-sm border border-line bg-bg px-3.5 py-2.5 text-[12px] leading-relaxed text-ink-soft">
                  Untuk berdua, saya sarankan Iga Bakar Kecap dan Gado-Gado Segar. Total sekitar Rp114.000, pas dengan budget Anda.
                </div>
                <div class="flex flex-wrap gap-1.5">
                  <span class="rounded-full border border-line bg-bg px-2.5 py-1 text-[10px] text-muted">Pedas & gurih</span>
                  <span class="rounded-full border border-line bg-bg px-2.5 py-1 text-[10px] text-muted">Vegetarian</span>
                  <span class="rounded-full border border-line bg-bg px-2.5 py-1 text-[10px] text-muted">Di bawah 50 ribu</span>
                </div>
                <div class="flex items-center gap-2 rounded-md border border-line bg-bg px-3 py-2.5">
                  <span class="flex-1 text-[12px] text-subtle">Tulis preferensi Anda...</span>
                  <span class="flex h-7 w-7 items-center justify-center rounded-md bg-primary text-white">
                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12 20 4l-6 16-3-7-7-1Z"/></svg>
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section id="galeri" class="scroll-mt-24 bg-bg py-16 lg:py-24">
        <div class="mx-auto max-w-7xl px-5 sm:px-8">
          <div class="flex flex-col justify-between gap-4 md:flex-row md:items-end">
            <div>
              <p class="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.22em] text-warm">
                <span class="h-px w-6 bg-warm"></span>
                Galeri
              </p>
              <h2 class="mt-4 font-display text-[34px] font-semibold leading-tight tracking-[-0.01em] text-ink sm:text-[42px]">
                Suasana di meja kami
              </h2>
            </div>
            <p class="max-w-sm text-[14px] leading-relaxed text-muted">
              Ruang yang hangat untuk makan keluarga, pertemuan kecil, atau sekadar menikmati kopi sore.
            </p>
          </div>

          <div class="mt-9 grid gap-3 sm:grid-cols-2 lg:grid-cols-[1.35fr_1fr]">
            <div class="overflow-hidden rounded-md border border-line">
              <img :src="aset.galeri[0]" alt="Meja makan di SmartResto" class="h-full w-full object-cover aspect-[4/3]" loading="lazy" />
            </div>
            <div class="grid grid-cols-2 gap-3">
              <div class="overflow-hidden rounded-md border border-line">
                <img :src="aset.galeri[1]" alt="Hidangan segar" class="aspect-square w-full object-cover" loading="lazy" />
              </div>
              <div class="overflow-hidden rounded-md border border-line">
                <img :src="aset.galeri[2]" alt="Hidangan penutup" class="aspect-square w-full object-cover" loading="lazy" />
              </div>
              <div class="col-span-2 overflow-hidden rounded-md border border-line">
                <img :src="aset.galeri[3]" alt="Interior restoran" class="aspect-[2/1] w-full object-cover" loading="lazy" />
              </div>
            </div>
          </div>
        </div>
      </section>

      <section class="border-y border-line bg-surface py-16 lg:py-24">
        <div class="mx-auto max-w-7xl px-5 sm:px-8">
          <div class="max-w-xl">
            <p class="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.22em] text-warm">
              <span class="h-px w-6 bg-warm"></span>
              Kata Tamu
            </p>
            <h2 class="mt-4 font-display text-[34px] font-semibold leading-tight tracking-[-0.01em] text-ink sm:text-[42px]">
              Cerita dari meja mereka
            </h2>
          </div>

          <div class="mt-10 grid gap-8 md:grid-cols-3 md:gap-0 md:divide-x md:divide-line">
            <figure v-for="t in testimoni" :key="t.nama" class="flex h-full flex-col justify-between md:px-8 md:first:pl-0 md:last:pr-0">
              <div>
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-1 text-gold">
                    <span v-for="n in 5" :key="n" class="text-[12px] leading-none">★</span>
                  </div>
                  <span class="font-display text-[32px] leading-none text-line-strong">”</span>
                </div>
                <blockquote class="mt-4 font-display text-[17px] leading-relaxed text-ink">
                  {{ t.kutipan }}
                </blockquote>
              </div>
              <figcaption class="mt-6 border-t border-line pt-4">
                <p class="text-[13px] font-semibold text-ink">{{ t.nama }}</p>
                <p class="mt-0.5 text-[12px] text-muted">{{ t.peran }}</p>
              </figcaption>
            </figure>
          </div>
        </div>
      </section>

      <section id="kontak" class="scroll-mt-24 bg-bg py-16 lg:py-24">
        <div class="mx-auto grid max-w-7xl gap-10 px-5 sm:px-8 lg:grid-cols-2 lg:gap-16">
          <div>
            <p class="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.22em] text-warm">
              <span class="h-px w-6 bg-warm"></span>
              Kunjungi Kami
            </p>
            <h2 class="mt-4 font-display text-[34px] font-semibold leading-tight tracking-[-0.01em] text-ink sm:text-[42px]">
              Kami menantikan kedatangan Anda
            </h2>
            <p class="mt-4 max-w-md text-[15px] leading-relaxed text-muted">
              Datang langsung atau pesan dari meja. Untuk rombongan besar, silakan hubungi kami lebih dahulu.
            </p>

            <div class="mt-8 space-y-5">
              <div class="flex items-start gap-3">
                <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary-soft text-primary">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 21s7-5.6 7-11a7 7 0 1 0-14 0c0 5.4 7 11 7 11Z"/><circle cx="12" cy="10" r="2.5"/></svg>
                </span>
                <div>
                  <p class="text-[12px] font-semibold uppercase tracking-[0.14em] text-muted">Alamat</p>
                  <p class="mt-1 text-[14px] leading-relaxed text-ink">Jl. Cikini Raya No. 24, Menteng<br />Jakarta Pusat 10330</p>
                </div>
              </div>
              <div class="flex items-start gap-3">
                <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary-soft text-primary">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 5h16v14H4z"/><path d="m4 6 8 6 8-6"/></svg>
                </span>
                <div>
                  <p class="text-[12px] font-semibold uppercase tracking-[0.14em] text-muted">Email</p>
                  <a href="mailto:halo@smartresto.id" class="mt-1 block text-[14px] text-ink hover:text-primary">halo@smartresto.id</a>
                </div>
              </div>
              <div class="flex items-start gap-3">
                <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary-soft text-primary">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M21 16.9v2a2 2 0 0 1-2.2 2 19 19 0 0 1-8.3-3 18.6 18.6 0 0 1-5.7-5.7 19 19 0 0 1-3-8.4A2 2 0 0 1 3.8 2h2a2 2 0 0 1 2 1.7c.1 1 .4 1.9.7 2.8a2 2 0 0 1-.5 2.1L7 9.6a15 15 0 0 0 5.7 5.7l1-1a2 2 0 0 1 2.1-.5c.9.3 1.8.6 2.8.7a2 2 0 0 1 1.7 2Z"/></svg>
                </span>
                <div>
                  <p class="text-[12px] font-semibold uppercase tracking-[0.14em] text-muted">Telepon</p>
                  <a href="tel:+622155501234" class="mt-1 block text-[14px] text-ink hover:text-primary">+62 21 5550 1234</a>
                </div>
              </div>
            </div>

            <div class="mt-8 rounded-md border border-line bg-surface p-5">
              <p class="text-[12px] font-semibold uppercase tracking-[0.14em] text-muted">Jam operasional</p>
              <ul class="mt-3 divide-y divide-line">
                <li v-for="j in jamOperasional" :key="j.hari" class="flex items-center justify-between py-2.5 text-[13px]">
                  <span class="text-ink-soft">{{ j.hari }}</span>
                  <span class="font-medium text-ink">{{ j.waktu }}</span>
                </li>
              </ul>
            </div>
          </div>

          <div class="flex flex-col justify-center rounded-md border border-line bg-ink p-7 text-white sm:p-10">
            <p class="text-[10px] font-semibold uppercase tracking-[0.24em] text-gold">Reservasi & pesanan</p>
            <h3 class="mt-4 font-display text-[28px] font-semibold leading-tight sm:text-[32px]">
              Meja Anda sudah menunggu
            </h3>
            <p class="mt-3 text-[14px] leading-relaxed text-white/70">
              Pesan langsung dari meja, pindai QR untuk membuka menu meja Anda, atau biarkan asisten AI memilihkan hidangan terbaik.
            </p>

            <div class="mt-7 space-y-3">
              <button
                @click="pesanSekarang"
                class="flex w-full items-center justify-between rounded-md bg-bg px-5 py-3.5 text-[14px] font-semibold text-ink transition-colors hover:bg-white"
              >
                Pesan sekarang
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg>
              </button>
              <button
                @click="bukaChat"
                class="flex w-full items-center justify-between rounded-md border border-white/20 px-5 py-3.5 text-[14px] font-semibold text-white transition-colors hover:border-white/40 hover:bg-white/5"
              >
                Tanya asisten AI
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l1.9 4.8 4.8 1.9-4.8 1.9L12 16.4l-1.9-4.8-4.8-1.9 4.8-1.9L12 3Z"/><path d="M18.2 14.2l.9 2.2 2.2.9-2.2.9-.9 2.2-.9-2.2-2.2-.9 2.2-.9.9-2.2Z"/></svg>
              </button>
              <button
                @click="bukaScan"
                class="flex w-full items-center justify-between rounded-md border border-white/20 px-5 py-3.5 text-[14px] font-semibold text-white transition-colors hover:border-white/40 hover:bg-white/5"
              >
                Scan QR meja
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8V5a1 1 0 0 1 1-1h3M20 8V5a1 1 0 0 0-1-1h-3M4 16v3a1 1 0 0 0 1 1h3M20 16v3a1 1 0 0 1-1 1h-3"/><path d="M7 12h10"/></svg>
              </button>
            </div>

            <p class="mt-6 border-t border-white/10 pt-5 text-[12px] leading-relaxed text-white/50">
              Jl. Cikini Raya No. 24, Jakarta Pusat · Buka setiap hari 10.00 – 22.00
            </p>
          </div>
        </div>
      </section>
    </main>

    <footer class="bg-ink text-bg/70">
      <div class="mx-auto max-w-7xl px-5 py-14 sm:px-8">
        <div class="grid gap-10 sm:grid-cols-2 lg:grid-cols-[1.6fr_1fr_1fr_1.2fr]">
          <div>
            <div class="flex items-center gap-3">
              <span class="flex h-10 w-10 items-center justify-center rounded-md bg-white/10 font-display text-[19px] font-semibold text-white">S</span>
              <span class="leading-none">
                <span class="block font-display text-[21px] font-semibold tracking-tight text-white">SmartResto</span>
                <span class="mt-1 block text-[9px] font-medium uppercase tracking-[0.24em] text-white/50">Nusantara Kitchen</span>
              </span>
            </div>
            <p class="mt-5 max-w-xs text-[13px] leading-relaxed text-white/60">
              Masakan Nusantara yang dirawat dengan resep keluarga, disajikan dengan teknologi yang memudahkan.
            </p>
          </div>

          <div>
            <p class="text-[11px] font-semibold uppercase tracking-[0.18em] text-white/40">Navigasi</p>
            <ul class="mt-4 space-y-2.5">
              <li v-for="l in navLinks" :key="l.href">
                <a :href="l.href" class="text-[13px] text-white/70 transition-colors hover:text-white">{{ l.label }}</a>
              </li>
            </ul>
          </div>

          <div>
            <p class="text-[11px] font-semibold uppercase tracking-[0.18em] text-white/40">Layanan</p>
            <ul class="mt-4 space-y-2.5">
              <li><button @click="pesanSekarang" class="text-[13px] text-white/70 transition-colors hover:text-white">Pesan dari meja</button></li>
              <li><button @click="bukaChat" class="text-[13px] text-white/70 transition-colors hover:text-white">Asisten menu AI</button></li>
              <li><NuxtLink to="/login" class="text-[13px] text-white/70 transition-colors hover:text-white">Masuk staf</NuxtLink></li>
            </ul>
          </div>

          <div>
            <p class="text-[11px] font-semibold uppercase tracking-[0.18em] text-white/40">Kontak</p>
            <ul class="mt-4 space-y-2.5 text-[13px] text-white/70">
              <li>Jl. Cikini Raya No. 24<br />Jakarta Pusat 10330</li>
              <li><a href="tel:+622155501234" class="transition-colors hover:text-white">+62 21 5550 1234</a></li>
              <li><a href="mailto:halo@smartresto.id" class="transition-colors hover:text-white">halo@smartresto.id</a></li>
            </ul>
          </div>
        </div>

        <div class="mt-12 flex flex-col items-start justify-between gap-3 border-t border-white/10 pt-6 text-[12px] text-white/45 sm:flex-row sm:items-center">
          <p>© {{ new Date().getFullYear() }} SmartResto. Seluruh hak cipta dilindungi.</p>
          <p>Dibuat dengan hati di Jakarta.</p>
        </div>
      </div>
    </footer>

    <AiChatWidget />
  </div>
</template>
