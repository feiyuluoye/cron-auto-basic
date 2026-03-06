// API 请求封装
const API = {
    // 基础URL
    baseURL: '/api',

    // 通用请求方法
    async request(url, options = {}) {
        const defaultOptions = {
            headers: {
                'Content-Type': 'application/json'
            }
        };
        
        const response = await fetch(this.baseURL + url, { ...defaultOptions, ...options });
        
        if (!response.ok) {
            const error = await response.text();
            throw new Error(error || `HTTP ${response.status}`);
        }
        
        if (response.status === 204) return null;
        return response.json();
    },

    // GET 请求
    get(url) {
        return this.request(url);
    },

    // POST 请求
    post(url, data) {
        return this.request(url, {
            method: 'POST',
            body: JSON.stringify(data)
        });
    },

    // PUT 请求
    put(url, data) {
        return this.request(url, {
            method: 'PUT',
            body: JSON.stringify(data)
        });
    },

    // DELETE 请求
    delete(url) {
        return this.request(url, { method: 'DELETE' });
    },

    // PATCH 请求
    patch(url, data) {
        return this.request(url, {
            method: 'PATCH',
            body: JSON.stringify(data)
        });
    },

    // 任务相关API
    jobs: {
        getAll: () => API.get('/jobs'),
        getById: (id) => API.get(`/jobs/${id}`),
        create: (data) => API.post('/jobs', data),
        update: (id, data) => API.put(`/jobs/${id}`, data),
        delete: (id) => API.delete(`/jobs/${id}`),
        toggleStatus: (id, status) => API.patch(`/jobs/${id}/status`, { status }),
        getLogs: (id, limit = 50) => API.get(`/jobs/${id}/logs?limit=${limit}`)
    },

    // 日志相关API
    logs: {
        getRecent: (limit = 50) => API.get(`/logs?limit=${limit}`)
    },

    // 统计相关API
    stats: {
        get: () => API.get('/stats')
    },

    // 健康检查
    health: () => API.get('/health')
};
