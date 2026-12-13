<script setup lang="ts">
import { useRestoService } from '~/services/resto.service'

const router = useRouter()
const resto = useRestoService()
const { setAuth, hydrate, isLoggedIn, user } = useAuth()

const loading = ref(false)
const errorMsg = ref('')

const form = reactive({
  username: '',
  password: '',
})

const tujuan = (role?: string) => (role === 'kasir' ? '/kasir' : '/staff')

onMounted(() => {
  hydrate()
  if (isLoggedIn.value) router.replace(tujuan(user.value?.role))
})

const submit = async () => {
  errorMsg.value = ''
  loading.value = true
  try {
    const res = await resto.login({
      username: form.username.trim(),
      password: form.password,
    })
    setAuth(res.token, res.user)
    router.push(tujuan(res.user.role))
  } catch (e: any) {
    errorMsg.value = e?.message || e?.data?.pesan || 'Username atau password salah.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen flex-col bg-bg">
    <header class="border-b border-line bg-bg/90 backdrop-blur-md">
      <div class="mx-auto flex h-[72px] max-w-7xl items-center justify-between px-5 sm:px-8">
        <NuxtLink to="/" class="flex items-center gap-3">
          <span class="flex h-9 w-9 items-center justify-center rounded-sm bg-primary font-display text-[18px] font-semibold text-white">S</span>
          <span class="font-display text-[19px] font-semibold tracking-tight text-ink">SmartResto</span>
        </NuxtLink>
        <NuxtLink to="/" class="text-[12.5px] font-medium text-muted transition-colors hover:text-ink">Kembali ke beranda</NuxtLink>
      </div>
    </header>

    <main class="grid flex-1 lg:grid-cols-[1.05fr_1fr]">
      <section class="relative hidden overflow-hidden bg-primary px-12 py-14 text-white lg:flex lg:flex-col lg:justify-between xl:px-16">
        <div class="relative max-w-md">
          <div class="mb-5 flex items-center gap-3">
            <span class="h-px w-8 bg-gold"></span>
            <p class="text-[11px] font-semibold uppercase tracking-[0.2em] text-gold">Ruang kerja staf</p>
          </div>
          <h2 class="font-display text-[40px] font-semibold leading-[1.08] tracking-tight xl:text-[46px]">
            Satu dashboard untuk seluruh operasional.
          </h2>
          <p class="mt-5 text-[14px] leading-relaxed text-white/55">
            Pantau pesanan masuk, kelola menu, dan pastikan setiap meja terlayani dengan rapi.
          </p>

          <ul class="mt-9 space-y-5">
            <li class="flex items-start gap-4">
              <span class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full border border-gold/40 text-[11px] font-semibold text-gold">01</span>
              <div>
                <p class="text-[13.5px] font-semibold text-white/90">Pesanan real-time</p>
                <p class="mt-1 text-[12px] leading-relaxed text-white/45">Status dapur dan pembayaran terlihat dalam satu layar.</p>
              </div>
            </li>
            <li class="flex items-start gap-4">
              <span class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full border border-gold/40 text-[11px] font-semibold text-gold">02</span>
              <div>
                <p class="text-[13.5px] font-semibold text-white/90">Menu terkendali</p>
                <p class="mt-1 text-[12px] leading-relaxed text-white/45">Ubah ketersediaan dan harga tanpa meninggalkan dashboard.</p>
              </div>
            </li>
            <li class="flex items-start gap-4">
              <span class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full border border-gold/40 text-[11px] font-semibold text-gold">03</span>
              <div>
                <p class="text-[13.5px] font-semibold text-white/90">Meja terpantau</p>
                <p class="mt-1 text-[12px] leading-relaxed text-white/45">Setiap meja punya QR sendiri untuk pengalaman pesan yang cepat.</p>
              </div>
            </li>
          </ul>
        </div>

        <div class="relative flex items-center justify-between border-t border-white/10 pt-6 text-[11px] uppercase tracking-[0.14em] text-white/35">
          <span>SmartResto</span>
          <span>Operasional harian</span>
        </div>
      </section>

      <section class="flex items-center justify-center px-5 py-12 sm:px-8 lg:py-16">
        <div class="w-full max-w-[430px]">
          <div class="mb-8">
            <div class="mb-4 flex items-center gap-3">
              <span class="h-px w-7 bg-warm"></span>
              <p class="text-[11px] font-semibold uppercase tracking-[0.18em] text-warm">Akses staf</p>
            </div>
            <h1 class="font-display text-[34px] font-semibold leading-tight tracking-tight text-ink sm:text-[38px]">
              Masuk ke dashboard
            </h1>
            <p class="mt-2.5 text-[13.5px] leading-relaxed text-muted">
              Kelola pesanan, menu, dan operasional restoran dari satu tempat.
            </p>
          </div>

          <div class="rounded-md border border-line bg-surface p-6 sm:p-7">
            <form class="space-y-4" @submit.prevent="submit">
              <div>
                <label class="mb-2 block text-[11px] font-semibold uppercase tracking-[0.12em] text-muted">Username</label>
                <input
                  v-model="form.username"
                  type="text"
                  required
                  autocomplete="username"
                  class="w-full rounded-sm border border-line bg-bg px-4 py-3 text-[14px] text-ink transition placeholder:text-subtle focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/8"
                  placeholder="Masukkan username"
                />
              </div>

              <div>
                <label class="mb-2 block text-[11px] font-semibold uppercase tracking-[0.12em] text-muted">Password</label>
                <input
                  v-model="form.password"
                  type="password"
                  required
                  autocomplete="current-password"
                  class="w-full rounded-sm border border-line bg-bg px-4 py-3 text-[14px] text-ink transition placeholder:text-subtle focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/8"
                  placeholder="Masukkan password"
                />
              </div>

              <p v-if="errorMsg" class="rounded-sm border border-danger/20 bg-danger-soft px-4 py-3 text-[12.5px] text-danger">{{ errorMsg }}</p>

              <button
                type="submit"
                :disabled="loading"
                class="mt-1 w-full rounded-sm bg-primary py-3.5 text-[12px] font-semibold uppercase tracking-[0.14em] text-white transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:bg-line disabled:text-subtle"
              >
                {{ loading ? 'Memproses...' : 'Masuk ke dashboard' }}
              </button>
            </form>
          </div>

          <p class="mt-6 text-center text-[11.5px] text-muted">
            Halaman ini khusus untuk staf restoran. Hubungi Admin untuk pembuatan akun baru.
          </p>
        </div>
      </section>
    </main>
  </div>
</template>
