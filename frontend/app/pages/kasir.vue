<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'
import type { Meja, Menu, Pesanan } from '~/types/resto'

definePageMeta({ middleware: 'auth' })

const router = useRouter()
const resto = useRestoService()
const { user, hydrate, logout } = useAuth()

const pesanan = ref<Pesanan[]>([])
const mejaList = ref<Meja[]>([])
const loading = ref(true)
const memproses = ref<number | null>(null)
const notice = ref('')
const noticeErr = ref('')
const filter = ref<'aktif' | 'belum_bayar' | 'lunas' | 'semua'>('aktif')
const tabs: { key: 'aktif' | 'belum_bayar' | 'lunas' | 'semua'; label: string }[] = [
  { key: 'aktif', label: 'Aktif' },
  { key: 'belum_bayar', label: 'Belum' },
  { key: 'lunas', label: 'Lunas' },
  { key: 'semua', label: 'Semua' },
]
const cari = ref('')
const terpilihId = ref<number | null>(null)
const uangDiterima = ref<number | null>(null)
const terakhirUpdate = ref<Date | null>(null)
let timer: ReturnType<typeof setInterval> | undefined

interface ItemBaru {
  menu: Menu
  jumlah: number
}

const dialogBuka = ref(false)
const menuList = ref<Menu[]>([])
const menuLoading = ref(false)
const cariMenu = ref('')
const menyimpan = ref(false)
const formErr = ref('')
const itemBaru = ref<ItemBaru[]>([])
const formBaru = reactive<{ tipe: 'dine_in' | 'takeaway'; meja_id: number | null; nama: string }>({
  tipe: 'dine_in',
  meja_id: null,
  nama: '',
})

onMounted(async () => {
  hydrate()
  if (user.value && !['kasir', 'admin'].includes(user.value.role)) {
    router.replace('/staff')
    return
  }
  await muatData()
  timer = setInterval(() => { void muatData(true) }, 20000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})

const formatRp = (n: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n || 0)

const formatTime = (iso: string) => {
  try {
    return new Date(iso).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
  } catch {
    return iso
  }
}

const formatDateTime = (iso: string) => {
  try {
    return new Date(iso).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' })
  } catch {
    return iso
  }
}

const muatData = async (silent = false) => {
  if (!silent) loading.value = true
  try {
    const [resPesanan, resMeja] = await Promise.all([resto.getPesanan(), resto.getMeja()])
    pesanan.value = resPesanan.data || []
    mejaList.value = resMeja.data || []
    terakhirUpdate.value = new Date()
    if (!silent) noticeErr.value = ''
    pastikanPilihan()
  } catch (e: any) {
    if (e?.status === 401 || e?.statusCode === 401) {
      logout()
      router.push('/login')
      return
    }
    if (!silent) noticeErr.value = e?.data?.pesan || 'Gagal memuat data kasir.'
  } finally {
    loading.value = false
  }
}

const daftarTampil = computed(() => {
  const kata = cari.value.trim().toLowerCase()
  let daftar = pesanan.value

  if (filter.value === 'aktif') {
    daftar = daftar.filter((p) => p.status_bayar !== 'lunas' && p.status_pesanan !== 'selesai')
  } else if (filter.value === 'belum_bayar') {
    daftar = daftar.filter((p) => p.status_bayar !== 'lunas')
  } else if (filter.value === 'lunas') {
    daftar = daftar.filter((p) => p.status_bayar === 'lunas')
  }

  if (kata) {
    daftar = daftar.filter((p) => {
      const teks = `${p.kode_pesanan} ${p.nama_pelanggan} ${lokasiPesanan(p)}`.toLowerCase()
      return teks.includes(kata)
    })
  }

  return daftar
})

const pesananTerpilih = computed(() => {
  return pesanan.value.find((p) => p.id === terpilihId.value) || null
})

const pastikanPilihan = () => {
  if (terpilihId.value && daftarTampil.value.some((p) => p.id === terpilihId.value)) return
  terpilihId.value = daftarTampil.value[0]?.id ?? null
}

const pilihPesanan = (p: Pesanan) => {
  terpilihId.value = p.id
  uangDiterima.value = null
  notice.value = ''
  noticeErr.value = ''
}

const tipePesanan = (p: Pesanan) => (p.tipe_pesanan === 'takeaway' ? 'takeaway' : 'dine_in')
const lokasiPesanan = (p: Pesanan) => tipePesanan(p) === 'takeaway' ? 'Takeaway' : `Meja ${p.meja?.nomor_meja || p.meja_id}`

const mejaKosong = computed(() => mejaList.value.filter((m) => m.status === 'kosong'))
const menuTampil = computed(() => {
  const kata = cariMenu.value.trim().toLowerCase()
  return menuList.value.filter((m) => {
    if (m.tersedia === false) return false
    return !kata || `${m.nama} ${m.kategori}`.toLowerCase().includes(kata)
  })
})
const totalBaru = computed(() => itemBaru.value.reduce((total, item) => total + item.menu.harga * item.jumlah, 0))
const totalQtyBaru = computed(() => itemBaru.value.reduce((total, item) => total + item.jumlah, 0))
const jumlahItemMenu = (id: number) => itemBaru.value.find((item) => item.menu.id === id)?.jumlah || 0

const muatMenu = async () => {
  if (menuList.value.length) return
  menuLoading.value = true
  try {
    const res = await resto.getMenu({ limit: 200 })
    menuList.value = res.data || []
  } catch (e: any) {
    formErr.value = e?.data?.pesan || 'Gagal memuat daftar menu.'
  } finally {
    menuLoading.value = false
  }
}

const resetFormBaru = () => {
  formBaru.tipe = 'dine_in'
  formBaru.meja_id = null
  formBaru.nama = ''
  itemBaru.value = []
  cariMenu.value = ''
  formErr.value = ''
}

const bukaDialog = async () => {
  notice.value = ''
  noticeErr.value = ''
  resetFormBaru()
  dialogBuka.value = true
  await Promise.all([muatMenu(), muatData(true)])
  if (!formBaru.meja_id || !mejaKosong.value.some((m) => m.id === formBaru.meja_id)) {
    formBaru.meja_id = mejaKosong.value[0]?.id ?? null
  }
}

const tutupDialog = () => {
  if (menyimpan.value) return
  dialogBuka.value = false
}

const pilihTipe = (tipe: 'dine_in' | 'takeaway') => {
  formBaru.tipe = tipe
  if (tipe === 'takeaway') {
    formBaru.meja_id = null
  } else {
    formBaru.meja_id = mejaKosong.value[0]?.id ?? null
  }
  formErr.value = ''
}

const tambahItem = (menu: Menu) => {
  formErr.value = ''
  const ada = itemBaru.value.find((item) => item.menu.id === menu.id)
  if (ada) {
    ada.jumlah += 1
    return
  }
  itemBaru.value.push({ menu, jumlah: 1 })
}

const ubahJumlah = (menuId: number, delta: number) => {
  const item = itemBaru.value.find((i) => i.menu.id === menuId)
  if (!item) return
  item.jumlah += delta
  if (item.jumlah <= 0) {
    itemBaru.value = itemBaru.value.filter((i) => i.menu.id !== menuId)
  }
}

const hapusItem = (menuId: number) => {
  itemBaru.value = itemBaru.value.filter((item) => item.menu.id !== menuId)
}

const simpanPesananBaru = async () => {
  formErr.value = ''
  const nama = formBaru.nama.trim()

  if (nama.length < 2) {
    formErr.value = 'Nama pelanggan minimal 2 karakter.'
    return
  }
  if (itemBaru.value.length === 0) {
    formErr.value = 'Pilih minimal satu menu.'
    return
  }
  if (formBaru.tipe === 'dine_in' && !formBaru.meja_id) {
    formErr.value = 'Pilih meja untuk pesanan dine-in.'
    return
  }

  menyimpan.value = true
  try {
    const res = await resto.buatPesanan({
      tipe_pesanan: formBaru.tipe,
      meja_id: formBaru.tipe === 'dine_in' ? formBaru.meja_id ?? undefined : undefined,
      nama_pelanggan: nama,
      items: itemBaru.value.map((item) => ({ menu_id: item.menu.id, jumlah: item.jumlah })),
    })
    const baru = res.data
    dialogBuka.value = false
    filter.value = 'aktif'
    notice.value = `Pesanan ${baru.kode_pesanan} berhasil dibuat${baru.tipe_pesanan === 'takeaway' ? ' (takeaway)' : ''}.`
    resetFormBaru()
    await muatData(true)
    terpilihId.value = baru.id
  } catch (e: any) {
    formErr.value = e?.data?.pesan || 'Gagal membuat pesanan.'
  } finally {
    menyimpan.value = false
  }
}

watch([filter, cari], () => {
  pastikanPilihan()
})

watch(terpilihId, () => {
  uangDiterima.value = null
})

const hitungan = computed(() => {
  const aktif = pesanan.value.filter((p) => p.status_bayar !== 'lunas' && p.status_pesanan !== 'selesai').length
  const belumBayar = pesanan.value.filter((p) => p.status_bayar !== 'lunas').length
  const hariIni = new Date().toDateString()
  const lunasHariIni = pesanan.value.filter((p) => {
    if (p.status_bayar !== 'lunas') return false
    const waktu = p.updated_at || p.created_at
    return new Date(waktu).toDateString() === hariIni
  })
  const pendapatan = lunasHariIni.reduce((total, p) => total + p.total_harga, 0)

  return {
    aktif,
    belumBayar,
    lunasHariIni: lunasHariIni.length,
    pendapatan,
    mejaTerisi: mejaList.value.filter((m) => m.status === 'terisi').length,
    totalMeja: mejaList.value.length,
  }
})

const jumlahItem = (p: Pesanan) => (p.items || []).reduce((total, item) => total + item.jumlah, 0)

const statusBadge = (status: string) => {
  if (status === 'pending') return 'border-amber-200 bg-amber-50 text-amber-700'
  if (status === 'dimasak') return 'border-primary-line bg-primary-soft text-primary'
  return 'border-line bg-bg-alt text-muted'
}

const statusLabel: Record<string, string> = {
  pending: 'Menunggu',
  dimasak: 'Dimasak',
  selesai: 'Selesai',
}

const bayarBadge = (status: string) => status === 'lunas'
  ? 'border-primary-line bg-primary-soft text-primary'
  : 'border-rose-200 bg-rose-50 text-rose-700'

const totalBayar = computed(() => pesananTerpilih.value?.total_harga || 0)
const uangNominal = computed(() => Number(uangDiterima.value || 0))
const kembalian = computed(() => Math.max(0, uangNominal.value - totalBayar.value))
const bisaBayar = computed(() => uangNominal.value === 0 || uangNominal.value >= totalBayar.value)

const pilihanUang = computed(() => {
  const total = totalBayar.value
  if (!total) return []
  const opsi = [total, 50000, 100000, 150000, 200000, 250000, 300000]
  return [...new Set(opsi.filter((n) => n >= total))].slice(0, 4)
})

const bayar = async (p: Pesanan) => {
  if (p.status_bayar === 'lunas' || memproses.value) return
  memproses.value = p.id
  notice.value = ''
  noticeErr.value = ''
  try {
    await resto.bayarPesanan(p.id)
    notice.value = `Pembayaran ${p.kode_pesanan} berhasil.${tipePesanan(p) === 'takeaway' ? '' : ` Meja ${p.meja?.nomor_meja || p.meja_id} kembali kosong.`}`
    uangDiterima.value = null
    await muatData(true)
  } catch (e: any) {
    noticeErr.value = e?.data?.pesan || 'Gagal memproses pembayaran.'
  } finally {
    memproses.value = null
  }
}

const doLogout = () => {
  logout()
  router.push('/login')
}
</script>

<template>
  <div class="min-h-screen bg-bg">
    <header class="sticky top-0 z-40 border-b border-line bg-bg/90 backdrop-blur-md">
      <div class="mx-auto flex h-[72px] max-w-[1500px] items-center justify-between gap-4 px-5 sm:px-8">
        <div class="flex min-w-0 items-center gap-4">
          <NuxtLink to="/" class="flex shrink-0 items-center gap-3">
            <span class="flex h-9 w-9 items-center justify-center rounded-sm bg-primary font-display text-[20px] font-semibold text-white">S</span>
            <span class="font-display text-[21px] font-semibold tracking-tight text-ink">SmartResto</span>
          </NuxtLink>
          <span class="hidden h-5 w-px bg-line sm:block"></span>
          <div class="hidden items-center gap-2 sm:flex">
            <span class="text-[11px] font-semibold uppercase tracking-[0.16em] text-warm">Kasir</span>
            <span class="flex items-center gap-1.5 rounded-sm border border-line bg-surface px-2 py-1 text-[10.5px] font-medium text-muted">
              <span class="h-1.5 w-1.5 rounded-full bg-gold"></span>
              Live
            </span>
          </div>
        </div>

        <div class="flex items-center gap-2 sm:gap-3">
          <span class="hidden items-center gap-2 rounded-sm border border-line bg-surface px-3 py-2 text-[11.5px] text-muted md:flex">
            Meja terisi
            <span class="font-semibold text-ink">{{ hitungan.mejaTerisi }}/{{ hitungan.totalMeja }}</span>
          </span>
          <div class="hidden items-center gap-2.5 rounded-sm border border-line bg-surface px-3 py-2 lg:flex">
            <span class="flex h-7 w-7 items-center justify-center rounded-full bg-primary-soft text-[11px] font-semibold text-primary">
              {{ (user?.nama || 'K').charAt(0).toUpperCase() }}
            </span>
            <div class="leading-tight">
              <p class="text-[12px] font-semibold text-ink">{{ user?.nama || 'Kasir' }}</p>
              <p class="text-[10px] uppercase tracking-[0.12em] text-muted">{{ user?.role || 'kasir' }}</p>
            </div>
          </div>
          <NuxtLink
            v-if="user?.role !== 'kasir'"
            to="/staff"
            class="hidden items-center gap-1.5 rounded-sm px-3 py-2.5 text-[12px] font-medium text-muted transition-colors hover:bg-surface hover:text-ink md:inline-flex"
          >
            Dashboard
          </NuxtLink>
          <button
            class="inline-flex items-center gap-2 rounded-sm border border-line bg-surface px-3 py-2.5 text-[12px] font-medium text-muted transition-colors hover:border-line-strong hover:text-ink"
            @click="doLogout"
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" /><path d="M16 17l5-5-5-5" /><path d="M21 12H9" /></svg>
            <span class="hidden sm:inline">Keluar</span>
          </button>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-[1500px] px-5 py-6 sm:px-8 md:py-8">
      <div class="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <div class="mb-2.5 flex items-center gap-3">
            <span class="h-px w-7 bg-warm"></span>
            <p class="text-[10.5px] font-semibold uppercase tracking-[0.2em] text-warm">Meja kasir</p>
          </div>
          <h1 class="font-display text-[34px] font-semibold leading-none tracking-tight text-ink sm:text-[40px]">Pesanan & pembayaran</h1>
          <p class="mt-2 text-[13px] text-muted">Buat pesanan baru, pantau antrean, dan proses pembayaran.</p>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <p v-if="terakhirUpdate" class="hidden text-[11px] text-muted xl:block">
            Diperbarui {{ terakhirUpdate.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', second: '2-digit' }) }}
          </p>
          <button
            class="inline-flex items-center gap-2 rounded-sm bg-primary px-4 py-2.5 text-[11.5px] font-semibold uppercase tracking-[0.08em] text-white transition-colors hover:bg-primary-hover"
            @click="bukaDialog"
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14" /></svg>
            Pesanan baru
          </button>
          <button
            class="inline-flex items-center gap-2 rounded-sm border border-line bg-surface px-3.5 py-2.5 text-[11.5px] font-semibold uppercase tracking-[0.08em] text-ink-soft transition-colors hover:bg-bg-alt"
            :disabled="loading"
            @click="muatData()"
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M21 12a9 9 0 1 1-2.64-6.36" /><path d="M21 3v6h-6" /></svg>
            Muat ulang
          </button>
        </div>
      </div>

      <div class="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="rounded-md border border-line bg-surface p-4">
          <p class="text-[10.5px] font-semibold uppercase tracking-[0.12em] text-muted">Antrean aktif</p>
          <p class="mt-2 font-display text-[30px] font-semibold leading-none text-ink">{{ hitungan.aktif }}</p>
          <p class="mt-1.5 text-[11px] text-muted">Belum dibayar & belum selesai</p>
        </div>
        <div class="rounded-md border border-warm/25 bg-warm-soft/60 p-4">
          <p class="text-[10.5px] font-semibold uppercase tracking-[0.12em] text-warm">Belum dibayar</p>
          <p class="mt-2 font-display text-[30px] font-semibold leading-none text-ink">{{ hitungan.belumBayar }}</p>
          <p class="mt-1.5 text-[11px] text-muted">Menunggu pembayaran</p>
        </div>
        <div class="rounded-md border border-line bg-surface p-4">
          <p class="text-[10.5px] font-semibold uppercase tracking-[0.12em] text-muted">Lunas hari ini</p>
          <p class="mt-2 font-display text-[30px] font-semibold leading-none text-ink">{{ hitungan.lunasHariIni }}</p>
          <p class="mt-1.5 text-[11px] text-muted">Transaksi selesai</p>
        </div>
        <div class="rounded-md border border-line bg-surface p-4">
          <p class="text-[10.5px] font-semibold uppercase tracking-[0.12em] text-muted">Pendapatan hari ini</p>
          <p class="mt-2 font-display text-[24px] font-semibold leading-none text-ink">{{ formatRp(hitungan.pendapatan) }}</p>
          <p class="mt-1.5 text-[11px] text-muted">Dari pesanan lunas</p>
        </div>
      </div>

      <div v-if="notice" class="mb-4 rounded-sm border border-primary-line bg-primary-soft px-4 py-3 text-[12.5px] text-primary">{{ notice }}</div>
      <div v-if="noticeErr" class="mb-4 rounded-sm border border-rose-200 bg-rose-50 px-4 py-3 text-[12.5px] text-rose-700">{{ noticeErr }}</div>

      <div class="grid gap-6 lg:grid-cols-[370px_minmax(0,1fr)]">
        <aside class="flex max-h-[560px] flex-col overflow-hidden rounded-md border border-line bg-surface lg:sticky lg:top-[88px] lg:h-[calc(100vh-112px)] lg:max-h-none">
          <div class="border-b border-line p-4">
            <div class="flex items-center justify-between gap-3">
              <h2 class="font-display text-[24px] font-semibold leading-none text-ink">Antrean</h2>
              <span class="rounded-sm border border-line bg-bg px-2.5 py-1 text-[11px] font-semibold text-muted">{{ daftarTampil.length }}</span>
            </div>

            <label class="relative mt-3 block">
              <span class="sr-only">Cari pesanan</span>
              <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-subtle">
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7"><circle cx="11" cy="11" r="6.5" /><path d="m16 16 4.2 4.2" stroke-linecap="round" /></svg>
              </span>
              <input
                v-model="cari"
                type="text"
                placeholder="Cari kode, nama, atau meja"
                class="w-full rounded-sm border border-line bg-bg py-2.5 pl-9 pr-3 text-[12.5px] text-ink placeholder:text-subtle focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/10"
              />
            </label>

            <div class="mt-3 grid grid-cols-4 gap-1 rounded-sm border border-line bg-bg p-1">
              <button
                v-for="tab in tabs"
                :key="tab.key"
                :class="[
                  'rounded-sm py-2 text-[10.5px] font-semibold uppercase tracking-[0.06em] transition-colors',
                  filter === tab.key ? 'bg-surface text-ink' : 'text-muted hover:text-ink',
                ]"
                @click="filter = tab.key"
              >
                {{ tab.label }}
              </button>
            </div>
          </div>

          <div class="flex-1 overflow-y-auto">
            <div v-if="loading" class="space-y-2 p-3">
              <div v-for="n in 4" :key="n" class="h-24 animate-pulse rounded-sm border border-line bg-bg-alt"></div>
            </div>

            <div v-else-if="daftarTampil.length === 0" class="px-6 py-14 text-center">
              <p class="font-display text-[20px] font-semibold text-ink">Tidak ada pesanan</p>
              <p class="mt-1.5 text-[12px] leading-relaxed text-muted">Pesanan baru dari pelanggan akan muncul otomatis di sini.</p>
              <button
                class="mt-4 inline-flex items-center gap-2 rounded-sm border border-line bg-bg px-3.5 py-2 text-[11px] font-semibold text-ink-soft transition-colors hover:bg-bg-alt"
                @click="bukaDialog"
              >
                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14" /></svg>
                Buat pesanan
              </button>
            </div>

            <div v-else>
              <button
                v-for="p in daftarTampil"
                :key="p.id"
                :class="[
                  'block w-full border-b border-l-2 border-line px-4 py-3.5 text-left transition-colors last:border-b-0',
                  terpilihId === p.id
                    ? 'border-l-primary bg-primary-soft/60'
                    : 'border-l-transparent hover:bg-bg',
                ]"
                @click="pilihPesanan(p)"
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <p class="font-mono text-[10px] uppercase tracking-[0.08em] text-muted">{{ p.kode_pesanan }}</p>
                    <p class="mt-1 truncate text-[13.5px] font-semibold text-ink">{{ p.nama_pelanggan }}</p>
                    <p class="mt-1 text-[11px] text-muted">
                      {{ lokasiPesanan(p) }}
                      <span class="mx-1 text-line-strong">·</span>
                      {{ jumlahItem(p) }} item
                      <span class="mx-1 text-line-strong">·</span>
                      {{ formatTime(p.created_at) }}
                    </p>
                  </div>
                  <div class="shrink-0 text-right">
                    <p class="font-display text-[17px] font-semibold leading-none text-ink">{{ formatRp(p.total_harga) }}</p>
                    <span :class="['mt-2 inline-flex rounded-sm border px-1.5 py-0.5 text-[9.5px] font-semibold uppercase tracking-[0.05em]', bayarBadge(p.status_bayar)]">
                      {{ p.status_bayar === 'lunas' ? 'Lunas' : 'Belum bayar' }}
                    </span>
                  </div>
                </div>
              </button>
            </div>
          </div>
        </aside>

        <section v-if="pesananTerpilih" class="min-w-0">
          <div class="overflow-hidden rounded-md border border-line bg-surface">
            <div class="flex flex-col justify-between gap-4 border-b border-line p-5 sm:p-6 lg:flex-row lg:items-start">
              <div class="min-w-0">
                <p class="text-[10.5px] font-semibold uppercase tracking-[0.16em] text-warm">Detail pesanan</p>
                <h2 class="mt-1.5 font-mono text-[20px] font-semibold tracking-tight text-ink">{{ pesananTerpilih.kode_pesanan }}</h2>
                <div class="mt-2 flex flex-wrap items-center gap-x-2.5 gap-y-1 text-[12.5px] text-muted">
                  <span class="font-medium text-ink">{{ pesananTerpilih.nama_pelanggan }}</span>
                  <span class="text-line-strong">·</span>
                  <span>{{ lokasiPesanan(pesananTerpilih) }}</span>
                  <span class="text-line-strong">·</span>
                  <span>{{ formatDateTime(pesananTerpilih.created_at) }}</span>
                </div>
                <div class="mt-3 flex flex-wrap items-center gap-2">
                  <span class="rounded-sm border border-line bg-bg px-2 py-1 text-[10px] font-semibold uppercase tracking-[0.06em] text-muted">
                    {{ tipePesanan(pesananTerpilih) === 'takeaway' ? 'Takeaway' : 'Dine-in' }}
                  </span>
                  <span :class="['rounded-sm border px-2 py-1 text-[10px] font-semibold uppercase tracking-[0.06em]', statusBadge(pesananTerpilih.status_pesanan)]">
                    {{ statusLabel[pesananTerpilih.status_pesanan] || pesananTerpilih.status_pesanan }}
                  </span>
                  <span :class="['rounded-sm border px-2 py-1 text-[10px] font-semibold uppercase tracking-[0.06em]', bayarBadge(pesananTerpilih.status_bayar)]">
                    {{ pesananTerpilih.status_bayar === 'lunas' ? 'Lunas' : 'Belum bayar' }}
                  </span>
                </div>
              </div>
              <NuxtLink
                :to="`/track/${pesananTerpilih.kode_pesanan}`"
                target="_blank"
                class="inline-flex shrink-0 items-center gap-1.5 self-start rounded-sm border border-line bg-bg px-3 py-2 text-[11px] font-semibold text-ink-soft transition-colors hover:bg-bg-alt"
              >
                Lihat tracking
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M7 17 17 7M7 7h10v10" /></svg>
              </NuxtLink>
            </div>

            <div class="grid gap-6 p-5 sm:p-6 lg:grid-cols-[minmax(0,1fr)_300px]">
              <div class="min-w-0">
                <div class="mb-3 flex items-center justify-between">
                  <h3 class="font-display text-[21px] font-semibold text-ink">Rincian pesanan</h3>
                  <span class="text-[11px] uppercase tracking-[0.08em] text-muted">{{ jumlahItem(pesananTerpilih) }} item</span>
                </div>

                <ul class="divide-y divide-line border-y border-line">
                  <li v-for="item in (pesananTerpilih.items || [])" :key="item.id" class="flex items-start justify-between gap-4 py-3.5">
                    <div class="flex min-w-0 items-start gap-3">
                      <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-sm border border-line bg-bg text-[11.5px] font-semibold tabular-nums text-ink">{{ item.jumlah }}×</span>
                      <div class="min-w-0">
                        <p class="truncate text-[13.5px] font-medium text-ink">{{ item.menu?.nama || 'Menu #' + item.menu_id }}</p>
                        <p class="mt-0.5 text-[11px] text-muted">{{ formatRp(item.harga_satuan) }} / porsi</p>
                      </div>
                    </div>
                    <p class="shrink-0 text-[13px] font-semibold tabular-nums text-ink">{{ formatRp(item.subtotal) }}</p>
                  </li>
                </ul>

                <div class="mt-4 flex items-center justify-between rounded-sm border border-line bg-bg/60 px-4 py-3 lg:hidden">
                  <span class="text-[11px] font-semibold uppercase tracking-[0.1em] text-muted">Total</span>
                  <span class="font-display text-[24px] font-semibold text-ink">{{ formatRp(totalBayar) }}</span>
                </div>
              </div>

              <aside class="h-fit rounded-sm border border-line bg-bg/60 p-4 lg:sticky lg:top-[96px]">
                <p class="text-[10.5px] font-semibold uppercase tracking-[0.16em] text-muted">Pembayaran</p>

                <div class="mt-4 space-y-2.5 border-b border-line pb-4 text-[12.5px]">
                  <div class="flex items-center justify-between">
                    <span class="text-muted">Jumlah item</span>
                    <span class="font-medium text-ink">{{ jumlahItem(pesananTerpilih) }} item</span>
                  </div>
                  <div class="flex items-center justify-between">
                    <span class="text-muted">Subtotal</span>
                    <span class="font-medium tabular-nums text-ink">{{ formatRp(totalBayar) }}</span>
                  </div>
                </div>

                <div class="flex items-baseline justify-between py-4">
                  <span class="text-[11px] font-semibold uppercase tracking-[0.12em] text-muted">Total</span>
                  <span class="font-display text-[30px] font-semibold leading-none text-ink">{{ formatRp(totalBayar) }}</span>
                </div>

                <template v-if="pesananTerpilih.status_bayar !== 'lunas'">
                  <div class="border-t border-line pt-4">
                    <label for="uang-diterima" class="mb-2 block text-[11px] font-semibold uppercase tracking-[0.1em] text-muted">Uang diterima (opsional)</label>
                    <input
                      id="uang-diterima"
                      v-model.number="uangDiterima"
                      type="number"
                      min="0"
                      placeholder="0"
                      class="w-full rounded-sm border border-line bg-surface px-3.5 py-2.5 text-[14px] text-ink placeholder:text-subtle focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/10"
                    />

                    <div class="mt-2 flex flex-wrap gap-1.5">
                      <button
                        v-for="nominal in pilihanUang"
                        :key="nominal"
                        class="rounded-sm border border-line bg-surface px-2.5 py-1.5 text-[10.5px] font-medium text-ink-soft transition-colors hover:border-line-strong hover:bg-bg-alt"
                        @click="uangDiterima = nominal"
                      >
                        {{ nominal === totalBayar ? 'Uang pas' : formatRp(nominal) }}
                      </button>
                    </div>

                    <div v-if="uangNominal > 0" class="mt-3 flex items-center justify-between rounded-sm border border-line bg-surface px-3 py-2.5">
                      <span class="text-[11px] text-muted">Kembalian</span>
                      <span class="text-[13px] font-semibold tabular-nums" :class="kembalian >= 0 ? 'text-ink' : 'text-rose-700'">
                        {{ formatRp(Math.max(0, kembalian)) }}
                      </span>
                    </div>
                    <p v-if="!bisaBayar" class="mt-2 text-[11px] text-rose-700">Uang diterima kurang dari total pembayaran.</p>

                    <button
                      class="mt-4 w-full rounded-sm bg-primary py-3.5 text-[11.5px] font-semibold uppercase tracking-[0.12em] text-white transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:bg-line disabled:text-subtle"
                      :disabled="memproses === pesananTerpilih.id || !bisaBayar"
                      @click="bayar(pesananTerpilih)"
                    >
                      {{ memproses === pesananTerpilih.id ? 'Memproses pembayaran' : 'Konfirmasi pembayaran' }}
                    </button>
                    <p class="mt-2 text-center text-[10.5px] leading-relaxed text-muted">
                      {{ tipePesanan(pesananTerpilih) === 'takeaway' ? 'Pesanan akan ditandai lunas.' : 'Pesanan akan ditandai lunas dan meja kembali kosong.' }}
                    </p>
                  </div>
                </template>

                <div v-else class="border-t border-line pt-4">
                  <div class="rounded-sm border border-primary-line bg-primary-soft px-3.5 py-3">
                    <p class="flex items-center gap-2 text-[12px] font-semibold text-primary">
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5" /></svg>
                      Pembayaran sudah lunas
                    </p>
                    <p class="mt-1 text-[11px] leading-relaxed text-muted">
                      {{ tipePesanan(pesananTerpilih) === 'takeaway' ? 'Pesanan selesai dan siap diambil pelanggan.' : 'Pesanan selesai dan meja sudah dikosongkan.' }}
                    </p>
                  </div>
                </div>
              </aside>
            </div>
          </div>
        </section>

        <section v-else class="flex min-h-[420px] items-center justify-center rounded-md border border-dashed border-line-strong bg-bg/50 px-6 text-center">
          <div>
            <span class="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-sm border border-line bg-surface text-muted">
              <svg width="22" height="22" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.5"><path d="M6 3h12a1 1 0 0 1 1 1v17l-3-2-2 2-2-2-2 2-2-2-3 2V4a1 1 0 0 1 1-1Z" stroke-linecap="round" stroke-linejoin="round" /><path d="M9 8h6M9 12h6" stroke-linecap="round" /></svg>
            </span>
            <p class="font-display text-[22px] font-semibold text-ink">Pilih pesanan</p>
            <p class="mt-1.5 max-w-xs text-[12.5px] leading-relaxed text-muted">Pilih salah satu pesanan di antrean untuk melihat rincian dan memproses pembayaran.</p>
          </div>
        </section>
      </div>
    </main>

    <div
      v-if="dialogBuka"
      class="fixed inset-0 z-50 overflow-y-auto bg-ink/50 p-3 sm:p-6"
      @click.self="tutupDialog"
    >
      <div class="mx-auto my-2 w-full max-w-5xl overflow-hidden rounded-md border border-line bg-surface shadow-[0_24px_60px_-24px_rgba(20,28,38,0.45)] sm:my-6">
        <div class="flex items-start justify-between gap-4 border-b border-line px-5 py-4 sm:px-6">
          <div>
            <p class="text-[10.5px] font-semibold uppercase tracking-[0.18em] text-warm">Transaksi baru</p>
            <h2 class="mt-1 font-display text-[27px] font-semibold leading-none tracking-tight text-ink">Tambah pesanan</h2>
            <p class="mt-1.5 text-[12px] text-muted">Buat pesanan dine-in atau takeaway langsung dari kasir.</p>
          </div>
          <button
            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-sm border border-line bg-bg text-muted transition-colors hover:bg-bg-alt hover:text-ink disabled:opacity-50"
            :disabled="menyimpan"
            aria-label="Tutup"
            @click="tutupDialog"
          >
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
          </button>
        </div>

        <div class="border-b border-line px-5 py-4 sm:px-6">
          <div class="grid gap-3 md:grid-cols-[minmax(190px,auto)_minmax(0,1fr)_minmax(0,1fr)] md:items-end">
            <div>
              <p class="mb-2 text-[10.5px] font-semibold uppercase tracking-[0.1em] text-muted">Tipe pesanan</p>
              <div class="grid grid-cols-2 gap-1 rounded-sm border border-line bg-bg p-1">
                <button
                  :class="[
                    'rounded-sm py-2 text-[11px] font-semibold uppercase tracking-[0.06em] transition-colors',
                    formBaru.tipe === 'dine_in' ? 'bg-surface text-ink' : 'text-muted hover:text-ink',
                  ]"
                  @click="pilihTipe('dine_in')"
                >
                  Dine-in
                </button>
                <button
                  :class="[
                    'rounded-sm py-2 text-[11px] font-semibold uppercase tracking-[0.06em] transition-colors',
                    formBaru.tipe === 'takeaway' ? 'bg-surface text-ink' : 'text-muted hover:text-ink',
                  ]"
                  @click="pilihTipe('takeaway')"
                >
                  Takeaway
                </button>
              </div>
            </div>

            <label class="block">
              <span class="mb-2 block text-[10.5px] font-semibold uppercase tracking-[0.1em] text-muted">Nama pelanggan</span>
              <input
                v-model="formBaru.nama"
                type="text"
                placeholder="Nama pemesan"
                class="w-full rounded-sm border border-line bg-bg px-3.5 py-2.5 text-[13px] text-ink placeholder:text-subtle focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/10"
              />
            </label>

            <label v-if="formBaru.tipe === 'dine_in'" class="block">
              <span class="mb-2 block text-[10.5px] font-semibold uppercase tracking-[0.1em] text-muted">Meja</span>
              <select
                v-model.number="formBaru.meja_id"
                class="w-full rounded-sm border border-line bg-bg px-3.5 py-2.5 text-[13px] text-ink focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/10"
              >
                <option :value="null" disabled>{{ mejaKosong.length ? 'Pilih meja kosong' : 'Tidak ada meja kosong' }}</option>
                <option v-for="m in mejaKosong" :key="m.id" :value="m.id">Meja {{ m.nomor_meja }}</option>
              </select>
            </label>
            <div v-else class="rounded-sm border border-warm/25 bg-warm-soft/50 px-3.5 py-2.5">
              <p class="text-[11px] font-semibold text-warm">Tanpa meja</p>
              <p class="text-[10.5px] text-muted">Pesanan diambil pelanggan.</p>
            </div>
          </div>
        </div>

        <div class="grid md:grid-cols-[minmax(0,1fr)_340px]">
          <div class="border-b border-line p-5 sm:p-6 md:border-b-0 md:border-r">
            <div class="mb-3 flex items-center justify-between gap-3">
              <h3 class="font-display text-[21px] font-semibold text-ink">Pilih menu</h3>
              <span class="text-[10.5px] uppercase tracking-[0.08em] text-muted">{{ menuTampil.length }} menu</span>
            </div>

            <label class="relative block">
              <span class="sr-only">Cari menu</span>
              <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-subtle">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7"><circle cx="11" cy="11" r="6.5" /><path d="m16 16 4.2 4.2" stroke-linecap="round" /></svg>
              </span>
              <input
                v-model="cariMenu"
                type="text"
                placeholder="Cari menu atau kategori"
                class="w-full rounded-sm border border-line bg-bg py-2.5 pl-9 pr-3 text-[12.5px] text-ink placeholder:text-subtle focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/10"
              />
            </label>

            <div class="mt-3 max-h-[420px] space-y-2 overflow-y-auto pr-1">
              <div v-if="menuLoading" class="space-y-2">
                <div v-for="n in 5" :key="n" class="h-16 animate-pulse rounded-sm border border-line bg-bg-alt"></div>
              </div>
              <div v-else-if="menuTampil.length === 0" class="rounded-sm border border-dashed border-line-strong bg-bg/50 px-4 py-10 text-center text-[12px] text-muted">
                Menu tidak ditemukan.
              </div>
              <template v-else>
                <button
                  v-for="menu in menuTampil"
                  :key="menu.id"
                  class="flex w-full items-center justify-between gap-4 rounded-sm border border-line bg-bg/40 px-3.5 py-3 text-left transition-colors hover:border-line-strong hover:bg-bg"
                  @click="tambahItem(menu)"
                >
                  <div class="min-w-0">
                    <p class="truncate text-[13px] font-semibold text-ink">{{ menu.nama }}</p>
                    <p class="mt-0.5 text-[10.5px] uppercase tracking-[0.06em] text-muted">{{ menu.kategori }} · {{ formatRp(menu.harga) }}</p>
                    <p v-if="jumlahItemMenu(menu.id)" class="mt-1 text-[10.5px] font-semibold text-primary">{{ jumlahItemMenu(menu.id) }} di keranjang</p>
                  </div>
                  <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-sm border border-line bg-surface text-ink-soft">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14" /></svg>
                  </span>
                </button>
              </template>
            </div>
          </div>

          <aside class="flex min-h-[320px] flex-col bg-bg/40 p-5 sm:p-6">
            <div class="flex items-center justify-between gap-3">
              <h3 class="font-display text-[21px] font-semibold text-ink">Ringkasan</h3>
              <span class="rounded-sm border border-line bg-surface px-2 py-1 text-[10.5px] font-semibold text-muted">{{ totalQtyBaru }} item</span>
            </div>

            <div class="mt-3 flex-1 space-y-2 overflow-y-auto pr-1">
              <div v-if="itemBaru.length === 0" class="rounded-sm border border-dashed border-line-strong bg-surface/60 px-4 py-10 text-center text-[12px] leading-relaxed text-muted">
                Belum ada menu dipilih.<br />Klik menu di sebelah kiri untuk menambahkan.
              </div>
              <div
                v-for="item in itemBaru"
                :key="item.menu.id"
                class="rounded-sm border border-line bg-surface p-3"
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <p class="truncate text-[12.5px] font-semibold text-ink">{{ item.menu.nama }}</p>
                    <p class="mt-0.5 text-[10.5px] text-muted">{{ formatRp(item.menu.harga) }}</p>
                  </div>
                  <button class="text-subtle transition-colors hover:text-danger" aria-label="Hapus item" @click="hapusItem(item.menu.id)">
                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
                  </button>
                </div>
                <div class="mt-2.5 flex items-center justify-between gap-3">
                  <div class="flex items-center gap-1">
                    <button class="flex h-7 w-7 items-center justify-center rounded-sm border border-line bg-bg text-ink-soft" @click="ubahJumlah(item.menu.id, -1)">
                      <svg width="11" height="11" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2.2" stroke-linecap="round"><path d="M5 12h14" /></svg>
                    </button>
                    <span class="w-7 text-center text-[12px] font-semibold tabular-nums text-ink">{{ item.jumlah }}</span>
                    <button class="flex h-7 w-7 items-center justify-center rounded-sm border border-line bg-bg text-ink-soft" @click="ubahJumlah(item.menu.id, 1)">
                      <svg width="11" height="11" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2.2" stroke-linecap="round"><path d="M12 5v14M5 12h14" /></svg>
                    </button>
                  </div>
                  <p class="text-[12.5px] font-semibold tabular-nums text-ink">{{ formatRp(item.menu.harga * item.jumlah) }}</p>
                </div>
              </div>
            </div>

            <div class="mt-4 border-t border-line pt-4">
              <div class="flex items-baseline justify-between gap-3">
                <span class="text-[11px] font-semibold uppercase tracking-[0.1em] text-muted">Total</span>
                <span class="font-display text-[27px] font-semibold leading-none text-ink">{{ formatRp(totalBaru) }}</span>
              </div>

              <p v-if="formErr" class="mt-3 rounded-sm border border-rose-200 bg-rose-50 px-3 py-2 text-[11px] leading-relaxed text-rose-700">{{ formErr }}</p>

              <button
                class="mt-3 w-full rounded-sm bg-primary py-3.5 text-[11.5px] font-semibold uppercase tracking-[0.12em] text-white transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:bg-line disabled:text-subtle"
                :disabled="menyimpan || itemBaru.length === 0"
                @click="simpanPesananBaru"
              >
                {{ menyimpan ? 'Menyimpan pesanan' : 'Buat pesanan' }}
              </button>
              <p class="mt-2 text-center text-[10.5px] leading-relaxed text-muted">Pesanan akan masuk ke antrean kasir.</p>
            </div>
          </aside>
        </div>
      </div>
    </div>
  </div>
</template>
