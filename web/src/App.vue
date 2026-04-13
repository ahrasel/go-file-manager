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
          <button class="rounded-xl border border-stone-300 px-4 py-2 text-sm" @click="openCreateFolderModal">New Folder</button>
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
      <SidebarTree :current-path="currentPath" :nodes="quickAccess" @navigate="openFolder" />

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

    <div v-if="actionModal.open" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
      <div class="w-full max-w-md rounded-2xl bg-white p-6 shadow-2xl">
        <h3 class="font-display text-xl">{{ actionModal.title }}</h3>
        <p class="mt-2 text-sm text-stone-600">{{ actionModal.message }}</p>

        <div v-if="actionModal.requiresInput" class="mt-4">
          <label class="mb-2 block text-sm font-medium text-stone-700">{{ actionModal.inputLabel }}</label>
          <input
            v-model="actionModal.inputValue"
            class="w-full rounded-xl border border-stone-300 px-3 py-2 text-sm outline-none ring-teal-300 focus:ring"
            :placeholder="actionModal.placeholder"
            @keyup.enter="submitActionModal"
          />
        </div>

        <div class="mt-5 flex justify-end gap-2">
          <button class="rounded-xl border border-stone-300 px-4 py-2 text-sm" @click="closeActionModal">Cancel</button>
          <button
            class="rounded-xl bg-teal-700 px-4 py-2 text-sm text-white disabled:opacity-50"
            :disabled="actionModal.requiresInput && !actionModal.inputValue.trim()"
            @click="submitActionModal"
          >
            {{ actionModal.confirmLabel }}
          </button>
        </div>
      </div>
    </div>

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
  quickAccess,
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
  refreshQuickAccess,
  showToast
} = useFileManager()

const viewMode = ref('table')
const showUpload = ref(false)
const uploadProgress = ref(0)
const preview = ref({ open: false, url: '', type: '', text: '' })
const actionModal = ref({
  open: false,
  type: '',
  title: '',
  message: '',
  confirmLabel: 'Confirm',
  requiresInput: false,
  inputLabel: '',
  placeholder: '',
  inputValue: '',
  item: null
})

function openCreateFolderModal() {
  actionModal.value = {
    open: true,
    type: 'create-folder',
    title: 'Create Folder',
    message: `Create a new folder in ${currentPath.value}`,
    confirmLabel: 'Create',
    requiresInput: true,
    inputLabel: 'Folder name',
    placeholder: 'example: documents',
    inputValue: '',
    item: null
  }
}

function renameItem(item) {
  actionModal.value = {
    open: true,
    type: 'rename',
    title: 'Rename Item',
    message: `Rename ${item.name}`,
    confirmLabel: 'Save',
    requiresInput: true,
    inputLabel: 'New name',
    placeholder: 'Enter new name',
    inputValue: item.name,
    item
  }
}

function deleteItem(item) {
  actionModal.value = {
    open: true,
    type: 'delete',
    title: 'Delete Item',
    message: `Are you sure you want to delete ${item.name}? This cannot be undone.`,
    confirmLabel: 'Delete',
    requiresInput: false,
    inputLabel: '',
    placeholder: '',
    inputValue: '',
    item
  }
}

function moveItemPrompt(item) {
  actionModal.value = {
    open: true,
    type: 'move',
    title: 'Move Item',
    message: 'Set destination path including filename.',
    confirmLabel: 'Move',
    requiresInput: true,
    inputLabel: 'Destination path',
    placeholder: '/folder/file.txt',
    inputValue: item.path,
    item
  }
}

function closeActionModal() {
  actionModal.value.open = false
}

async function submitActionModal() {
  const modal = actionModal.value
  const value = modal.inputValue.trim()

  if (modal.type === 'create-folder') {
    await createFolder(value)
  }
  if (modal.type === 'rename' && modal.item) {
    if (value && value !== modal.item.name) {
      await rename(modal.item.path, value)
    }
  }
  if (modal.type === 'move' && modal.item) {
    if (value && value !== modal.item.path) {
      await moveItem(modal.item.path, value)
    }
  }
  if (modal.type === 'delete' && modal.item) {
    await removeItem(modal.item.path)
  }

  closeActionModal()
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

onMounted(async () => {
  await refresh()
  await refreshQuickAccess()
})
</script>
