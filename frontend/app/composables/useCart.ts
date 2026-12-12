import { useRestoService } from '~/services/resto.service'
import type { Menu, UpsellResponse } from '~/types/resto'

export interface CartItem {
  menu: Menu
  jumlah: number
}

export const useCart = () => {
  const items = useState<CartItem[]>('resto_cart', () => [])
  const upsell = useState<UpsellResponse | null>('resto_upsell', () => null)

  const restoService = useRestoService()

  const totalHarga = computed(() =>
    items.value.reduce((total, item) => total + item.menu.harga * item.jumlah, 0)
  )

  const totalItem = computed(() =>
    items.value.reduce((total, item) => total + item.jumlah, 0)
  )

  const cekUpsell = async () => {
    const ids = items.value.map((item) => item.menu.id)
    if (ids.length === 0) {
      upsell.value = null
      return
    }
    try {
      const res = await restoService.upsellAI(ids)
      upsell.value = res.data
    } catch {
      upsell.value = null
    }
  }

  const tambahItem = async (menu: Menu) => {
    if (!menu.tersedia) return
    const existing = items.value.find((item) => item.menu.id === menu.id)
    if (existing) {
      existing.jumlah++
    } else {
      items.value.push({ menu, jumlah: 1 })
    }
    await cekUpsell()
  }

  const kurangItem = (menuId: number) => {
    const idx = items.value.findIndex((item) => item.menu.id === menuId)
    if (idx === -1) return
    const item = items.value[idx]
    if (!item) return
    if (item.jumlah > 1) {
      item.jumlah--
    } else {
      items.value.splice(idx, 1)
    }
    if (items.value.length === 0) {
      upsell.value = null
    } else {
      void cekUpsell()
    }
  }

  const kosongkanKeranjang = () => {
    items.value = []
    upsell.value = null
  }

  return { items, upsell, totalHarga, totalItem, tambahItem, kurangItem, kosongkanKeranjang }
}
