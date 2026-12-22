<template>
  <SkewNotification v-slot="{ isOpen, reload }">
    <div role="status" aria-live="polite">
      <div
        v-if="isOpen"
        class="fixed inset-x-4 bottom-4 z-50 flex items-center gap-3 rounded-md border border-line bg-surface p-4 shadow-lg sm:right-auto sm:bottom-6 sm:left-6 sm:w-96">
        <Icon name="lucide:refresh-cw" class="size-5 shrink-0 text-primary" aria-hidden="true" />
        <p class="min-w-0 flex-1 text-sm font-semibold text-ink">
          Uma nova versão do site está disponível.
        </p>
        <UiButton size="sm" @click="reload">Atualizar</UiButton>
      </div>
    </div>
  </SkewNotification>
</template>
