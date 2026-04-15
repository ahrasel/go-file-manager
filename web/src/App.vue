<template>
  <div v-if="authChecking" class="flex min-h-screen items-center justify-center bg-canvas px-4">
    <div class="glass w-full max-w-md rounded-2xl border border-stone-200 p-6 text-center">
      <h2 class="font-display text-2xl">Loading</h2>
      <p class="mt-2 text-sm text-stone-600">Checking application security settings...</p>
    </div>
  </div>

  <div v-else-if="authEnabled && !isAuthenticated" class="flex min-h-screen items-center justify-center bg-canvas px-4">
    <div class="glass w-full max-w-md rounded-2xl border border-stone-200 p-6 shadow-2xl">
      <h1 class="font-display text-3xl">Sign In</h1>
      <p class="mt-2 text-sm text-stone-600">Authentication is enabled for this file manager.</p>

      <form class="mt-5 space-y-4" @submit.prevent="submitLogin">
        <div>
          <label class="mb-2 block text-sm font-medium text-stone-700">Username</label>
          <input v-model="login.username" type="text" autocomplete="username"
            class="w-full rounded-xl border border-stone-300 px-3 py-2 text-sm outline-none ring-teal-300 focus:ring"
            placeholder="Enter username" />
        </div>
        <div>
          <label class="mb-2 block text-sm font-medium text-stone-700">Password</label>
          <input v-model="login.password" type="password" autocomplete="current-password"
            class="w-full rounded-xl border border-stone-300 px-3 py-2 text-sm outline-none ring-teal-300 focus:ring"
            placeholder="Enter password" />
        </div>
        <p v-if="login.error" class="text-sm text-rose-600">{{ login.error }}</p>
        <button type="submit" class="w-full rounded-xl bg-teal-700 px-4 py-2 text-sm text-white disabled:opacity-50"
          :disabled="login.loading || !login.username.trim() || !login.password">
          {{ login.loading ? 'Signing in...' : 'Sign In' }}
        </button>
      </form>
    </div>
  </div>

  <div v-else class="mx-auto min-h-screen max-w-7xl px-4 py-5 sm:px-6 lg:px-8">
    <header class="fade-up glass mb-5 rounded-2xl border border-stone-200 p-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="font-display text-2xl sm:text-3xl">Go File Manager</h1>
          <p class="text-sm text-stone-600">Secure volume-scoped file operations</p>
        </div>

        <div class="flex flex-wrap gap-2">
          <div class="flex items-center gap-2 rounded-xl border border-stone-300 bg-white/80 px-2 py-1">
            <input v-model="searchQuery" class="w-48 bg-transparent px-2 py-1 text-sm outline-none"
              placeholder="Search in current folder tree" @keyup.enter="runSearch" />
            <button class="rounded-lg bg-teal-700 px-3 py-1 text-xs text-white" @click="runSearch">Search</button>
            <button v-if="searchActive" class="rounded-lg border border-stone-300 px-3 py-1 text-xs"
              @click="clearSearch">Clear</button>
          </div>
          <button class="rounded-xl bg-teal-700 px-4 py-2 text-sm text-white" @click="showUpload = true">Upload</button>
          <button class="rounded-xl border border-stone-300 px-4 py-2 text-sm" @click="openCreateFolderModal">New
            Folder</button>
          <button class="rounded-xl border border-stone-300 px-4 py-2 text-sm"
            @click="viewMode = viewMode === 'table' ? 'grid' : 'table'">
            {{ viewMode === 'table' ? 'Grid View' : 'Table View' }}
          </button>
          <button v-if="authEnabled" class="rounded-xl border border-rose-300 px-4 py-2 text-sm text-rose-700"
            @click="logout">Logout</button>
        </div>
      </div>
      <div class="mt-3">
        <BreadcrumbNav :items="breadcrumbs" @navigate="navigateFolder" />
      </div>
      <p v-if="searchActive" class="mt-2 text-xs text-stone-600">
        Search results for "{{ searchQuery }}" in {{ currentPath }} and nested folders.
      </p>
    </header>

    <div class="grid gap-5 lg:grid-cols-[220px,1fr]">
      <SidebarTree :current-path="currentPath" :nodes="quickAccess" @navigate="navigateFolder" />

      <main class="fade-up glass rounded-2xl border border-stone-200 p-4">
        <div v-if="loading" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <div v-for="i in 6" :key="i" class="h-20 animate-pulse rounded-xl bg-stone-200"></div>
        </div>

        <template v-else>
          <FileTable v-if="viewMode === 'table'" :items="files" @open="navigateFolder" @delete="deleteItem"
            @rename="renameItem" @move="moveItemPrompt" @download="downloadItem" @preview="previewItem" />

          <FileGrid v-else :items="files" @open="navigateFolder" @preview="previewItem" @download="downloadItem" />
        </template>

        <div class="mt-4 flex items-center justify-between text-xs text-stone-600">
          <span>Total: {{ totalItems }}</span>
          <div class="flex items-center gap-2">
            <button class="rounded border border-stone-300 px-2 py-1 disabled:opacity-40"
              :disabled="page <= 1 || searchActive" @click="changePage(-1)">
              Prev
            </button>
            <span>Page {{ page }}</span>
            <button class="rounded border border-stone-300 px-2 py-1 disabled:opacity-40"
              :disabled="searchActive || page * pageSize >= totalItems" @click="changePage(1)">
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
          <input v-model="actionModal.inputValue"
            class="w-full rounded-xl border border-stone-300 px-3 py-2 text-sm outline-none ring-teal-300 focus:ring"
            :placeholder="actionModal.placeholder" @keyup.enter="submitActionModal" />
        </div>

        <div class="mt-5 flex justify-end gap-2">
          <button class="rounded-xl border border-stone-300 px-4 py-2 text-sm" @click="closeActionModal">Cancel</button>
          <button class="rounded-xl bg-teal-700 px-4 py-2 text-sm text-white disabled:opacity-50"
            :disabled="actionModal.requiresInput && !actionModal.inputValue.trim()" @click="submitActionModal">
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
import { authSession, fileApi } from './services/api'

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
const authChecking = ref(true)
const authEnabled = ref(false)
const isAuthenticated = ref(false)
const searchQuery = ref('')
const searchActive = ref(false)
const login = ref({ username: '', password: '', loading: false, error: '' })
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

function revokePreviewURL() {
  if (preview.value.url && preview.value.url.startsWith('blob:')) {
    URL.revokeObjectURL(preview.value.url)
  }
}

async function submitActionModal() {
  const modal = actionModal.value
  const value = modal.inputValue.trim()

  if (modal.type === 'create-folder') {
    await createFolder(value)
  }
  if (modal.type === 'rename' && modal.item && value && value !== modal.item.name) {
    await rename(modal.item.path, value)
  }
  if (modal.type === 'move' && modal.item && value && value !== modal.item.path) {
    await moveItem(modal.item.path, value)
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

async function downloadItem(path) {
  try {
    const response = await fileApi.download(path)
    const blobUrl = URL.createObjectURL(response.data)
    const anchor = document.createElement('a')
    anchor.href = blobUrl

    const contentDisposition = response.headers?.['content-disposition'] || ''
    const match = contentDisposition.match(/filename="([^"]+)"/)
    anchor.download = match?.[1] || path.split('/').pop() || 'download'
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
    URL.revokeObjectURL(blobUrl)
  } catch (error) {
    showToast(error?.response?.data?.error || 'Download failed', 'error')
  }
}

async function previewItem(path) {
  try {
    revokePreviewURL()
    const response = await fileApi.preview(path)
    const url = URL.createObjectURL(response.data)
    const contentType = response.headers?.['content-type'] || 'application/octet-stream'

    if (contentType.startsWith('image/')) {
      preview.value = { open: true, url, type: contentType, text: '' }
      return
    }
    if (contentType === 'application/pdf') {
      preview.value = { open: true, url, type: contentType, text: '' }
      return
    }

    const text = await response.data.text()
    URL.revokeObjectURL(url)
    preview.value = { open: true, url: '', type: 'text/plain', text }
  } catch (error) {
    showToast(error?.response?.data?.error || 'Preview failed', 'error')
  }
}

async function runSearch() {
  const query = searchQuery.value.trim()
  if (!query) {
    await clearSearch()
    return
  }
  loading.value = true
  try {
    const result = await fileApi.search(currentPath.value, query, 1000)
    files.value = result.items || []
    totalItems.value = result.totalItems || 0
    searchActive.value = true
  } catch (error) {
    showToast(error?.response?.data?.error || 'Search failed', 'error')
  } finally {
    loading.value = false
  }
}

async function clearSearch() {
  searchActive.value = false
  searchQuery.value = ''
  await refresh()
}

async function navigateFolder(path) {
  searchActive.value = false
  searchQuery.value = ''
  await openFolder(path)
}

async function submitLogin() {
  login.value.error = ''
  login.value.loading = true
  try {
    await authSession.login(login.value.username.trim(), login.value.password)
    const ok = await refresh()
    if (!ok) {
      throw new Error('auth failed')
    }
    isAuthenticated.value = true
    await refreshQuickAccess()
  } catch {
    login.value.error = 'Invalid username or password'
    authSession.clear()
    isAuthenticated.value = false
  } finally {
    login.value.loading = false
  }
}

function logout() {
  authSession.clear()
  isAuthenticated.value = false
  login.value.password = ''
  login.value.error = ''
  files.value = []
  totalItems.value = 0
  searchActive.value = false
  revokePreviewURL()
  preview.value = { open: false, url: '', type: '', text: '' }
}

function changePage(step) {
  page.value += step
}

watch(
  () => preview.value.open,
  (isOpen) => {
    if (!isOpen) {
      revokePreviewURL()
      preview.value.url = ''
    }
  }
)

watch(page, async () => {
  if (!searchActive.value) {
    await refresh()
  }
})

onMounted(async () => {
  try {
    const config = await authSession.getPublicConfig()
    authEnabled.value = Boolean(config?.authEnabled)

    if (!authEnabled.value) {
      isAuthenticated.value = true
      await refresh()
      await refreshQuickAccess()
      return
    }

    if (!authSession.hasToken()) {
      isAuthenticated.value = false
      return
    }

    try {
      const ok = await refresh()
      if (!ok) {
        throw new Error('session invalid')
      }
      isAuthenticated.value = true
      await refreshQuickAccess()
    } catch {
      authSession.clear()
      isAuthenticated.value = false
    }
  } catch {
    showToast('Unable to initialize app', 'error')
    isAuthenticated.value = false
  } finally {
    authChecking.value = false
  }
})
</script>
