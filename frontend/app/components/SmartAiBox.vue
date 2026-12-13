<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'
import type { ResponAi } from '~/types/resto'
import { deteksiJenisMenu, saringRekomendasi } from '~/utils/intent'

const restoService = useRestoService()
const { tambahItem } = useCart()

const preferensi = ref('')
const loading = ref(false)
const hasil = ref<ResponAi | null>(null)
const errorMsg = ref('')

const saranCepat = ['Makanan pedas', 'Minuman segar', 'Menu vegetarian', 'Di bawah 30 ribu']

const cariRekomendasi = async (qInput?: string) => {
  const q = (qInput ?? preferensi.value).trim()
  if (q.length < 3) return
  preferensi.value = q
  loading.value = true
  errorMsg.value = ''
  hasil.value = null

  try {
    const res = await restoService.rekomendasiAI(q)
    const rekomendasi = saringRekomendasi(res.data.rekomendasi ?? [], q)
    const sapaan = res.data.sapaan_ai?.trim() ?? ''

    if (!rekomendasi.length && !sapaan) {
      const jenis = deteksiJenisMenu(q)
      errorMsg.value = `Belum ada ${jenis === 'minuman' ? 'minuman' : 'makanan'} yang cocok dengan permintaan Anda. Coba kata kunci lain.`
      return
    }

    hasil.value = {
      ...res.data,
      sapaan_ai: sapaan,
      rekomendasi,
      total_estimasi: rekomendasi.reduce((total, item) => total + item.harga, 0),
    }
  } catch (e: any) {
    errorMsg.value = e?.data?.pesan || 'Asisten sedang tidak tersedia. Coba sesaat lagi.'
  } finally {
    loading.value = false
  }
}

const formatRp = (n: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n)
</script>

<template>
  <section class="relative overflow-hidden rounded-md bg-primary text-white">
    <div class="relative p-6 sm:p-8">
      <div class="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <div class="mb-3 flex items-center gap-2.5">
            <span class="text-[11px] font-semibold uppercase tracking-[0.18em] text-gold">Asisten menu</span>
            <span class="rounded-sm border border-white/15 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-[0.14em] text-white/70">AI</span>
          </div>
          <h2 class="font-display text-[26px] font-semibold leading-tight tracking-tight sm:text-[30px]">
            Ceritakan selera Anda.
          </h2>
          <p class="mt-2 max-w-xl text-[13.5px] leading-relaxed text-white/60">
            Tulis makanan atau minuman yang Anda inginkan, atau tanyakan seputar aplikasi SmartResto AI.
          </p>
        </div>
        <p class="hidden text-right text-[11px] uppercase tracking-[0.16em] text-white/35 sm:block">Dipandu AI</p>
      </div>

      <form class="mt-6 flex flex-col gap-2.5 sm:flex-row" @submit.prevent="cariRekomendasi()">
        <label class="relative flex-1">
          <span class="sr-only">Preferensi menu atau pertanyaan</span>
          <span class="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-subtle">
            <svg width="17" height="17" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.7">
              <circle cx="11" cy="11" r="6.5" />
              <path d="m16 16 4.2 4.2" stroke-linecap="round" />
            </svg>
          </span>
          <input
            v-model="preferensi"
            type="text"
            placeholder="Mis. nasi goreng pedas, kopi dingin, atau siapa pembuat web ini"
            class="w-full rounded-sm border border-white/10 bg-surface py-3.5 pl-11 pr-4 text-[14px] text-ink placeholder:text-subtle focus:border-gold focus:outline-none focus:ring-4 focus:ring-gold/15"
          />
        </label>
        <button
          type="submit"
          :disabled="loading || preferensi.trim().length < 3"
          class="shrink-0 rounded-sm bg-gold px-6 py-3.5 text-[13px] font-semibold uppercase tracking-[0.1em] text-ink transition-colors hover:bg-[#c19a65] disabled:cursor-not-allowed disabled:bg-white/15 disabled:text-white/40"
        >
          {{ loading ? 'Mencari' : 'Tanya AI' }}
        </button>
      </form>

      <div class="mt-3.5 flex flex-wrap items-center gap-2">
        <span class="mr-1 text-[11px] uppercase tracking-[0.12em] text-white/35">Coba</span>
        <button
          v-for="s in saranCepat"
          :key="s"
          class="rounded-sm border border-white/15 px-3 py-1.5 text-[11.5px] text-white/65 transition-colors hover:border-gold/60 hover:text-white"
          @click="cariRekomendasi(s)"
        >
          {{ s }}
        </button>
      </div>

      <p v-if="errorMsg" class="mt-5 rounded-sm border border-gold/25 bg-gold/10 px-4 py-3 text-[13px] text-[#f2dfc2]">
        {{ errorMsg }}
      </p>

      <div v-if="hasil" class="mt-7 border-t border-white/10 pt-6">
        <div class="flex items-start gap-3">
          <span class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-gold/40 text-gold">
            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="1.9" stroke-linejoin="round">
              <path d="m12 3 2.5 5 5.5.8-4 3.9.9 5.6-4.9-2.6L7.1 18.3 8 12.7 4 8.8 9.5 8 12 3Z" />
            </svg>
          </span>
          <p class="text-[13.5px] leading-relaxed text-white/85">{{ hasil.sapaan_ai }}</p>
        </div>

        <template v-if="hasil.rekomendasi.length > 0">
          <div class="mt-5 grid gap-3 sm:grid-cols-2">
            <article
              v-for="rec in hasil.rekomendasi"
              :key="rec.menu_id"
              class="flex flex-col justify-between rounded-sm border border-white/10 bg-surface p-4 text-ink"
            >
              <div>
                <div class="mb-2 flex items-center justify-between gap-3">
                  <span class="text-[10px] font-semibold uppercase tracking-[0.14em] text-warm">{{ rec.kategori || 'Rekomendasi' }}</span>
                  <span class="text-[12.5px] font-semibold text-ink">{{ formatRp(rec.harga) }}</span>
                </div>
                <p class="font-display text-[17px] font-semibold leading-snug text-ink">{{ rec.nama_menu }}</p>
                <p class="mt-1.5 text-[12px] leading-relaxed text-muted">{{ rec.alasan_rekomendasi }}</p>
              </div>
              <button
                class="mt-4 inline-flex items-center gap-1.5 self-start text-[11.5px] font-semibold uppercase tracking-[0.1em] text-warm transition-colors hover:text-ink"
                @click="tambahItem({ id: rec.menu_id, nama: rec.nama_menu, harga: rec.harga, kategori: rec.kategori || 'Rekomendasi', deskripsi: rec.alasan_rekomendasi, tersedia: true })"
              >
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round">
                  <path d="M12 5v14M5 12h14" />
                </svg>
                Tambah
              </button>
            </article>
          </div>

          <p class="mt-4 text-[11.5px] uppercase tracking-[0.12em] text-white/35">
            Estimasi total <span class="ml-1 text-[13px] font-semibold normal-case tracking-normal text-white">{{ formatRp(hasil.total_estimasi) }}</span>
          </p>
        </template>
      </div>
    </div>
  </section>
</template>
