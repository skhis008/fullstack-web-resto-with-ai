<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'
import type { Pesanan } from '~/types/resto'

const route = useRoute()
const resto = useRestoService()
const kode = computed(() => String(route.params.kode || ''))

const pesanan = ref<Pesanan | null>(null)
const loading = ref(true)
const errorMsg = ref('')

const load = async () => {
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await resto.trackPesanan(kode.value)
    pesanan.value = res.data
  } catch (e: any) {
    errorMsg.value = e?.data?.pesan || 'Pesanan tidak ditemukan.'
    pesanan.value = null
  } finally {
    loading.value = false
  }
}

onMounted(load)

const formatRp = (n: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n || 0)

const formatTime = (iso?: string) => {
  if (!iso) return '-'
  try { return new Date(iso).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' }) } catch { return iso }
}

const steps = ['pending', 'dimasak', 'selesai'] as const
const stepLabel: Record<string, string> = { pending: 'Pesanan diterima', dimasak: 'Sedang dimasak', selesai: 'Siap disajikan' }
const stepDesc: Record<string, string> = { pending: 'Pesanan Anda sudah masuk ke sistem.', dimasak: 'Dapur sedang menyiapkan hidangan Anda.', selesai: 'Pesanan Anda sudah selesai.' }
const takeaway = computed(() => pesanan.value?.tipe_pesanan === 'takeaway')
const lokasi = computed(() => {
  if (!pesanan.value) return ''
  return takeaway.value ? 'Takeaway' : `Meja ${pesanan.value.meja?.nomor_meja || pesanan.value.meja_id}`
})
const labelLangkah = (s: string) => s === 'selesai' && takeaway.value ? 'Siap diambil' : stepLabel[s]
const descLangkah = (s: string) => s === 'selesai' && takeaway.value ? 'Pesanan Anda siap diambil di kasir.' : stepDesc[s]
const stepIndex = computed(() => {
  const s = pesanan.value?.status_pesanan || 'pending'
  const idx = steps.indexOf(s as any)
  return idx === -1 ? 0 : idx
})
</script>

<template>
  <div class="min-h-screen bg-bg">
    <header class="border-b border-line bg-bg/90 backdrop-blur-md">
      <div class="mx-auto flex h-[72px] max-w-5xl items-center justify-between px-5 sm:px-8">
        <NuxtLink to="/" class="flex items-center gap-3">
          <span class="flex h-9 w-9 items-center justify-center rounded-sm bg-primary font-display text-[18px] font-semibold text-white">S</span>
          <span class="font-display text-[19px] font-semibold tracking-tight text-ink">SmartResto</span>
        </NuxtLink>
        <NuxtLink to="/" class="text-[12.5px] font-medium text-muted transition-colors hover:text-ink">Kembali ke beranda</NuxtLink>
      </div>
    </header>

    <main class="mx-auto max-w-5xl px-5 py-10 sm:px-8 md:py-14">
      <div class="mb-8 flex flex-col justify-between gap-5 sm:flex-row sm:items-end">
        <div>
          <div class="mb-3 flex items-center gap-3">
            <span class="h-px w-7 bg-warm"></span>
            <p class="text-[11px] font-semibold uppercase tracking-[0.18em] text-warm">Lacak pesanan</p>
          </div>
          <h1 class="mb-2 font-display text-[34px] font-semibold leading-tight tracking-tight text-ink md:text-[42px]">Status pesanan Anda</h1>
          <p class="text-[13px] text-muted">Kode pesanan: <span class="rounded-sm border border-line bg-surface px-2 py-1 font-mono font-medium text-ink">{{ kode }}</span></p>
        </div>
        <button class="inline-flex items-center gap-2 self-start rounded-sm border border-line bg-surface px-4 py-2.5 text-[11.5px] font-semibold uppercase tracking-[0.1em] text-ink-soft transition-colors hover:bg-bg-alt" @click="load">
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.8" stroke-linecap="round"><path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/></svg>
          Perbarui
        </button>
      </div>

      <div v-if="loading" class="space-y-4">
        <div class="h-56 rounded-md bg-surface border border-line animate-pulse"></div>
        <div class="h-64 rounded-md bg-surface border border-line animate-pulse"></div>
      </div>

      <div v-else-if="errorMsg" class="py-14 px-6 border border-line rounded-md bg-surface text-center max-w-xl">
        <div class="w-14 h-14 mx-auto mb-4 rounded-md bg-danger-soft border border-red-100 flex items-center justify-center text-danger">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7" stroke-linecap="round"><circle cx="12" cy="12" r="8"/><path d="M12 8v5l3 2"/></svg>
        </div>
        <p class="mb-2 font-display text-[20px] font-semibold text-ink">Pesanan tidak ditemukan</p>
        <p class="text-[14px] text-muted mb-6 leading-relaxed">{{ errorMsg }}</p>
        <NuxtLink to="/" class="inline-flex px-5 py-3 bg-primary text-white text-[14px] font-semibold rounded-sm hover:bg-primary-hover transition-colors">
          Kembali ke beranda
        </NuxtLink>
      </div>

      <div v-else-if="pesanan" class="grid lg:grid-cols-[1fr_360px] gap-6 items-start">
        <div class="space-y-6">
          <div class="bg-surface border border-line rounded-md p-6 sm:p-7 shadow-[0_1px_2px_rgba(17,24,39,0.03)]">
            <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 mb-8 pb-6 border-b border-line">
              <div>
                <p class="text-[12px] text-muted mb-1">Nama pemesan</p>
                <p class="font-display text-[22px] font-semibold tracking-tight text-ink">{{ pesanan.nama_pelanggan }}</p>
                <p class="text-[13px] text-muted mt-2 flex flex-wrap items-center gap-x-3 gap-y-1">
                  <span>{{ lokasi }}</span>
                  <span class="text-line-strong">•</span>
                  <span>{{ formatTime(pesanan.created_at) }}</span>
                </p>
              </div>
              <span class="inline-flex items-center gap-2 px-3.5 py-2 text-[12px] font-semibold rounded-full border self-start"
                :class="pesanan.status_bayar === 'lunas' ? 'bg-primary-soft text-primary border-primary-line' : 'bg-amber-50 text-amber-700 border-amber-100'">
                <span :class="['w-1.5 h-1.5 rounded-full', pesanan.status_bayar === 'lunas' ? 'bg-primary' : 'bg-amber-400']"></span>
                {{ pesanan.status_bayar === 'lunas' ? 'Pembayaran lunas' : 'Belum dibayar' }}
              </span>
            </div>

            <div class="space-y-0">
              <div v-for="(s, i) in steps" :key="s" class="flex gap-4">
                <div class="flex flex-col items-center">
                  <div
                    :class="[
                      'w-10 h-10 rounded-full flex items-center justify-center text-[13px] font-bold border-2 shrink-0',
                      i < stepIndex ? 'bg-primary border-primary text-white' : (i === stepIndex ? 'bg-primary-soft border-primary text-primary' : 'bg-bg border-line text-subtle')
                    ]"
                  >
                    <svg v-if="i < stepIndex" width="16" height="16" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 4 4 10-10"/></svg>
                    <span v-else>{{ i + 1 }}</span>
                  </div>
                  <div v-if="i < steps.length - 1" class="w-px flex-1 min-h-[28px] my-1" :class="i < stepIndex ? 'bg-primary' : 'bg-line'"></div>
                </div>
                <div class="pb-7 pt-1.5" :class="{ 'pb-0': i === steps.length - 1 }">
                  <div class="flex items-center gap-3 mb-1">
                    <p :class="['text-[15px] font-semibold', i <= stepIndex ? 'text-ink' : 'text-subtle']">{{ labelLangkah(s) }}</p>
                    <span v-if="i === stepIndex" class="px-2 py-0.5 rounded-full bg-primary-soft text-primary text-[10px] font-semibold border border-primary-line/60">Saat ini</span>
                  </div>
                  <p class="text-[13px] text-muted leading-relaxed">{{ descLangkah(s) }}</p>
                </div>
              </div>
            </div>
          </div>

          <p class="text-[12px] text-muted text-center">Halaman ini bisa diperbarui untuk melihat status terbaru dari dapur.</p>
        </div>

        <div class="rounded-md border border-line bg-surface p-6 shadow-[0_1px_2px_rgba(17,24,39,0.03)] lg:sticky lg:top-24">
          <div class="mb-5 flex items-center justify-between gap-3 border-b border-line pb-5">
            <h2 class="font-display text-[20px] font-semibold text-ink">Rincian pesanan</h2>
            <span class="text-[11.5px] uppercase tracking-[0.1em] text-muted">{{ (pesanan.items || []).length }} item</span>
          </div>
          <ul class="divide-y divide-line">
            <li v-for="it in (pesanan.items || [])" :key="it.id" class="py-3.5 flex items-start justify-between gap-4">
              <div class="min-w-0">
                <p class="text-[14px] text-ink font-medium leading-snug">
                  <span class="inline-flex items-center justify-center min-w-[20px] text-primary font-semibold mr-1">{{ it.jumlah }}×</span>
                  {{ it.menu?.nama || 'Menu #'+it.menu_id }}
                </p>
                <p class="text-[12px] text-muted mt-1 ml-7">{{ formatRp(it.harga_satuan) }}</p>
              </div>
              <p class="text-[14px] text-ink font-medium tabular-nums">{{ formatRp(it.subtotal) }}</p>
            </li>
          </ul>
          <div class="mt-5 pt-5 border-t border-line space-y-3">
            <div class="flex items-baseline justify-between">
              <span class="text-[14px] text-muted">Total</span>
              <span class="text-[22px] font-display font-semibold tracking-tight text-ink">{{ formatRp(pesanan.total_harga) }}</span>
            </div>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
