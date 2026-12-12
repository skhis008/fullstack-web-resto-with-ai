export default defineNuxtRouteMiddleware(() => {
  if (!import.meta.client) return
  const token = localStorage.getItem('resto_token')
  if (!token) {
    return navigateTo('/login')
  }
})
