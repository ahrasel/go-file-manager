<template>
  <div class="mx-auto min-h-screen max-w-7xl px-4 py-5 sm:px-6 lg:px-8">
    <header class="fade-up glass mb-5 rounded-2xl border border-stone-200 p-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="font-display text-2xl sm:text-3xl">Go File Manager</h1>
          <p class="text-sm text-stone-600">Secure volume-scoped file operations</p>
        </div>

        <div class="flex flex-wrap gap-2">
          <button class="rounded-xl bg-teal-700 px-4 py-2 text-sm text-white" @click="showUpload = true">Upload</button>
          <button class="rounded-xl border border-stone-300 px-4 py-2 text-sm" @click="promptCreateFolder">New Folder</button>
          <button class="rounded-xl border border-stone-300 px-4 py-2 text-sm" @click="viewMode = viewMode === 'table' ? 'grid' : 'table'">
            {{ viewMode === 'table' ? 'Grid View' : 'Table View' }}
          </button>
        </div>
      </div>
      <div class="mt-3">
        <BreadcrumbNav :items="breadcrumbs" @navigate="openFolder" />
      </div>
    </header>

    <div class="grid gap-5 lg:grid-cols-[220px,1fr]">
      <SidebarTree :current-path="currentPath" @navigate="openFolder" />

      <main class="fade-up glass rounded-2xl border border-stone-200 p-4">
        <div v-if="loading" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <div v-for="i in 6" :key="i" class="h-20 animate-pulse rounded-xl bg-stone-200"></div>
        </div>

        <template v-else>
          <FileTable
            v-if="viewMode === 'table'"
            :items="files"
            @open="openFolder"
            @delete="deleteItem"
            @rename="renameItem"
            @move="moveItemPrompt"
            @download="downloadItem"
            @preview="previewItem"
          />

          <FileGrid v-else :items="files" @open="openFolder" @preview="previewItem" />
        </template>

        <div class="mt-4 flex items-center justify-between text-xs text-stone-600">
          <span>Total: {{ totalItems }}</span>
          <div class="flex items-center gap-2">
            <button class="rounded border border-stone-300 px-2 py-1 disabled:opacity-40" :disabled="page <= 1" @click="changePage(-1)">Prev</button>
            <span>Page {{ page }}</span>
            <button
              class="rounded border border-stone-300 px-2 py-1 disabled:opacity-40"
              :disabled="page * pageSize >= totalItems"
              @click="changePage(1)"
            >
              Next
            </button>
          </div>
        </div>
      </main>
    </div>

    <UploadModal :open="showUpload" :progress="uploadProgress" @close="showUpload = false" @submit="handleUpload" />
    <ToastNotification :toast="toast" />

    <div v-if="preview.open" class="fixed inset-0 z-40 flex items-center justify-center bg-black/50 p-4">
      <div class="max-h-[90vh] w-full max-w-4xl overflow-auto rounded-2xl bg-white p-4">
        <div class="mb-4 flex items-center justify-between">
          <h3 class="font-display text-lg">Preview</h3>
          <button class="rounded border border-stone-300 px-3 py-1 text-sm" @click="preview.open = false">Close</button>
        </div>
        <img v-if="preview.type.startsWith('image/')" :src="preview.url" class="max-h-[70vh] w-full object-contain" />
        <iframe v-else-if="preview.type === 'application/pdf'" :src="preview.url" class="h-[70vh] w-full"></iframe>
        <pre v-else class="max-h-[70vh] overflow-auto rounded bg-stone-100 p-3 text-sm">{{ preview.text }}</pre>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import BreadcrumbNav from './components/BreadcrumbNav.vue'
import FileGrid from './components/FileGrid.vue'
import FileTable from './components/FileTable.vue'
import SidebarTree from './components/SidebarTree.vue'
import ToastNotification from './components/ToastNotification.vue'
import UploadModal from './components/UploadModal.vue'
import { useFileManager } from './composables/useFileManager'
import { fileApi } from './services/api'

const {
  currentPath,
  files,
  loading,
  page,
  pageSize,
  totalItems,
  breadcrumbs,
  toast,
  refresh,
  openFolder,
  createFolder,
  rename,
  removeItem,
  moveItem,
  uploadFiles,
  showToast
} = useFileManager()

const viewMode = ref('table')
const showUpload = ref(false)
const uploadProgress = ref(0)
const preview = ref({ open: false, url: '', type: '', text: '' })

async function promptCreateFolder() {
  const name = window.prompt('Folder name:')
  if (name) {
    await createFolder(name)
  }
}

async function renameItem(item) {
  const newName = window.prompt('New name:', item.name)
  if (newName && newName !== item.name) {
    await rename(item.path, newName)
  }
}

async function deleteItem(item) {
  if (!window.confirm(`Delete ${item.name}?`)) return
  await removeItem(item.path)
}

async function moveItemPrompt(item) {
  const destinationPath = window.prompt('Move to path (include filename):', item.path)
  if (!destinationPath || destinationPath === item.path) return
  await moveItem(item.path, destinationPath)
}

async function handleUpload(selectedFiles) {
  uploadProgress.value = 0
  await uploadFiles(selectedFiles, (event) => {
    if (event.total) {
      uploadProgress.value = Math.round((event.loaded * 100) / event.total)
    }
  })
  showUpload.value = false
  setTimeout(() => {
    uploadProgress.value = 0
  }, 600)
}

function downloadItem(path) {
  window.open(fileApi.downloadUrl(path), '_blank')
}

async function previewItem(path) {
  try {
    const url = fileApi.previewUrl(path)
    const ext = path.toLowerCase()
    if (ext.endsWith('.txt') || ext.endsWith('.md') || ext.endsWith('.json') || ext.endsWith('.log') || ext.endsWith('.go')) {
      const text = await fetch(url).then((r) => r.text())
      preview.value = { open: true, url, type: 'text/plain', text }
      return
    }
    if (ext.endsWith('.pdf')) {
      preview.value = { open: true, url, type: 'application/pdf', text: '' }
      return
    }
    preview.value = { open: true, url, type: 'image/*', text: '' }
  } catch (error) {
    showToast(error?.message || 'Preview failed', 'error')
  }
}

function changePage(step) {
  page.value += step
}

watch(page, refresh)

onMounted(refresh)
</script>
