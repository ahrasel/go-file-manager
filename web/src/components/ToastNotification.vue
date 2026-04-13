<template>
  <transition name="fade">
    <div
      v-if="toast"
      class="fixed bottom-5 right-5 z-50 rounded-xl px-4 py-3 text-sm font-medium text-white shadow-xl"
      :class="toast.type === 'error' ? 'bg-rose-600' : 'bg-teal-700'"
    >
      {{ toast.message }}
    </div>
  </transition>
</template>

<script setup>
defineProps({
  toast: {
    type: Object,
    default: null
  }
})
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: all 0.25s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
  transform: translateY(8px);
}
</style>
