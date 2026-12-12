<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'

const props = defineProps<{
  mejaId: number
  nomorMeja: string
}>()

const router = useRouter()
const restoService = useRestoService()
const { items, upsell, totalHarga, tambahItem, kurangItem, kosongkanKeranjang } = useCart()

const namaPelanggan = ref('')
const loading = ref(false)
const errorMsg = ref('')

const formatRp = (n: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n)

const kirimPesanan = async () => {
  errorMsg.value = ''
  if (!namaPelanggan.value.trim()) {
    errorMsg.value = 'Nama pemesan perlu diisi.'
    return
  }
  if (items.value.length === 0) {
    errorMsg.value = 'Keranjang masih kosong.'
    return
  }

  loading.value = true
  try {
    const res = await restoService.buatPesanan({
      meja_id: props.mejaId,
      tipe_pesanan: 'dine_in',
      nama_pelanggan: namaPelanggan.value.trim(),
      items: items.value.map((i) => ({
        menu_id: i.menu.id,
        jumlah: i.jumlah,
      })),
    })
    const kode = res.data.kode_pesanan
    kosongkanKeranjang()
    namaPelanggan.value = ''
    router.push(`/track/${kode}`)
  } catch (e: any) {
    errorMsg.value = e?.data?.pesan || 'Gagal mengirim pesanan. Coba lagi.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <aside id="keranjang" class="scroll-mt-24 rounded-md border border-line bg-surface p-5 sm:p-6 lg:sticky lg:top-24">
    <div class="mb-5 flex items-start justify-between gap-4 border-b border-line pb-5">
      <div>
        <p class="text-[10px] font-semibold uppercase tracking-[0.18em] text-muted">Pesanan Anda</p>
        <h2 class="mt-1.5 font-display text-[24px] font-semibold leading-none tracking-tight text-ink">Meja {{ nomorMeja }}</h2>
      </div>
      <span
        v-if="items.length > 0"
        class="inline-flex h-8 min-w-[32px] items-center justify-center rounded-sm border border-line bg-bg px-2 text-[12px] font-semibold tabular-nums text-ink"
      >
        {{ items.length }}
      </span>
    </div>

    <div class="mb-5">
      <label for="nama-pemesan" class="mb-2 block text-[11px] font-semibold uppercase tracking-[0.12em] text-muted">Nama pemesan</label>
      <input
        id="nama-pemesan"
        v-model="namaPelanggan"
        type="text"
        placeholder="Masukkan nama Anda"
        class="w-full rounded-sm border border-line bg-bg px-4 py-3 text-[14px] text-ink transition placeholder:text-subtle focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/8"
      />
    </div>

    <div v-if="items.length === 0" class="mb-5 rounded-sm border border-dashed border-line-strong bg-bg/60 px-4 py-10 text-center">
      <div class="mx-auto mb-3 flex h-11 w-11 items-center justify-center rounded-sm border border-line bg-surface text-subtle">
        <svg width="19" height="19" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.6">
          <path d="M6 8h14l-1.2 9.2a1 1 0 0 1-1 .8H9.2a1 1 0 0 1-1-.8L6.8 4.8A1 1 0 0 0 5.8 4H3" stroke-linecap="round" />
          <circle cx="9.5" cy="19" r="1" />
          <circle cx="16.5" cy="19" r="1" />
        </svg>
      </div>
      <p class="text-[13.5px] font-medium text-ink">Keranjang masih kosong</p>
      <p class="mt-1 text-[12px] text-muted">Pilih menu untuk mulai memesan.</p>
    </div>

    <div v-else class="mb-5">
      <ul class="divide-y divide-line">
        <li v-for="item in items" :key="item.menu.id" class="flex items-start justify-between gap-3 py-4">
          <div class="min-w-0">
            <p class="text-[10px] font-semibold uppercase tracking-[0.1em] text-warm">{{ item.menu.kategori || 'Menu' }}</p>
            <p class="mt-0.5 text-[13.5px] font-semibold leading-snug text-ink">{{ item.menu.nama }}</p>
            <p class="mt-1 text-[11.5px] text-muted">{{ formatRp(item.menu.harga) }} / porsi</p>
            <p class="mt-1.5 text-[13px] font-semibold text-ink">{{ formatRp(item.menu.harga * item.jumlah) }}</p>
          </div>
          <div class="flex shrink-0 items-center gap-1 rounded-sm border border-line bg-bg p-1">
            <button
              class="flex h-7 w-7 items-center justify-center rounded-sm text-muted transition-colors hover:bg-surface hover:text-ink"
              aria-label="Kurangi jumlah"
              @click="kurangItem(item.menu.id)"
            >
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M5 12h14" /></svg>
            </button>
            <span class="w-5 text-center text-[12.5px] font-semibold tabular-nums text-ink">{{ item.jumlah }}</span>
            <button
              class="flex h-7 w-7 items-center justify-center rounded-sm text-ink transition-colors hover:bg-surface"
              aria-label="Tambah jumlah"
              @click="tambahItem(item.menu)"
            >
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M12 5v14M5 12h14" /></svg>
            </button>
          </div>
        </li>
      </ul>
    </div>

    <div v-if="upsell?.menu_tambahan && items.length > 0" class="mb-5 rounded-sm border border-warm/20 bg-warm-soft p-4">
      <div class="mb-2 flex items-center gap-2">
        <span class="flex h-5 w-5 items-center justify-center rounded-full bg-warm/15 text-warm">
          <svg width="11" height="11" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8">
            <path d="m12 3 2.5 5 5.5.8-4 3.9.9 5.6-4.9-2.6L7.1 18.3 8 12.7 4 8.8 9.5 8 12 3Z" />
          </svg>
        </span>
        <p class="text-[10px] font-semibold uppercase tracking-[0.14em] text-warm">Saran pelengkap</p>
      </div>
      <p class="mb-3 text-[12.5px] leading-relaxed text-ink-soft">{{ upsell.pesan_penawaran }}</p>
      <div class="flex items-center justify-between gap-3 border-t border-warm/15 pt-3">
        <div class="min-w-0">
          <p class="text-[12.5px] font-semibold text-ink">{{ upsell.menu_tambahan.nama_menu }}</p>
          <p class="mt-0.5 text-[11.5px] text-muted">{{ formatRp(upsell.menu_tambahan.harga) }}</p>
        </div>
        <button
          class="shrink-0 rounded-sm border border-warm/30 bg-surface px-3 py-2 text-[11.5px] font-semibold text-warm transition-colors hover:bg-bg"
          @click="tambahItem({ id: upsell.menu_tambahan!.menu_id, nama: upsell.menu_tambahan!.nama_menu, harga: upsell.menu_tambahan!.harga, kategori: 'Pelengkap', deskripsi: upsell.menu_tambahan!.alasan_rekomendasi, tersedia: true })"
        >
          + Tambah
        </button>
      </div>
    </div>

    <div class="space-y-4 border-t border-line pt-5">
      <div class="flex items-baseline justify-between">
        <span class="text-[12px] uppercase tracking-[0.12em] text-muted">Total</span>
        <span class="font-display text-[26px] font-semibold tracking-tight text-ink">{{ formatRp(totalHarga) }}</span>
      </div>

      <p v-if="errorMsg" class="rounded-sm border border-danger/20 bg-danger-soft px-3.5 py-3 text-[12.5px] text-danger">{{ errorMsg }}</p>

      <button
        :disabled="loading || items.length === 0"
        class="w-full rounded-sm bg-primary py-3.5 text-[12px] font-semibold uppercase tracking-[0.14em] text-white transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:bg-line disabled:text-subtle"
        @click="kirimPesanan"
      >
        {{ loading ? 'Memproses pesanan' : 'Kirim ke dapur' }}
      </button>
      <p class="text-center text-[11px] leading-relaxed text-muted">Pesanan akan langsung diteruskan ke dapur.</p>
    </div>
  </aside>
</template>
