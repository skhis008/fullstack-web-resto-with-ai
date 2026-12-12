<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'
import { gambarUntuk } from '~/data/menu'
import type { Menu } from '~/types/resto'

const route = useRoute()
const restoService = useRestoService()
const terbukaScan = useState<boolean>('qr_scan_open', () => false)
const { items: keranjang, totalHarga } = useCart()

const mejaId = computed(() => Number(route.query.meja_id || 1))
const nomorMeja = computed(() => String(route.query.nomor_meja || mejaId.value))

const menus = ref<Menu[]>([])
const kategoriAktif = ref('Semua')
const loading = ref(true)

onMounted(async () => {
  try {
    const res = await restoService.getMenu({ limit: 100 })
    menus.value = res.data || []
  } catch {
    menus.value = []
  } finally {
    loading.value = false
  }
})

const daftarKategori = computed(() => {
  const cats = new Set(menus.value.map((m) => m.kategori).filter(Boolean))
  return ['Semua', ...Array.from(cats)]
})

const menuTersaring = computed(() => {
  if (kategoriAktif.value === 'Semua') return menus.value
  return menus.value.filter((m) => m.kategori === kategoriAktif.value)
})

const menuTampil = computed(() =>
  menuTersaring.value.map((menu, index) => ({
    ...menu,
    gambar: gambarUntuk(menu, index),
  }))
)

const formatRp = (n: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n)
</script>

<template>
  <div class="min-h-screen bg-bg pb-24 lg:pb-0">
    <header class="sticky top-0 z-30 border-b border-line bg-bg/90 backdrop-blur-md">
      <div class="mx-auto flex h-[72px] max-w-7xl items-center justify-between gap-4 px-5 sm:px-8">
        <div class="flex min-w-0 items-center gap-4">
          <NuxtLink to="/" class="flex shrink-0 items-center gap-3">
            <span class="flex h-9 w-9 items-center justify-center rounded-sm bg-primary font-display text-[18px] font-semibold text-white">S</span>
            <span class="hidden font-display text-[19px] font-semibold tracking-tight text-ink sm:block">SmartResto</span>
          </NuxtLink>
          <span class="hidden h-5 w-px bg-line md:block"></span>
          <div class="hidden items-center gap-2 text-[12px] text-muted md:flex">
            <span class="uppercase tracking-[0.12em]">Meja</span>
            <span class="inline-flex items-center rounded-sm border border-line-strong bg-surface px-2.5 py-1 font-semibold text-ink">{{ nomorMeja }}</span>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <div class="inline-flex items-center gap-2 rounded-sm border border-line-strong bg-surface px-3 py-2 text-[11.5px] font-semibold text-ink md:hidden">
            Meja {{ nomorMeja }}
          </div>
          <button
            class="inline-flex items-center gap-2 rounded-sm px-3 py-2.5 text-[12.5px] font-medium text-ink transition-colors hover:bg-primary-soft sm:px-4"
            @click="terbukaScan = true"
          >
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
              <path d="M4 8V5a1 1 0 0 1 1-1h3M20 8V5a1 1 0 0 0-1-1h-3M4 16v3a1 1 0 0 0 1 1h3M20 16v3a1 1 0 0 1-1 1h-3" />
              <path d="M7 12h10" />
            </svg>
            <span class="hidden sm:inline">Scan QR</span>
          </button>
          <NuxtLink to="/" class="inline-flex items-center gap-2 rounded-sm px-3 py-2.5 text-[12.5px] font-medium text-muted transition-colors hover:bg-primary-soft hover:text-ink">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="m15 18-6-6 6-6" /></svg>
            <span class="hidden sm:inline">Ganti meja</span>
          </NuxtLink>
        </div>
      </div>
    </header>

    <section class="border-b border-line bg-bg-alt/50">
      <div class="mx-auto max-w-7xl px-5 py-10 sm:px-8 md:py-14">
        <div class="grid gap-8 md:grid-cols-[minmax(0,1fr)_auto] md:items-end">
          <div class="max-w-2xl">
            <div class="mb-4 flex items-center gap-3">
              <span class="h-px w-8 bg-warm"></span>
              <p class="text-[11px] font-semibold uppercase tracking-[0.18em] text-warm">Dine-in · Meja {{ nomorMeja }}</p>
            </div>
            <h1 class="font-display text-[38px] font-semibold leading-[1.05] tracking-[-0.02em] text-ink sm:text-[48px] md:text-[54px]">
              Menu untuk meja Anda.
            </h1>
            <p class="mt-4 max-w-xl text-[14px] leading-relaxed text-muted sm:text-[15px]">
              Pilih hidangan, atur jumlah, lalu kirim langsung ke dapur. Tim kami akan menyiapkannya untuk Anda.
            </p>
          </div>

          <div class="flex items-center gap-5 border-t border-line pt-5 md:border-l md:border-t-0 md:pl-8 md:pt-0">
            <div>
              <p class="text-[10px] font-semibold uppercase tracking-[0.16em] text-subtle">Meja</p>
              <p class="mt-1 font-display text-[30px] font-semibold leading-none text-ink">{{ nomorMeja }}</p>
            </div>
            <span class="h-12 w-px bg-line"></span>
            <div>
              <p class="text-[10px] font-semibold uppercase tracking-[0.16em] text-subtle">Dapur</p>
              <p class="mt-1 flex items-center gap-2 text-[13px] font-medium text-ink">
                <span class="h-1.5 w-1.5 rounded-full bg-gold"></span>
                Siap menerima
              </p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <main class="mx-auto max-w-7xl px-5 py-8 sm:px-8 md:py-12">
      <div class="grid grid-cols-1 items-start gap-8 lg:grid-cols-[minmax(0,1fr)_360px]">
        <div class="min-w-0 space-y-8">
          <SmartAiBox />

          <section>
            <div class="flex flex-col gap-4 border-b border-line pb-5 sm:flex-row sm:items-end sm:justify-between">
              <div>
                <h2 class="font-display text-[28px] font-semibold tracking-tight text-ink sm:text-[32px]">Daftar hidangan</h2>
                <p class="mt-1 text-[13px] text-muted">Pilih kategori untuk mempersempit pilihan.</p>
              </div>
              <span class="self-start rounded-sm border border-line bg-surface px-3 py-1.5 text-[11.5px] font-medium text-muted sm:self-auto">
                {{ menuTersaring.length }} menu
              </span>
            </div>

            <div class="mt-5 flex flex-wrap items-center gap-x-6 gap-y-2 border-b border-line">
              <button
                v-for="kat in daftarKategori"
                :key="kat"
                :class="[
                  '-mb-px border-b-2 pb-3 text-[12.5px] font-semibold uppercase tracking-[0.1em] transition-colors',
                  kategoriAktif === kat
                    ? 'border-primary text-ink'
                    : 'border-transparent text-muted hover:border-line-strong hover:text-ink',
                ]"
                @click="kategoriAktif = kat"
              >
                {{ kat }}
              </button>
            </div>

            <div v-if="loading" class="mt-6 grid gap-4 sm:grid-cols-2">
              <div v-for="n in 6" :key="n" class="h-[300px] animate-pulse rounded-md border border-line bg-bg-alt"></div>
            </div>

            <div v-else-if="menuTampil.length === 0" class="mt-6 rounded-md border border-dashed border-line-strong bg-bg/60 py-16 text-center">
              <p class="text-[14px] font-medium text-ink">Menu belum tersedia</p>
              <p class="mt-1 text-[12.5px] text-muted">Coba pilih kategori lain.</p>
            </div>

            <div v-else class="mt-6 grid gap-4 sm:grid-cols-2">
              <MenuCard v-for="item in menuTampil" :key="item.id" :menu="item" />
            </div>
          </section>
        </div>

        <CartPanel :meja-id="mejaId" :nomor-meja="nomorMeja" />
      </div>
    </main>

    <div class="fixed inset-x-0 bottom-0 z-30 border-t border-line bg-surface/95 px-5 py-3 backdrop-blur-md lg:hidden">
      <div class="mx-auto flex max-w-7xl items-center justify-between gap-4">
        <div>
          <p class="text-[10px] font-semibold uppercase tracking-[0.14em] text-muted">Total · {{ keranjang.length }} item</p>
          <p class="mt-0.5 font-display text-[21px] font-semibold leading-none text-ink">{{ formatRp(totalHarga) }}</p>
        </div>
        <a
          href="#keranjang"
          class="inline-flex items-center gap-2 rounded-sm bg-primary px-4 py-3 text-[11.5px] font-semibold uppercase tracking-[0.1em] text-white"
        >
          Lihat pesanan
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14" /></svg>
        </a>
      </div>
    </div>
  </div>
</template>
