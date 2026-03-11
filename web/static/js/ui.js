// UI 工具函数
const UI = {
    // 显示加载状态
    showLoading(elementId, show = true) {
        const element = document.getElementById(elementId);
        if (element) {
            element.classList.toggle('hidden', !show);
        }
    },

    // 显示空状态
    showEmpty(elementId, show = true) {
        const element = document.getElementById(elementId);
        if (element) {
            element.classList.toggle('hidden', !show);
        }
    },

    // 显示通知
    showNotification(message, type = 'info') {
        const notification = document.getElementById('notification');
        const icon = document.getElementById('notificationIcon');
        const msg = document.getElementById('notificationMessage');
        
        if (!notification || !icon || !msg) return;

        const icons = {
            success: '<i class="fas fa-check-circle text-green-500 text-xl"></i>',
            error: '<i class="fas fa-exclamation-circle text-red-500 text-xl"></i>',
            warning: '<i class="fas fa-exclamation-triangle text-yellow-500 text-xl"></i>',
            info: '<i class="fas fa-info-circle text-blue-500 text-xl"></i>'
        };

        icon.innerHTML = icons[type] || icons.info;
        msg.textContent = message;
        notification.classList.remove('hidden');

        setTimeout(() => {
            notification.classList.add('hidden');
        }, 3000);
    },

    // 显示模态框
    showModal(modalId) {
        const modal = document.getElementById(modalId);
        if (modal) {
            modal.classList.remove('hidden');
        }
    },

    // 隐藏模态框
    hideModal(modalId) {
        const modal = document.getElementById(modalId);
        if (modal) {
            modal.classList.add('hidden');
        }
    },

    // 格式化日期时间
    formatDateTime(dateStr) {
        if (!dateStr) return '-';
        const date = new Date(dateStr);
        return date.toLocaleString('zh-CN');
    },

    // 格式化持续时间
    formatDuration(ms) {
        if (!ms) return '-';
        if (ms < 1000) return `${ms}ms`;
        if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`;
        return `${(ms / 60000).toFixed(1)}m`;
    },

    // 获取状态徽章HTML
    getStatusBadge(status) {
        const badges = {
            success: '<span class="px-2 py-1 text-xs rounded-full bg-green-100 text-green-800">成功</span>',
            failed: '<span class="px-2 py-1 text-xs rounded-full bg-red-100 text-red-800">失败</span>',
            timeout: '<span class="px-2 py-1 text-xs rounded-full bg-yellow-100 text-yellow-800">超时</span>',
            running: '<span class="px-2 py-1 text-xs rounded-full bg-blue-100 text-blue-800">运行中</span>'
        };
        return badges[status] || `<span class="px-2 py-1 text-xs rounded-full bg-gray-100 text-gray-800">${status}</span>`;
    },

    // 获取任务状态开关
    getStatusSwitch(enabled) {
        return `<label class="relative inline-flex items-center cursor-pointer">
            <input type="checkbox" class="sr-only peer" ${enabled ? 'checked' : ''} 
                onchange="App.toggleJobStatus(this)">
            <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full rtl:peer-checked:after:-translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:start-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
        </label>`;
    },

    // 确认对话框
    async confirm(message) {
        return window.confirm(message);
    }
};
