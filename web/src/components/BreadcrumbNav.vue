<template>
  <nav class="flex flex-wrap items-center gap-1 text-sm">
    <button
      v-for="(crumb, index) in items"
      :key="crumb.path"
      class="rounded-full px-3 py-1 transition hover:bg-stone-200"
      @click="$emit('navigate', crumb.path)"
    >
      {{ crumb.label }}
      <span v-if="index < items.length - 1" class="ml-2 text-stone-400">/</span>
    </button>
  </nav>
</template>

<script setup>
defineProps({
  items: {
    type: Array,
    default: () => []
  }
})
</script>
