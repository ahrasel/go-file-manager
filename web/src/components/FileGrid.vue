<template>
  <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
    <button
      v-for="item in items"
      :key="item.path"
      class="rounded-2xl border border-stone-200 bg-white p-4 text-left transition hover:-translate-y-0.5 hover:shadow"
      @dblclick="item.isDir ? $emit('open', item.path) : $emit('preview', item.path)"
    >
      <div class="text-2xl">{{ item.isDir ? '📁' : '📄' }}</div>
      <div class="mt-2 truncate font-semibold">{{ item.name }}</div>
      <div class="text-xs text-stone-500">{{ item.type }}</div>
    </button>
    <div v-if="!items.length" class="col-span-full rounded-2xl border border-dashed border-stone-300 p-8 text-center text-stone-500">
      This folder is empty
    </div>
  </div>
</template>

<script setup>
defineProps({
  items: {
    type: Array,
    default: () => []
  }
})
</script>
