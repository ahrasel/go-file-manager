<template>
  <aside class="glass fade-up rounded-2xl border border-stone-200 p-4">
    <h2 class="font-display text-lg">Quick Access</h2>
    <ul class="mt-4 space-y-2 text-sm">
      <li v-for="node in nodes" :key="node.path">
        <button
          class="w-full rounded-xl px-3 py-2 text-left transition hover:bg-teal-50"
          :class="currentPath === node.path ? 'bg-teal-100 text-teal-900' : ''"
          @click="$emit('navigate', node.path)"
        >
          {{ node.label }}
        </button>
      </li>
    </ul>
    <p v-if="nodes.length <= 1" class="mt-3 text-xs text-stone-500">No folders yet. Create one from the toolbar.</p>
  </aside>
</template>

<script setup>
defineProps({
  currentPath: {
    type: String,
    default: '/'
  },
  nodes: {
    type: Array,
    default: () => [{ label: 'Root', path: '/' }]
  }
})
</script>
