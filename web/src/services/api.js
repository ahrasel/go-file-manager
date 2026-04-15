import axios from 'axios'

const AUTH_STORAGE_KEY = 'gfm_basic_auth_token'

const api = axios.create({
    baseURL: '/api'
})

api.interceptors.request.use((config) => {
    const token = localStorage.getItem(AUTH_STORAGE_KEY)
    if (token) {
        config.headers = config.headers || {}
        config.headers.Authorization = `Basic ${token}`
    }
    return config
})

function toBasicToken(username, password) {
    return btoa(`${username}:${password}`)
}

export const authSession = {
    hasToken() {
        return Boolean(localStorage.getItem(AUTH_STORAGE_KEY))
    },
    setCredentials(username, password) {
        localStorage.setItem(AUTH_STORAGE_KEY, toBasicToken(username, password))
    },
    clear() {
        localStorage.removeItem(AUTH_STORAGE_KEY)
    },
    async getPublicConfig() {
        const { data } = await api.get('/public/config')
        return data
    },
    async login(username, password) {
        localStorage.removeItem(AUTH_STORAGE_KEY)
        const token = toBasicToken(username, password)
        await api.post('/auth/login', {
            username,
            password
        })
        localStorage.setItem(AUTH_STORAGE_KEY, token)
        return true
    },
}

export const fileApi = {
    async list(path = '/', page = 1, pageSize = 100) {
        const { data } = await api.get('/files', { params: { path, page, pageSize } })
        return data
    },
    async search(path = '/', query = '', limit = 500) {
        const { data } = await api.get('/search', { params: { path, q: query, limit } })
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
    async download(path) {
        const response = await api.get('/download', {
            params: { path },
            responseType: 'blob'
        })
        return response
    },
    async preview(path) {
        const response = await api.get('/preview', {
            params: { path },
            responseType: 'blob'
        })
        return response
    }
}
