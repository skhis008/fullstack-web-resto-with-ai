<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'
import type { Pesanan } from '~/types/resto'

definePageMeta({ middleware: 'auth' })

const router = useRouter()
const resto = useRestoService()
const { user, hydrate, logout } = useAuth()

const isAdmin = computed(() => user.value?.role === 'admin')

const tab = ref<'pesanan' | 'menu' | 'meja' | 'staf'>('pesanan')
const loading = ref(false)
const notice = ref('')
const noticeErr = ref('')

// Pesanan
const pesanan = ref<Pesanan[]>([])
const filterStatus = ref('')
const filterBayar = ref('')

// Menu
const menus = ref<any[]>([])
const kategoriOptions = [
  { value: 'makanan', label: 'Makanan' },
  { value: 'minuman', label: 'Minuman' },
  { value: 'cemilan', label: 'Cemilan / Dessert' },
  { value: 'paket', label: 'Paket Hemat' },
]
const menuForm = reactive({ nama: '', kategori: 'makanan', harga: 0, tersedia: true })
const hargaDisplay = computed({
  get: () => {
    if (!menuForm.harga) return ''
    return new Intl.NumberFormat('id-ID').format(menuForm.harga)
  },
  set: (val: string) => {
    const angkaBersih = Number(val.replace(/\D/g, ''))
    menuForm.harga = Number.isNaN(angkaBersih) ? 0 : angkaBersih
  },
})
const menuLoading = ref(false)
const editingMenuId = ref<number | null>(null)
const aiLoading = ref(false)

// Meja & Modal QR
const mejaList = ref<any[]>([])
const nomorMejaBaru = ref('')
const mejaLoading = ref(false)
const qrModal = reactive({
  open: false,
  nomorMeja: '',
  blobUrl: '',
  loading: false,
})

// Staf (Admin Only)
const stafForm = reactive({
  nama: '',
  username: '',
  password: '',
  role: 'kasir',
})
const stafLoading = ref(false)

onMounted(async () => {
  hydrate()
  if (user.value?.role === 'kasir') {
    await router.replace('/kasir')
    return
  }
  await refreshAll()
})

onBeforeUnmount(() => {
  if (qrModal.blobUrl) URL.revokeObjectURL(qrModal.blobUrl)
})

const getErrMsg = (e: any, fallback: string) => e?.message || e?.data?.pesan || e?.data?.message || fallback

const refreshAll = async () => {
  loading.value = true
  noticeErr.value = ''
  try {
    await Promise.all([loadPesanan(), loadMenu(), loadMeja()])
  } catch (e: any) {
    if (e?.status === 401 || e?.statusCode === 401) {
      logout()
      router.push('/login')
      return
    }
    noticeErr.value = getErrMsg(e, 'Gagal memuat data. Pastikan Anda sudah login.')
  } finally {
    loading.value = false
  }
}

const loadPesanan = async () => {
  const res = await resto.getPesanan({
    status_pesanan: filterStatus.value || undefined,
    status_bayar: filterBayar.value || undefined,
  })
  pesanan.value = res.data || []
}
const loadMenu = async () => {
  const res = await resto.getMenu({ limit: 50 })
  menus.value = res.data || []
}
const loadMeja = async () => {
  const res = await resto.getMeja()
  mejaList.value = res.data || []
}

const formatRp = (n: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n || 0)

const formatTime = (iso: string) => {
  try {
    return new Date(iso).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' })
  } catch {
    return iso
  }
}

const lokasiPesanan = (p: Pesanan) =>
  p.tipe_pesanan === 'takeaway' ? 'Takeaway' : `Meja ${p.meja?.nomor_meja || p.meja_id}`

const setStatus = async (p: Pesanan, status: string) => {
  notice.value = ''
  noticeErr.value = ''
  try {
    await resto.updateStatusPesanan(p.id, status)
    notice.value = `Status pesanan ${p.kode_pesanan} diperbarui.`
    await loadPesanan()
  } catch (e: any) {
    noticeErr.value = getErrMsg(e, 'Gagal memperbarui status.')
  }
}

const bayar = async (p: Pesanan) => {
  notice.value = ''
  noticeErr.value = ''
  try {
    await resto.bayarPesanan(p.id)
    notice.value = `Pesanan ${p.kode_pesanan} ditandai lunas.`
    await Promise.all([loadPesanan(), loadMeja()])
  } catch (e: any) {
    noticeErr.value = getErrMsg(e, 'Gagal memproses pembayaran.')
  }
}

const resetMenuForm = () => {
  menuForm.nama = ''
  menuForm.kategori = 'makanan'
  menuForm.harga = 0
  menuForm.tersedia = true
  editingMenuId.value = null
}

const submitMenu = async () => {
  if (menuForm.harga <= 0) {
    noticeErr.value = 'Harga menu harus lebih dari Rp 0.'
    return
  }
  menuLoading.value = true
  notice.value = ''
  noticeErr.value = ''
  try {
    if (editingMenuId.value) {
      await resto.ubahMenu(editingMenuId.value, { ...menuForm })
      notice.value = 'Menu berhasil diperbarui.'
    } else {
      await resto.tambahMenu({
        nama: menuForm.nama,
        kategori: menuForm.kategori,
        harga: Number(menuForm.harga),
        tersedia: menuForm.tersedia,
      })
      notice.value = 'Menu berhasil ditambahkan.'
    }
    resetMenuForm()
    await loadMenu()
  } catch (e: any) {
    noticeErr.value = getErrMsg(e, 'Gagal menyimpan menu.')
  } finally {
    menuLoading.value = false
  }
}

const editMenu = (m: any) => {
  editingMenuId.value = m.id
  menuForm.nama = m.nama
  const normalizedKategori = (m.kategori || 'makanan').toLowerCase()
  menuForm.kategori = kategoriOptions.some(opt => opt.value === normalizedKategori) ? normalizedKategori : 'makanan'
  menuForm.harga = m.harga
  menuForm.tersedia = !!m.tersedia
  tab.value = 'menu'
}

const hapusMenu = async (m: any) => {
  if (!confirm(`Hapus menu "${m.nama}"?`)) return
  notice.value = ''
  noticeErr.value = ''
  try {
    await resto.hapusMenu(m.id)
    notice.value = 'Menu dihapus.'
    await loadMenu()
  } catch (e: any) {
    noticeErr.value = getErrMsg(e, 'Gagal menghapus menu.')
  }
}

const generateDeskripsi = async () => {
  if (!menuForm.nama || !menuForm.kategori || !menuForm.harga) {
    noticeErr.value = 'Isi nama, kategori, dan harga dulu untuk generate deskripsi.'
    return
  }
  aiLoading.value = true
  noticeErr.value = ''
  try {
    const res = await resto.generateDeskripsiAI({
      nama: menuForm.nama,
      kategori: menuForm.kategori,
      harga: Number(menuForm.harga),
    })
    notice.value = `Saran AI: ${res.data.deskripsi_menarik} (Tag: ${(res.data.tag_rasa || []).join(', ')})`
  } catch (e: any) {
    noticeErr.value = getErrMsg(e, 'Gagal generate deskripsi AI.')
  } finally {
    aiLoading.value = false
  }
}

const tambahMeja = async () => {
  if (!nomorMejaBaru.value.trim()) return
  mejaLoading.value = true
  notice.value = ''
  noticeErr.value = ''
  try {
    await resto.tambahMeja(nomorMejaBaru.value.trim())
    notice.value = 'Meja berhasil ditambahkan.'
    nomorMejaBaru.value = ''
    await loadMeja()
  } catch (e: any) {
    noticeErr.value = getErrMsg(e, 'Gagal menambah meja.')
  } finally {
    mejaLoading.value = false
  }
}

const lihatQrMeja = async (m: any) => {
  noticeErr.value = ''
  if (qrModal.blobUrl) {
    URL.revokeObjectURL(qrModal.blobUrl)
    qrModal.blobUrl = ''
  }
  qrModal.nomorMeja = m.nomor_meja
  qrModal.open = true
  qrModal.loading = true
  try {
    qrModal.blobUrl = await resto.getQrMejaUrl(m.id)
  } catch (e: any) {
    qrModal.open = false
    noticeErr.value = getErrMsg(e, 'Gagal memuat QR code meja.')
  } finally {
    qrModal.loading = false
  }
}

const tutupQrModal = () => {
  qrModal.open = false
  if (qrModal.blobUrl) {
    URL.revokeObjectURL(qrModal.blobUrl)
    qrModal.blobUrl = ''
  }
}

const submitStaf = async () => {
  notice.value = ''
  noticeErr.value = ''
  if (stafForm.password.length < 8) {
    noticeErr.value = 'Password staf minimal 8 karakter.'
    return
  }
  stafLoading.value = true
  try {
    await resto.register({
      nama: stafForm.nama.trim(),
      username: stafForm.username.trim(),
      password: stafForm.password,
      role: stafForm.role,
    })
    notice.value = `Akun ${stafForm.role} (${stafForm.username}) berhasil dibuat.`
    stafForm.nama = ''
    stafForm.username = ''
    stafForm.password = ''
    stafForm.role = 'kasir'
  } catch (e: any) {
    noticeErr.value = getErrMsg(e, 'Gagal membuat akun staf.')
  } finally {
    stafLoading.value = false
  }
}

const doLogout = () => {
  logout()
  router.push('/login')
}

const statusBadge = (s: string) => {
  if (s === 'pending') return 'bg-amber-50 text-amber-700 border-amber-100'
  if (s === 'dimasak') return 'bg-sky-50 text-sky-700 border-sky-100'
  if (s === 'selesai') return 'bg-primary-soft text-primary border-primary-line'
  return 'bg-[#f3f4f6] text-muted border-line'
}
const bayarBadge = (s: string) =>
  s === 'lunas' ? 'bg-primary-soft text-primary border-primary-line' : 'bg-rose-50 text-rose-700 border-rose-100'

const ringkasan = computed(() => {
  const aktif = pesanan.value.filter(p => p.status_pesanan !== 'selesai').length
  const belumBayar = pesanan.value.filter(p => p.status_bayar !== 'lunas').length
  return [
    { label: 'Total pesanan', value: pesanan.value.length, tone: 'text-ink', bg: 'bg-surface' },
    { label: 'Perlu diproses', value: aktif, tone: 'text-amber-700', bg: 'bg-amber-50/60' },
    { label: 'Belum dibayar', value: belumBayar, tone: 'text-rose-700', bg: 'bg-rose-50/60' },
    { label: 'Menu aktif', value: menus.value.length, tone: 'text-primary', bg: 'bg-primary-soft/50' },
  ]
})
</script>

<template>
  <div class="min-h-screen bg-bg">
    <header class="sticky top-0 z-30 bg-surface/85 backdrop-blur-md border-b border-line/80">
      <div class="mx-auto max-w-7xl px-5 sm:px-8 h-[72px] flex items-center justify-between gap-4">
        <div class="flex items-center gap-4 min-w-0">
          <NuxtLink to="/" class="flex items-center gap-3 shrink-0">
            <div class="w-9 h-9 rounded-sm bg-primary text-white flex items-center justify-center">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3c-3.5 0-6.5 2.6-6.5 6.2 0 2.1 1 3.8 2.6 4.9V21h7.8v-6.9c1.6-1.1 2.6-2.8 2.6-4.9C18.5 5.6 15.5 3 12 3Z"/><path d="M9 21h6"/></svg>
            </div>
            <span class="text-[16px] font-bold tracking-tight text-ink">SmartResto</span>
          </NuxtLink>
          <span class="hidden sm:block w-px h-5 bg-line"></span>
          <span class="hidden sm:block text-[13px] text-muted">Dashboard staf</span>
        </div>
        <div class="flex items-center gap-3 sm:gap-4">
          <div class="hidden md:flex items-center gap-3 px-3 py-2 rounded-sm bg-bg-alt border border-line">
            <div class="w-8 h-8 rounded-lg bg-primary-soft text-primary flex items-center justify-center text-[12px] font-bold">
              {{ (user?.nama || 'S').charAt(0).toUpperCase() }}
            </div>
            <div class="leading-tight">
              <p class="text-[13px] font-semibold text-ink">{{ user?.nama || 'Staf' }}</p>
              <p class="text-[11px] text-muted capitalize">{{ user?.role || 'staf' }}</p>
            </div>
          </div>
          <NuxtLink
            v-if="isAdmin"
            to="/kasir"
            class="hidden md:inline-flex items-center gap-2 px-4 py-2.5 text-[13px] font-medium text-primary bg-primary-soft border border-primary-line rounded-sm hover:bg-primary/10 transition-colors"
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="2.5" y="5" width="19" height="14" rx="2"/><path d="M2.5 10h19"/></svg>
            Mode kasir
          </NuxtLink>
          <button @click="doLogout" class="inline-flex items-center gap-2 px-4 py-2.5 text-[13px] font-medium text-muted hover:text-ink hover:bg-bg-alt border border-transparent hover:border-line rounded-sm transition-colors">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><path d="M16 17l5-5-5-5"/><path d="M21 12H9"/></svg>
            <span class="hidden sm:inline">Keluar</span>
          </button>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-7xl px-5 sm:px-8 py-8 md:py-10">
      <div class="flex flex-col md:flex-row md:items-end justify-between gap-5 mb-8">
        <div>
          <p class="text-[12px] font-semibold tracking-[0.12em] uppercase text-primary mb-3">Operasional harian</p>
          <h1 class="text-[32px] md:text-[40px] font-display font-semibold tracking-tight text-ink">Dashboard</h1>
          <p class="text-[15px] text-muted mt-2">Pantau pesanan masuk, kelola menu, dan atur meja pelanggan.</p>
        </div>
        <button @click="refreshAll" class="self-start inline-flex items-center gap-2 px-4 py-3 text-[13px] font-semibold border border-line bg-surface rounded-sm hover:bg-bg-alt transition-colors text-ink-soft">
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/></svg>
          Muat ulang data
        </button>
      </div>

      <div class="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        <div v-for="s in ringkasan" :key="s.label" class="rounded-md border border-line p-5 shadow-[0_1px_2px_rgba(17,24,39,0.03)]" :class="s.bg">
          <p class="text-[12px] font-medium text-muted mb-2">{{ s.label }}</p>
          <p class="text-[28px] font-display font-semibold tracking-tight" :class="s.tone">{{ s.value }}</p>
        </div>
      </div>

      <div v-if="notice" class="mb-5 px-4 py-3.5 rounded-sm bg-primary-soft border border-primary-line/70 text-[13px] text-primary flex items-start gap-3">
        <span class="mt-0.5 shrink-0"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8"><circle cx="12" cy="12" r="8"/><path d="m9 12 2 2 4-5" stroke-linecap="round" stroke-linejoin="round"/></svg></span>
        <span>{{ notice }}</span>
      </div>
      <div v-if="noticeErr" class="mb-5 px-4 py-3.5 rounded-sm bg-danger-soft border border-red-100 text-[13px] text-danger flex items-start gap-3">
        <span class="mt-0.5 shrink-0"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8"><circle cx="12" cy="12" r="8"/><path d="M12 7v5l3 2" stroke-linecap="round"/></svg></span>
        <span>{{ noticeErr }}</span>
      </div>

      <div class="bg-surface border border-line rounded-md shadow-[0_1px_2px_rgba(17,24,39,0.03)] overflow-hidden">
        <div class="px-4 sm:px-6 border-b border-line bg-surface">
          <div class="flex gap-1 overflow-x-auto">
            <button @click="tab = 'pesanan'" :class="['px-4 py-4 text-[14px] font-semibold border-b-2 -mb-px transition-colors whitespace-nowrap', tab === 'pesanan' ? 'border-primary text-primary' : 'border-transparent text-muted hover:text-ink']">
              Pesanan
              <span class="ml-2 inline-flex items-center justify-center min-w-[20px] h-5 px-1.5 rounded-full text-[11px]" :class="tab === 'pesanan' ? 'bg-primary-soft text-primary' : 'bg-bg-alt text-muted'">{{ pesanan.length }}</span>
            </button>
            <button v-if="isAdmin" @click="tab = 'menu'" :class="['px-4 py-4 text-[14px] font-semibold border-b-2 -mb-px transition-colors whitespace-nowrap', tab === 'menu' ? 'border-primary text-primary' : 'border-transparent text-muted hover:text-ink']">
              Menu
              <span class="ml-2 inline-flex items-center justify-center min-w-[20px] h-5 px-1.5 rounded-full text-[11px]" :class="tab === 'menu' ? 'bg-primary-soft text-primary' : 'bg-bg-alt text-muted'">{{ menus.length }}</span>
            </button>
            <button v-if="isAdmin" @click="tab = 'meja'" :class="['px-4 py-4 text-[14px] font-semibold border-b-2 -mb-px transition-colors whitespace-nowrap', tab === 'meja' ? 'border-primary text-primary' : 'border-transparent text-muted hover:text-ink']">
              Meja
              <span class="ml-2 inline-flex items-center justify-center min-w-[20px] h-5 px-1.5 rounded-full text-[11px]" :class="tab === 'meja' ? 'bg-primary-soft text-primary' : 'bg-bg-alt text-muted'">{{ mejaList.length }}</span>
            </button>
            <button v-if="isAdmin" @click="tab = 'staf'" :class="['px-4 py-4 text-[14px] font-semibold border-b-2 -mb-px transition-colors whitespace-nowrap', tab === 'staf' ? 'border-primary text-primary' : 'border-transparent text-muted hover:text-ink']">
              Staf
            </button>
          </div>
        </div>

        <div class="p-5 sm:p-6">
          <!-- PESANAN -->
          <section v-if="tab === 'pesanan'" class="space-y-5">
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <div class="flex flex-wrap items-center gap-3">
                <select v-model="filterStatus" @change="loadPesanan" class="px-3.5 py-2.5 text-[13px] bg-bg border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8 text-ink">
                  <option value="">Semua status dapur</option>
                  <option value="pending">Pending</option>
                  <option value="dimasak">Dimasak</option>
                  <option value="selesai">Selesai</option>
                </select>
                <select v-model="filterBayar" @change="loadPesanan" class="px-3.5 py-2.5 text-[13px] bg-bg border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8 text-ink">
                  <option value="">Semua status bayar</option>
                  <option value="belum_bayar">Belum bayar</option>
                  <option value="lunas">Lunas</option>
                </select>
              </div>
              <p class="text-[13px] text-muted">Menampilkan <span class="font-semibold text-ink">{{ pesanan.length }}</span> pesanan</p>
            </div>

            <div v-if="loading" class="space-y-4">
              <div v-for="n in 3" :key="n" class="h-44 rounded-md bg-bg-alt border border-line animate-pulse"></div>
            </div>

            <div v-else-if="pesanan.length === 0" class="py-14 text-center border border-dashed border-line rounded-md bg-bg/60">
              <p class="text-[15px] font-semibold text-ink mb-1">Belum ada pesanan</p>
              <p class="text-[13px] text-muted">Pesanan baru dari pelanggan akan muncul di sini.</p>
            </div>

            <div v-else class="space-y-4">
              <article v-for="p in pesanan" :key="p.id" class="bg-bg/40 border border-line rounded-md p-5 hover:bg-surface transition-colors">
                <div class="flex flex-col lg:flex-row lg:items-start justify-between gap-4 mb-4">
                  <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-2.5 mb-2">
                      <p class="font-mono text-[13px] text-ink font-semibold">{{ p.kode_pesanan }}</p>
                      <span :class="['px-2.5 py-1 text-[11px] font-semibold rounded-full border capitalize', statusBadge(p.status_pesanan)]">{{ p.status_pesanan }}</span>
                      <span :class="['px-2.5 py-1 text-[11px] font-semibold rounded-full border', bayarBadge(p.status_bayar)]">{{ p.status_bayar === 'lunas' ? 'Lunas' : 'Belum bayar' }}</span>
                    </div>
                    <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[14px]">
                      <span class="font-medium text-ink">{{ p.nama_pelanggan }}</span>
                      <span class="text-line-strong">•</span>
                      <span class="text-muted">{{ lokasiPesanan(p) }}</span>
                      <span class="text-line-strong">•</span>
                      <span class="text-muted">{{ formatTime(p.created_at) }}</span>
                    </div>
                  </div>
                  <div class="lg:text-right shrink-0">
                    <p class="text-[12px] text-muted mb-1">Total pembayaran</p>
                    <p class="text-[20px] font-display font-semibold tracking-tight text-ink">{{ (p as any).total_harga_rupiah || formatRp(p.total_harga) }}</p>
                  </div>
                </div>

                <div class="border-t border-line pt-4 mb-4">
                  <ul class="space-y-2">
                    <li v-for="it in (p.items || [])" :key="it.id" class="flex justify-between gap-4 text-[13px]">
                      <span class="text-muted"><span class="text-ink font-semibold mr-1.5">{{ it.jumlah }}×</span>{{ it.menu?.nama || 'Menu #'+it.menu_id }}</span>
                      <span class="text-ink tabular-nums">{{ (it as any).subtotal_rupiah || formatRp(it.subtotal) }}</span>
                    </li>
                  </ul>
                </div>

                <div class="flex flex-wrap items-center gap-2 pt-1">
                  <span class="text-[12px] text-muted mr-1">Aksi:</span>
                  <button @click="setStatus(p, 'dimasak')" :disabled="p.status_pesanan === 'dimasak' || p.status_bayar === 'lunas'"
                    class="px-3.5 py-2 text-[12px] font-semibold rounded-lg border border-sky-100 bg-sky-50 text-sky-700 hover:bg-sky-100 disabled:opacity-40 disabled:pointer-events-none transition-colors">Tandai dimasak</button>
                  <button @click="setStatus(p, 'selesai')" :disabled="p.status_pesanan === 'selesai' || p.status_bayar === 'lunas'"
                    class="px-3.5 py-2 text-[12px] font-semibold rounded-lg border border-primary-line bg-primary-soft text-primary hover:bg-primary-line/40 disabled:opacity-40 disabled:pointer-events-none transition-colors">Tandai selesai</button>
                  <div class="flex-1"></div>
                  <NuxtLink :to="`/track/${p.kode_pesanan}`" class="px-3 py-2 text-[12px] font-medium text-muted hover:text-ink transition-colors">Lihat tracking</NuxtLink>
                  <button v-if="isAdmin && p.status_bayar !== 'lunas'" @click="bayar(p)"
                    class="px-4 py-2 text-[12px] font-semibold rounded-lg bg-ink text-white hover:bg-[#1f2937] transition-colors">Tandai lunas</button>
                </div>
              </article>
            </div>
          </section>

          <!-- MENU (ADMIN ONLY) -->
          <section v-if="isAdmin && tab === 'menu'" class="grid grid-cols-1 xl:grid-cols-[400px_1fr] gap-6 items-start">
            <div class="bg-bg/50 border border-line rounded-md p-6">
              <div class="mb-5">
                <p class="text-[11px] font-semibold tracking-[0.12em] uppercase text-primary mb-2">Kelola menu</p>
                <h2 class="text-[20px] font-bold tracking-tight text-ink">{{ editingMenuId ? 'Ubah menu' : 'Tambah menu baru' }}</h2>
                <p class="text-[13px] text-muted mt-1.5">Lengkapi detail menu yang akan ditampilkan ke pelanggan.</p>
              </div>

              <form @submit.prevent="submitMenu" class="space-y-4">
                <div>
                  <label class="block text-[13px] font-medium text-ink mb-2">Nama menu</label>
                  <input v-model="menuForm.nama" required type="text" class="w-full px-4 py-3 text-[14px] bg-surface border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8" placeholder="Contoh: Nasi Goreng Spesial" />
                </div>
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <label class="block text-[13px] font-medium text-ink mb-2">Kategori</label>
                    <select
                      v-model="menuForm.kategori"
                      required
                      class="w-full px-4 py-3 text-[14px] bg-surface border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8 text-ink"
                    >
                      <option v-for="opt in kategoriOptions" :key="opt.value" :value="opt.value">
                        {{ opt.label }}
                      </option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-[13px] font-medium text-ink mb-2">Harga (Rp)</label>
                    <div class="relative">
                      <span class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-4 text-[14px] font-medium text-muted">
                        Rp
                      </span>
                      <input
                        v-model="hargaDisplay"
                        required
                        type="text"
                        inputmode="numeric"
                        class="w-full pl-11 pr-4 py-3 text-[14px] bg-surface border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8 tabular-nums"
                        placeholder="25.000"
                      />
                    </div>
                  </div>
                </div>
                <label class="flex items-center gap-3 text-[14px] text-ink py-1">
                  <input v-model="menuForm.tersedia" type="checkbox" class="h-4 w-4 rounded border-line-strong accent-primary" />
                  Tersedia untuk dipesan
                </label>

                <div class="flex items-center gap-3 pt-2">
                  <button type="submit" :disabled="menuLoading" class="px-5 py-3 bg-primary hover:bg-primary-hover disabled:bg-[#e5e7eb] disabled:text-[#9ca3af] text-white text-[13px] font-semibold rounded-sm transition-colors">
                    {{ menuLoading ? 'Menyimpan...' : (editingMenuId ? 'Simpan perubahan' : 'Tambah menu') }}
                  </button>
                  <button v-if="editingMenuId" type="button" @click="resetMenuForm" class="px-4 py-3 text-[13px] font-medium text-muted hover:text-ink rounded-sm hover:bg-surface transition-colors">Batal</button>
                </div>
              </form>

              <div class="mt-6 pt-5 border-t border-line">
                <button @click="generateDeskripsi" :disabled="aiLoading" class="inline-flex items-center gap-2 text-[13px] font-semibold text-primary hover:text-primary-hover disabled:opacity-50">
                  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="m12 3 1.9 4.8 4.8 1.9-4.8 1.9L12 16.4l-1.9-4.8-4.8-1.9 4.8-1.9L12 3Z"/></svg>
                  {{ aiLoading ? 'Menghasilkan deskripsi...' : 'Bantu tulis deskripsi dengan AI' }}
                </button>
                <p class="text-[12px] text-muted mt-2">Gunakan nama, kategori, dan harga yang sudah diisi.</p>
              </div>
            </div>

            <div class="bg-surface border border-line rounded-md overflow-hidden">
              <div class="px-5 py-4 border-b border-line flex items-center justify-between gap-3">
                <div>
                  <h2 class="text-[15px] font-bold text-ink">Daftar menu</h2>
                  <p class="text-[12px] text-muted mt-0.5">Menu yang tampil di halaman pelanggan.</p>
                </div>
                <span class="text-[12px] font-medium text-muted px-3 py-1.5 rounded-lg bg-bg-alt border border-line">{{ menus.length }} item</span>
              </div>
              <div v-if="menus.length === 0" class="py-14 text-center text-[13px] text-muted">Belum ada menu.</div>
              <ul v-else class="divide-y divide-line">
                <li v-for="m in menus" :key="m.id" class="px-5 py-4 flex items-start justify-between gap-4 hover:bg-bg/40 transition-colors">
                  <div class="min-w-0 flex items-start gap-4">
                    <div class="w-10 h-10 rounded-sm bg-bg-alt border border-line flex items-center justify-center text-[13px] font-bold text-muted shrink-0">
                      {{ (m.nama || '?').charAt(0).toUpperCase() }}
                    </div>
                    <div class="min-w-0">
                      <div class="flex items-center gap-2 mb-1 flex-wrap">
                        <p class="text-[14px] font-semibold text-ink">{{ m.nama }}</p>
                        <span v-if="!m.tersedia" class="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-[#f3f4f6] text-muted border border-line">Habis</span>
                      </div>
                      <p class="text-[12px] text-muted">
                        <span class="capitalize">{{ m.kategori }}</span>
                        <span class="mx-1.5 text-line-strong">·</span>
                        <span class="font-medium text-ink-soft">{{ m.harga_rupiah || formatRp(m.harga) }}</span>
                      </p>
                    </div>
                  </div>
                  <div class="flex items-center gap-2 shrink-0">
                    <button @click="editMenu(m)" class="px-3 py-2 text-[12px] font-medium text-muted hover:text-ink hover:bg-bg-alt rounded-lg transition-colors">Ubah</button>
                    <button @click="hapusMenu(m)" class="px-3 py-2 text-[12px] font-medium text-muted hover:text-danger hover:bg-danger-soft rounded-lg transition-colors">Hapus</button>
                  </div>
                </li>
              </ul>
            </div>
          </section>

          <!-- MEJA (ADMIN ONLY) -->
          <section v-if="isAdmin && tab === 'meja'" class="grid grid-cols-1 xl:grid-cols-[400px_1fr] gap-6 items-start">
            <div class="bg-bg/50 border border-line rounded-md p-6">
              <div class="mb-5">
                <p class="text-[11px] font-semibold tracking-[0.12em] uppercase text-primary mb-2">Kelola meja</p>
                <h2 class="text-[20px] font-bold tracking-tight text-ink">Tambah meja</h2>
                <p class="text-[13px] text-muted mt-1.5">Daftarkan nomor meja baru untuk pelanggan.</p>
              </div>
              <form @submit.prevent="tambahMeja" class="space-y-4">
                <div>
                  <label class="block text-[13px] font-medium text-ink mb-2">Nomor meja</label>
                  <input v-model="nomorMejaBaru" required type="text" class="w-full px-4 py-3 text-[14px] bg-surface border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8" placeholder="Contoh: A1" />
                </div>
                <button type="submit" :disabled="mejaLoading" class="px-5 py-3 bg-primary hover:bg-primary-hover disabled:bg-[#e5e7eb] disabled:text-[#9ca3af] text-white text-[13px] font-semibold rounded-sm transition-colors">
                  {{ mejaLoading ? 'Menyimpan...' : 'Tambah meja' }}
                </button>
              </form>
            </div>

            <div class="bg-surface border border-line rounded-md overflow-hidden">
              <div class="px-5 py-4 border-b border-line flex items-center justify-between gap-3">
                <div>
                  <h2 class="text-[15px] font-bold text-ink">Daftar meja</h2>
                  <p class="text-[12px] text-muted mt-0.5">Status meja yang terdaftar di sistem.</p>
                </div>
                <span class="text-[12px] font-medium text-muted px-3 py-1.5 rounded-lg bg-bg-alt border border-line">{{ mejaList.length }} meja</span>
              </div>
              <div v-if="mejaList.length === 0" class="py-14 text-center text-[13px] text-muted">Belum ada meja.</div>
              <div v-else class="grid grid-cols-2 md:grid-cols-3 gap-4 p-5">
                <div v-for="m in mejaList" :key="m.id" class="bg-bg/50 border border-line rounded-md p-5 hover:bg-surface transition-colors">
                  <div class="flex items-start justify-between gap-2 mb-5">
                    <div class="w-10 h-10 rounded-sm bg-surface border border-line flex items-center justify-center text-muted">
                      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.6"><path d="M4 7h16M7 7v10m10-10v10M9 17h6" stroke-linecap="round"/></svg>
                    </div>
                    <span :class="['inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[10px] font-semibold border', m.status === 'kosong' ? 'bg-primary-soft text-primary border-primary-line' : 'bg-amber-50 text-amber-700 border-amber-100']">
                      <span :class="['w-1.5 h-1.5 rounded-full', m.status === 'kosong' ? 'bg-primary' : 'bg-amber-400']"></span>
                      {{ m.status }}
                    </span>
                  </div>
                  <p class="text-[11px] font-medium uppercase tracking-wider text-muted mb-1">Meja</p>
                  <p class="text-2xl font-display font-semibold tracking-tight text-ink mb-4">{{ m.nomor_meja }}</p>
                  <button type="button" @click="lihatQrMeja(m)" class="inline-flex items-center gap-1.5 text-[12px] font-medium text-primary hover:text-primary-hover">
                    Lihat QR meja
                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M7 17 17 7M7 7h10v10"/></svg>
                  </button>
                </div>
              </div>
            </div>
          </section>

          <!-- STAF (ADMIN ONLY) -->
          <section v-if="isAdmin && tab === 'staf'" class="max-w-lg">
            <div class="bg-bg/50 border border-line rounded-md p-6">
              <div class="mb-5">
                <p class="text-[11px] font-semibold tracking-[0.12em] uppercase text-primary mb-2">Manajemen akses</p>
                <h2 class="text-[20px] font-bold tracking-tight text-ink">Daftarkan akun staf baru</h2>
                <p class="text-[13px] text-muted mt-1.5">Buat akun baru untuk tim kasir, dapur, atau admin tambahan.</p>
              </div>

              <form @submit.prevent="submitStaf" class="space-y-4">
                <div>
                  <label class="block text-[13px] font-medium text-ink mb-2">Nama lengkap</label>
                  <input v-model="stafForm.nama" required minlength="2" type="text" class="w-full px-4 py-3 text-[14px] bg-surface border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8" placeholder="Nama staf" />
                </div>
                <div>
                  <label class="block text-[13px] font-medium text-ink mb-2">Username</label>
                  <input v-model="stafForm.username" required minlength="3" type="text" class="w-full px-4 py-3 text-[14px] bg-surface border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8" placeholder="username_staf" />
                </div>
                <div>
                  <label class="block text-[13px] font-medium text-ink mb-2">Password (minimal 8 karakter)</label>
                  <input v-model="stafForm.password" required minlength="8" type="password" class="w-full px-4 py-3 text-[14px] bg-surface border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8" placeholder="Minimal 8 karakter" />
                </div>
                <div>
                  <label class="block text-[13px] font-medium text-ink mb-2">Peran</label>
                  <select v-model="stafForm.role" class="w-full px-4 py-3 text-[14px] bg-surface border border-line rounded-sm focus:outline-none focus:border-primary focus:ring-4 focus:ring-primary/8">
                    <option value="kasir">Kasir</option>
                    <option value="dapur">Dapur</option>
                    <option value="admin">Admin</option>
                  </select>
                </div>
                <button type="submit" :disabled="stafLoading" class="px-5 py-3 bg-primary hover:bg-primary-hover disabled:bg-[#e5e7eb] disabled:text-[#9ca3af] text-white text-[13px] font-semibold rounded-sm transition-colors">
                  {{ stafLoading ? 'Mendaftarkan...' : 'Buat akun staf' }}
                </button>
              </form>
            </div>
          </section>
        </div>
      </div>
    </main>

    <!-- MODAL QR MEJA -->
    <div v-if="qrModal.open" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 px-4" @click.self="tutupQrModal">
      <div class="w-full max-w-sm rounded-md border border-line bg-surface p-6 text-center shadow-xl">
        <p class="text-[11px] font-semibold uppercase tracking-[0.14em] text-primary">QR Code Meja</p>
        <h3 class="mt-1 font-display text-[24px] font-semibold text-ink">Meja {{ qrModal.nomorMeja }}</h3>
        <div class="my-5 flex min-h-55 items-center justify-center rounded-sm border border-line bg-white p-4">
          <p v-if="qrModal.loading" class="text-[13px] text-muted">Memuat QR code...</p>
          <img v-else-if="qrModal.blobUrl" :src="qrModal.blobUrl" :alt="`QR Meja ${qrModal.nomorMeja}`" class="h-52 w-52 object-contain" />
        </div>
        <div class="flex items-center justify-center gap-3">
          <a
            v-if="qrModal.blobUrl"
            :href="qrModal.blobUrl"
            :download="`QR-Meja-${qrModal.nomorMeja}.png`"
            class="rounded-sm bg-primary px-4 py-2.5 text-[12.5px] font-semibold text-white hover:bg-primary-hover"
          >
            Unduh PNG
          </a>
          <button type="button" @click="tutupQrModal" class="rounded-sm border border-line px-4 py-2.5 text-[12.5px] font-medium text-muted hover:text-ink">
            Tutup
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
