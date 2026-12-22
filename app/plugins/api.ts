export default defineNuxtPlugin(() => {
  const baseURL = useApiUrl()
  const event = useRequestEvent()

  const api = $fetch.create({
    baseURL,
    onResponse({ response }) {
      repassarSetCookie(event, response)
    },
    onResponseError({ response }) {
      if (response.status === 403) {
        globalThis.location.reload()
      }
    },
  })

  return {
    provide: {
      api,
    },
  }
})
