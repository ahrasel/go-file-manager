<template>
  <div class="overflow-hidden rounded-2xl border border-stone-200 bg-white">
    <table class="min-w-full divide-y divide-stone-200 text-sm">
      <thead class="bg-stone-50">
        <tr>
          <th class="px-4 py-3 text-left font-semibold">Name</th>
          <th class="px-4 py-3 text-left font-semibold">Type</th>
          <th class="px-4 py-3 text-left font-semibold">Size</th>
          <th class="px-4 py-3 text-left font-semibold">Modified</th>
          <th class="px-4 py-3 text-right font-semibold">Actions</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-stone-100">
        <tr
          v-for="item in items"
          :key="item.path"
          class="transition hover:bg-stone-50"
          @dblclick="item.isDir ? $emit('open', item.path) : $emit('preview', item.path)"
        >
          <td class="px-4 py-3 font-medium">
            <span class="mr-2">{{ item.isDir ? '📁' : '📄' }}</span>
            {{ item.name }}
          </td>
          <td class="px-4 py-3">{{ item.type }}</td>
          <td class="px-4 py-3">{{ item.isDir ? '-' : formatSize(item.size) }}</td>
          <td class="px-4 py-3">{{ new Date(item.lastModified).toLocaleString() }}</td>
          <td class="px-4 py-3 text-right">
            <div class="inline-flex gap-1">
              <button class="rounded-lg px-2 py-1 text-xs hover:bg-teal-100" @click="$emit('rename', item)">Rename</button>
              <button class="rounded-lg px-2 py-1 text-xs hover:bg-orange-100" @click="$emit('move', item)">Move</button>
              <button class="rounded-lg px-2 py-1 text-xs hover:bg-rose-100" @click="$emit('delete', item)">Delete</button>
              <button v-if="!item.isDir" class="rounded-lg px-2 py-1 text-xs hover:bg-blue-100" @click="$emit('download', item.path)">Download</button>
            </div>
          </td>
        </tr>
        <tr v-if="!items.length">
          <td colspan="5" class="px-4 py-8 text-center text-stone-500">This folder is empty</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
defineProps({
  items: {
    type: Array,
    default: () => []
  }
})

function formatSize(size) {
  if (size < 1024) return `${size} B`
  if (size < 1024 ** 2) return `${(size / 1024).toFixed(1)} KB`
  if (size < 1024 ** 3) return `${(size / 1024 ** 2).toFixed(1)} MB`
  return `${(size / 1024 ** 3).toFixed(1)} GB`
}
</script>
