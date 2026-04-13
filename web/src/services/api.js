import axios from 'axios'

const api = axios.create({
    baseURL: '/api'
})

export const fileApi = {
    async list(path = '/', page = 1, pageSize = 100) {
        const { data } = await api.get('/files', { params: { path, page, pageSize } })
        return data
    },
    async createFolder(path, name) {
        const { data } = await api.post('/folder', { path, name })
        return data
    },
    async rename(path, newName) {
        const { data } = await api.put('/rename', { path, newName })
        return data
    },
    async remove(path) {
        const { data } = await api.delete('/delete', { params: { path } })
        return data
    },
    async move(sourcePath, destinationPath) {
        const { data } = await api.post('/move', { sourcePath, destinationPath })
        return data
    },
    async upload(path, files, onUploadProgress) {
        const form = new FormData()
        form.append('path', path)
        files.forEach((file) => form.append('files', file))
        const { data } = await api.post('/upload', form, { onUploadProgress })
        return data
    },
    downloadUrl(path) {
        return `/api/download?path=${encodeURIComponent(path)}`
    },
    previewUrl(path) {
        return `/api/preview?path=${encodeURIComponent(path)}`
    }
}
