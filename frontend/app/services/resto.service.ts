import { useApi } from '~/composables/useApi'
import type { Menu, Meja, Pesanan, ResponAi, UpsellResponse, User } from '~/types/resto'

export const useRestoService = () => {
  const { apiFetch, apiFetchBlobUrl } = useApi()

  return {
    // Auth
    login: (body: { username: string; password: string }) =>
      apiFetch<{ success?: boolean; pesan: string; token: string; user: User }>('/auth/login', {
        method: 'POST',
        body,
      }),
    register: (body: { nama: string; username: string; password: string; role?: string }) =>
      apiFetch<{ success?: boolean; pesan: string; data: User }>('/auth/register', {
        method: 'POST',
        body,
      }),

    // Public
    getMenu: (params: { search?: string; kategori?: string; page?: number; limit?: number } = {}) => {
      const q = new URLSearchParams()
      if (params.search) q.set('search', params.search)
      if (params.kategori) q.set('kategori', params.kategori)
      if (params.page) q.set('page', String(params.page))
      if (params.limit) q.set('limit', String(params.limit))
      const qs = q.toString()
      return apiFetch<{ success?: boolean; data: Menu[]; meta?: any }>(`/menu${qs ? `?${qs}` : ''}`)
    },
    getMeja: (status?: string) =>
      apiFetch<{ success?: boolean; data: Meja[] }>(`/meja${status ? `?status=${encodeURIComponent(status)}` : ''}`),

    buatPesanan: (payload: {
      meja_id?: number
      tipe_pesanan?: 'dine_in' | 'takeaway'
      nama_pelanggan: string
      items: { menu_id: number; jumlah: number }[]
    }) =>
      apiFetch<{ success?: boolean; pesan: string; data: Pesanan }>('/pesanan', {
        method: 'POST',
        body: payload,
      }),
    trackPesanan: (kode: string) =>
      apiFetch<{ success?: boolean; data: Pesanan }>(`/pesanan/track/${encodeURIComponent(kode)}`),

    // AI (public)
    rekomendasiAI: (preferensi: string) =>
      apiFetch<{ success: boolean; data: ResponAi }>('/ai/rekomendasi', {
        method: 'POST',
        body: { preferensi },
      }),
    upsellAI: (menu_ids: number[]) =>
      apiFetch<{ success: boolean; data: UpsellResponse }>('/ai/upsell', {
        method: 'POST',
        body: { menu_ids },
      }),

    // Protected (Admin, Kasir, Dapur)
    getPesanan: (params: { status_pesanan?: string; status_bayar?: string } = {}) => {
      const q = new URLSearchParams()
      if (params.status_pesanan) q.set('status_pesanan', params.status_pesanan)
      if (params.status_bayar) q.set('status_bayar', params.status_bayar)
      const qs = q.toString()
      return apiFetch<{ success?: boolean; data: Pesanan[] }>(`/pesanan${qs ? `?${qs}` : ''}`)
    },
    getPesananById: (id: number) => apiFetch<{ success?: boolean; data: Pesanan }>(`/pesanan/${id}`),
    updateStatusPesanan: (id: number, status_pesanan: string) =>
      apiFetch<{ success?: boolean; pesan: string; data: Pesanan }>(`/pesanan/${id}/status`, {
        method: 'PATCH',
        body: { status_pesanan },
      }),
    bayarPesanan: (id: number) =>
      apiFetch<{ success?: boolean; pesan: string; data: Pesanan }>(`/pesanan/${id}/bayar`, {
        method: 'PATCH',
      }),

    // Admin Only
    tambahMenu: (body: { nama: string; kategori: string; harga: number; tersedia?: boolean }) =>
      apiFetch<{ success?: boolean; pesan: string; data: Menu }>('/menu', { method: 'POST', body }),
    ubahMenu: (id: number, body: { nama: string; kategori: string; harga: number; tersedia: boolean }) =>
      apiFetch<{ success?: boolean; pesan: string; data: Menu }>(`/menu/${id}`, { method: 'PUT', body }),
    hapusMenu: (id: number) => apiFetch<{ success?: boolean; pesan: string }>(`/menu/${id}`, { method: 'DELETE' }),

    tambahMeja: (nomor_meja: string) =>
      apiFetch<{ success?: boolean; pesan: string; data: Meja }>('/meja', {
        method: 'POST',
        body: { nomor_meja },
      }),
    getQrMejaUrl: (id: number) => apiFetchBlobUrl(`/meja/${id}/qr`),

    generateDeskripsiAI: (body: { nama: string; kategori: string; harga: number }) =>
      apiFetch<{ success?: boolean; data: { deskripsi_menarik: string; tag_rasa: string[] } }>('/ai/deskripsi', {
        method: 'POST',
        body,
      }),
  }
}
