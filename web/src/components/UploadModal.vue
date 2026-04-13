<template>
  <div v-if="open" class="fixed inset-0 z-40 flex items-center justify-center bg-black/35 px-4">
    <div class="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl">
      <h3 class="font-display text-xl">Upload Files</h3>
      <label
        class="mt-4 flex cursor-pointer flex-col items-center justify-center rounded-2xl border-2 border-dashed border-teal-200 bg-teal-50 p-8 text-center"
      >
        <span class="text-sm text-stone-700">Drop files here or click to browse</span>
        <input class="hidden" type="file" multiple @change="onFileChange" />
      </label>

      <div v-if="progress > 0" class="mt-4 h-2 overflow-hidden rounded-full bg-stone-200">
        <div class="h-2 bg-teal-600 transition-all" :style="`width:${progress}%`"></div>
      </div>

      <div class="mt-5 flex justify-end gap-2">
        <button class="rounded-xl border border-stone-300 px-4 py-2 text-sm" @click="$emit('close')">Cancel</button>
        <button
          class="rounded-xl bg-teal-700 px-4 py-2 text-sm text-white disabled:opacity-50"
          :disabled="selectedFiles.length === 0"
          @click="submit"
        >
          Upload {{ selectedFiles.length ? `(${selectedFiles.length})` : '' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const emit = defineEmits(['close', 'submit'])
defineProps({
  open: {
    type: Boolean,
    default: false
  },
  progress: {
    type: Number,
    default: 0
  }
})

const selectedFiles = ref([])

function onFileChange(event) {
  selectedFiles.value = Array.from(event.target.files || [])
}

function submit() {
  emit('submit', selectedFiles.value)
}
</script>
