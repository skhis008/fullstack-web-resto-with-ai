<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'
import type { Meja } from '~/types/resto'
import type { BrowserQRCodeReader } from '@zxing/browser'
import type { IScannerControls } from '@zxing/browser'

const router = useRouter()
const restoService = useRestoService()
const terbuka = useState<boolean>('qr_scan_open', () => false)

const videoRef = ref<HTMLVideoElement | null>(null)
const reader = ref<BrowserQRCodeReader | null>(null)
const controls = ref<IScannerControls | null>(null)
const memindai = ref(false)
const pesanError = ref('')
const status = ref('')
const memproses = ref(false)
const daftarMeja = ref<Meja[]>([])
const mejaManual = ref<number | null>(null)

let sudahTerbaca = false

const hentikan = () => {
  controls.value?.stop()
  controls.value = null
  memindai.value = false
}

const tutup = () => {
  hentikan()
  terbuka.value = false
}

const bukaMeja = (id: number, nomor: string | number) => {
  if (memproses.value) return
  memproses.value = true
  sudahTerbaca = true
  status.value = `Meja ${nomor} terdeteksi. Membuka menu...`
  hentikan()
  router.push(`/order?meja_id=${id}&nomor_meja=${encodeURIComponent(String(nomor))}`)
  setTimeout(() => {
    terbuka.value = false
    memproses.value = false
    sudahTerbaca = false
    status.value = ''
  }, 400)
}

const bacaTeks = (teks: string) => {
  const isi = teks.trim()
  if (!isi) return

  try {
    const url = new URL(isi)
    const id = url.searchParams.get('meja_id')
    const nomor = url.searchParams.get('nomor_meja')
    if (id && Number(id) > 0) {
      bukaMeja(Number(id), nomor || id)
      return
    }
  } catch {
    // bukan URL, lanjut ke pencocokan angka
  }

  const cocok = isi.match(/meja[_-]?id\s*[=:]\s*(\d+)/i) || isi.match(/^\s*(\d+)\s*$/)
  if (cocok && cocok[1]) {
    bukaMeja(Number(cocok[1]), cocok[1])
    return
  }

  pesanError.value = 'QR tidak dikenali. Pastikan Anda memindai QR meja SmartResto.'
}

const mulaiKamera = async () => {
  pesanError.value = ''
  status.value = ''
  sudahTerbaca = false
  if (!import.meta.client) return
  if (!navigator.mediaDevices?.getUserMedia) {
    pesanError.value = 'Perangkat ini tidak mendukung kamera. Gunakan unggah foto QR atau pilih meja manual.'
    return
  }

  hentikan()
  memindai.value = true
  await nextTick()

  try {
    const { BrowserQRCodeReader } = await import('@zxing/browser')
    const qrReader = new BrowserQRCodeReader(undefined, { delayBetweenScanAttempts: 180 })
    reader.value = qrReader

    const video = videoRef.value
    if (!video) return

    controls.value = await qrReader.decodeFromVideoDevice(undefined, video, (result) => {
      if (result && !sudahTerbaca) {
        const teks = result.getText()
        if (teks) bacaTeks(teks)
      }
    })
  } catch (e: any) {
    memindai.value = false
    const nama = String(e?.name || '')
    if (nama === 'NotAllowedError') {
      pesanError.value = 'Izin kamera ditolak. Aktifkan izin kamera di browser, lalu coba lagi.'
    } else if (nama === 'NotFoundError' || nama === 'OverconstrainedError') {
      pesanError.value = 'Kamera tidak ditemukan. Gunakan unggah foto QR atau pilih meja manual.'
    } else if (nama === 'NotReadableError') {
      pesanError.value = 'Kamera sedang dipakai aplikasi lain. Tutup aplikasi tersebut lalu coba lagi.'
    } else {
      pesanError.value = 'Kamera tidak dapat dijalankan. Gunakan unggah foto QR atau pilih meja manual.'
    }
  }
}

const unggahQr = async (event: Event) => {
  const inputEl = event.target as HTMLInputElement
  const file = inputEl.files?.[0]
  if (!file) return
  pesanError.value = ''
  status.value = 'Membaca gambar QR...'
  hentikan()

  try {
    const { BrowserQRCodeReader } = await import('@zxing/browser')
    const qrReader = new BrowserQRCodeReader()
    const url = URL.createObjectURL(file)
    try {
      const result = await qrReader.decodeFromImageUrl(url)
      status.value = ''
      bacaTeks(result.getText())
    } finally {
      URL.revokeObjectURL(url)
    }
  } catch {
    status.value = ''
    pesanError.value = 'QR pada gambar tidak terbaca. Coba foto yang lebih jelas.'
  } finally {
    inputEl.value = ''
  }
}

const muatMeja = async () => {
  try {
    const res = await restoService.getMeja()
    daftarMeja.value = res.data || []
  } catch {
    daftarMeja.value = []
  }
}

const pilihManual = () => {
  const meja = daftarMeja.value.find((m) => m.id === mejaManual.value)
  if (!meja) return
  bukaMeja(meja.id, meja.nomor_meja)
}

watch(terbuka, async (v) => {
  if (v) {
    pesanError.value = ''
    status.value = ''
    mejaManual.value = null
    memproses.value = false
    sudahTerbaca = false
    void muatMeja()
    await nextTick()
    void mulaiKamera()
  } else {
    hentikan()
  }
})

onBeforeUnmount(() => {
  hentikan()
})
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div v-if="terbuka" class="fixed inset-0 z-[60] flex items-end justify-center sm:items-center">
        <div class="absolute inset-0 bg-ink/70 backdrop-blur-sm" @click="tutup"></div>

        <div class="relative m-0 w-full max-w-md overflow-hidden rounded-t-md border border-line bg-surface shadow-2xl sm:m-4 sm:rounded-md">
          <header class="flex items-start justify-between gap-3 border-b border-line px-5 py-4">
            <div>
              <p class="text-[10px] font-semibold uppercase tracking-[0.18em] text-warm">Scan QR Meja</p>
              <h2 class="mt-1 font-display text-[20px] font-semibold leading-tight text-ink">Pindai QR di meja Anda</h2>
              <p class="mt-1 text-[12px] text-muted">Arahkan kamera ke QR code yang tertera di meja.</p>
            </div>
            <button
              @click="tutup"
              class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-muted transition-colors hover:bg-bg-alt hover:text-ink"
              aria-label="Tutup pemindai"
            >
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18"/></svg>
            </button>
          </header>

          <div class="px-5 py-5">
            <div class="relative overflow-hidden rounded-xl border border-line bg-ink">
              <video ref="videoRef" class="aspect-[4/3] w-full object-cover" muted playsinline></video>

              <div class="pointer-events-none absolute inset-0 flex items-center justify-center">
                <div class="relative h-40 w-40">
                  <span class="absolute left-0 top-0 h-7 w-7 rounded-tl-md border-l-2 border-t-2 border-white/90"></span>
                  <span class="absolute right-0 top-0 h-7 w-7 rounded-tr-md border-r-2 border-t-2 border-white/90"></span>
                  <span class="absolute bottom-0 left-0 h-7 w-7 rounded-bl-md border-b-2 border-l-2 border-white/90"></span>
                  <span class="absolute bottom-0 right-0 h-7 w-7 rounded-br-md border-b-2 border-r-2 border-white/90"></span>
                  <span class="absolute left-1/2 top-1/2 h-px w-32 -translate-x-1/2 -translate-y-1/2 bg-white/40"></span>
                </div>
              </div>

              <div v-if="!memindai" class="absolute inset-0 flex items-center justify-center bg-ink/60">
                <button
                  @click="mulaiKamera"
                  class="inline-flex items-center gap-2 rounded-md bg-bg px-4 py-2.5 text-[13px] font-semibold text-ink transition-colors hover:bg-white"
                >
                  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8V5a1 1 0 0 1 1-1h3M20 8V5a1 1 0 0 0-1-1h-3M4 16v3a1 1 0 0 0 1 1h3M20 16v3a1 1 0 0 1-1 1h-3"/><path d="M7 12h10"/></svg>
                  Aktifkan kamera
                </button>
              </div>
            </div>

            <p v-if="status" class="mt-3 rounded-lg border border-primary-line/70 bg-primary-soft px-3.5 py-2.5 text-[12px] text-primary">{{ status }}</p>
            <p v-if="pesanError" class="mt-3 rounded-lg border border-red-100 bg-danger-soft px-3.5 py-2.5 text-[12px] text-danger">{{ pesanError }}</p>

            <div class="mt-4 flex items-center gap-3">
              <span class="h-px flex-1 bg-line"></span>
              <span class="text-[10px] font-semibold uppercase tracking-[0.16em] text-subtle">atau</span>
              <span class="h-px flex-1 bg-line"></span>
            </div>

            <label class="mt-4 flex w-full cursor-pointer items-center justify-center gap-2 rounded-md border border-line bg-bg px-4 py-3 text-[13px] font-semibold text-ink-soft transition-colors hover:border-line-strong hover:text-ink">
              <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 16V4M8 8l4-4 4 4"/><path d="M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3"/></svg>
              Unggah foto QR
              <input type="file" accept="image/*" class="hidden" @change="unggahQr" />
            </label>

            <div v-if="daftarMeja.length" class="mt-4">
              <label class="mb-1.5 block text-[11px] font-semibold uppercase tracking-[0.14em] text-muted">Pilih meja manual</label>
              <div class="flex gap-2">
                <select
                  v-model.number="mejaManual"
                  class="min-w-0 flex-1 rounded-md border border-line bg-bg px-3 py-2.5 text-[13px] text-ink focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/10"
                >
                  <option :value="null" disabled>Pilih nomor meja</option>
                  <option v-for="m in daftarMeja" :key="m.id" :value="m.id">Meja {{ m.nomor_meja }}</option>
                </select>
                <button
                  @click="pilihManual"
                  :disabled="!mejaManual"
                  class="rounded-md bg-primary px-4 py-2.5 text-[13px] font-semibold text-white transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:bg-line-strong"
                >
                  Buka
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
