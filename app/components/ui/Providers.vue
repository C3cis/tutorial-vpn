<template>
  <TooltipProvider :delay-duration="300">
    <ToastProvider swipe-direction="right" label="Aviso">
      <slot />
      <UiToast />
      <ToastViewport
        class="fixed right-0 bottom-0 z-50 m-0 flex w-full list-none flex-col gap-2 p-4 outline-none sm:max-w-sm" />
    </ToastProvider>
  </TooltipProvider>
</template>
