<script setup lang="ts">
import { useCart } from '~/composables/useCart'
import type { Menu } from '~/types/resto'

const props = defineProps<{
  menu: Menu & { gambar?: string }
}>()

const { tambahItem } = useCart()

const hargaFormat = computed(() =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(props.menu.harga)
)

const inisial = computed(() => (props.menu.nama || '?').trim().charAt(0).toUpperCase())
</script>

<template>
  <article class="group flex flex-col overflow-hidden rounded-md border border-line bg-surface transition-colors duration-200 hover:border-line-strong">
    <div class="relative aspect-[16/10] overflow-hidden bg-primary-soft">
      <img
        v-if="menu.gambar"
        :src="menu.gambar"
        :alt="menu.nama"
        loading="lazy"
        class="h-full w-full object-cover transition-transform duration-500 group-hover:scale-[1.03]"
      />
      <div v-else class="flex h-full w-full items-center justify-center font-display text-[42px] font-semibold text-primary/50">
        {{ inisial }}
      </div>
      <div class="absolute inset-x-0 top-0 flex items-start justify-between gap-2 p-3">
        <span class="rounded-sm bg-surface/95 px-2.5 py-1 text-[10px] font-semibold uppercase tracking-[0.1em] text-ink-soft backdrop-blur">
          {{ menu.kategori || 'Menu' }}
        </span>
        <span v-if="!menu.tersedia" class="rounded-sm bg-ink/85 px-2.5 py-1 text-[10px] font-semibold uppercase tracking-[0.1em] text-white">
          Habis
        </span>
      </div>
    </div>

    <div class="flex flex-1 flex-col p-4">
      <h3 class="font-display text-[18px] font-semibold leading-snug tracking-tight text-ink">{{ menu.nama }}</h3>
      <p class="mt-1.5 line-clamp-2 min-h-[38px] text-[12.5px] leading-relaxed text-muted">
        {{ menu.deskripsi || 'Disiapkan segar dari dapur kami dengan bahan pilihan.' }}
      </p>

      <div class="mt-auto flex items-end justify-between gap-3 pt-4">
        <div>
          <p class="text-[10px] uppercase tracking-[0.12em] text-subtle">Harga</p>
          <p class="mt-0.5 font-display text-[19px] font-semibold text-ink">{{ hargaFormat }}</p>
        </div>
        <button
          :disabled="!menu.tersedia"
          class="inline-flex h-10 items-center gap-2 rounded-sm border border-primary px-3.5 text-[11.5px] font-semibold uppercase tracking-[0.1em] text-primary transition-colors hover:bg-primary hover:text-white disabled:cursor-not-allowed disabled:border-line disabled:text-subtle disabled:hover:bg-transparent disabled:hover:text-subtle"
          @click="tambahItem(menu)"
        >
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" class="stroke-current" stroke-width="2" stroke-linecap="round">
            <path :d="menu.tersedia ? 'M12 5v14M5 12h14' : 'M5 12h14'" />
          </svg>
          {{ menu.tersedia ? 'Tambah' : 'Habis' }}
        </button>
      </div>
    </div>
  </article>
</template>
