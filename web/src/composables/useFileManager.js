import { computed, ref } from 'vue'
import { fileApi } from '../services/api'

export function useFileManager() {
    const currentPath = ref('/')
    const files = ref([])
    const quickAccess = ref([{ label: 'Root', path: '/' }])
    const loading = ref(false)
    const page = ref(1)
    const pageSize = ref(100)
    const totalItems = ref(0)
    const toast = ref(null)

    const breadcrumbs = computed(() => {
        const parts = currentPath.value.split('/').filter(Boolean)
        const crumb = [{ label: 'Root', path: '/' }]
        let build = ''
        parts.forEach((segment) => {
            build += `/${segment}`
            crumb.push({ label: segment, path: build })
        })
        return crumb
    })

    const openFolder = async (path) => {
        const prevPath = currentPath.value
        currentPath.value = path || '/'
        const ok = await refresh()
        if (!ok) {
            currentPath.value = prevPath
        }
    }

    const refresh = async () => {
        loading.value = true
        try {
            const result = await fileApi.list(currentPath.value, page.value, pageSize.value)
            files.value = result.items
            totalItems.value = result.totalItems
            if (currentPath.value === '/') {
                syncQuickAccess(result.items)
            }
            return true
        } catch (error) {
            if (error?.response?.status === 404) {
                showToast('Folder not found', 'error')
            } else {
                showError(error)
            }
            return false
        } finally {
            loading.value = false
        }
    }

    const refreshQuickAccess = async () => {
        try {
            const result = await fileApi.list('/', 1, 500)
            syncQuickAccess(result.items || [])
        } catch {
            quickAccess.value = [{ label: 'Root', path: '/' }]
        }
    }

    const syncQuickAccess = (items) => {
        const dirs = (items || [])
            .filter((entry) => entry.isDir)
            .map((entry) => ({ label: entry.name, path: entry.path }))

        quickAccess.value = [{ label: 'Root', path: '/' }, ...dirs]
    }

    const createFolder = async (name) => {
        try {
            await fileApi.createFolder(currentPath.value, name)
            showToast('Folder created')
            await refresh()
            await refreshQuickAccess()
        } catch (error) {
            showError(error)
        }
    }

    const rename = async (path, newName) => {
        try {
            await fileApi.rename(path, newName)
            showToast('Renamed successfully')
            await refresh()
            await refreshQuickAccess()
        } catch (error) {
            showError(error)
        }
    }

    const removeItem = async (path) => {
        try {
            await fileApi.remove(path)
            showToast('Deleted successfully')
            await refresh()
            await refreshQuickAccess()
        } catch (error) {
            showError(error)
        }
    }

    const moveItem = async (sourcePath, destinationPath) => {
        try {
            await fileApi.move(sourcePath, destinationPath)
            showToast('Moved successfully')
            await refresh()
            await refreshQuickAccess()
        } catch (error) {
            showError(error)
        }
    }

    const uploadFiles = async (fileList, onProgress) => {
        try {
            await fileApi.upload(currentPath.value, fileList, onProgress)
            showToast('Upload completed')
            await refresh()
            await refreshQuickAccess()
        } catch (error) {
            showError(error)
        }
    }

    const showToast = (message, type = 'success') => {
        toast.value = { message, type, id: Date.now() }
    }

    const showError = (error) => {
        const message = error?.response?.data?.error || error.message || 'Unexpected error'
        showToast(message, 'error')
    }

    return {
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
    }
}
