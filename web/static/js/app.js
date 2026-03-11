// 全局应用状态
const App = {
    jobs: [],
    logs: [],
    stats: {},
    currentTab: 'jobs',
    executionChart: null // 图表实例
};

// 初始化
document.addEventListener('DOMContentLoaded', () => {
    initTabs();
    initButtons();
    initWebSocket();
    loadInitialData();
});

// 初始化选项卡
function initTabs() {
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const tab = btn.getAttribute('data-tab');
            switchTab(tab);
        });
    });
}

// 切换选项卡
function switchTab(tabName) {
    // 更新按钮状态
    document.querySelectorAll('.tab-btn').forEach(btn => {
        const isActive = btn.getAttribute('data-tab') === tabName;
        btn.classList.toggle('border-blue-500', isActive);
        btn.classList.toggle('text-blue-600', isActive);
        btn.classList.toggle('border-transparent', !isActive);
        btn.classList.toggle('text-gray-500', !isActive);
    });

    // 更新内容显示
    document.querySelectorAll('.tab-content').forEach(content => {
        content.classList.toggle('hidden', content.id !== `${tabName}-tab`);
    });

    App.currentTab = tabName;

    // 加载对应数据
    if (tabName === 'logs') loadLogs();
    if (tabName === 'stats') {
        // 加载日志数据用于最近执行记录
        if (App.logs.length === 0) loadLogs();
        renderStats();
    }
}

// 初始化按钮
function initButtons() {
    // 刷新按钮
    document.getElementById('refreshBtn')?.addEventListener('click', () => {
        loadStats();
        loadJobs();
        if (App.currentTab === 'logs') loadLogs();
        if (App.currentTab === 'stats') renderStats();
    });

    // 新增任务按钮
    document.getElementById('addJobBtn')?.addEventListener('click', () => showJobModal());

    // 任务表单提交
    document.getElementById('jobForm')?.addEventListener('submit', (e) => {
        e.preventDefault();
        saveJob();
    });

    // 取消按钮
    document.getElementById('cancelBtn')?.addEventListener('click', () => UI.hideModal('jobModal'));

    // 日志刷新
    document.getElementById('refreshLogsBtn')?.addEventListener('click', () => loadLogs());
    document.getElementById('logLimit')?.addEventListener('change', () => loadLogs());

    // 关闭详情
    document.getElementById('closeDetailBtn')?.addEventListener('click', () => UI.hideModal('jobDetailModal'));
}

// 初始化WebSocket
function initWebSocket() {
    wsClient.on('connected', () => UI.showNotification('实时连接已建立', 'success'));
    wsClient.on('disconnected', () => UI.showNotification('实时连接已断开', 'warning'));
    wsClient.on('job_updated', () => { loadJobs(); loadStats(); });
    wsClient.on('job_executed', (data) => {
        UI.showNotification(`任务执行完成: ${data.data?.job_name || ''}`, 'info');
        if (App.currentTab === 'logs') loadLogs();
    });
    wsClient.connect();
}

// 加载初始数据
async function loadInitialData() {
    await Promise.all([loadStats(), loadJobs()]);
}

// 加载统计数据
async function loadStats() {
    try {
        App.stats = await API.stats.get();
        updateStatsUI();
        
        // 如果当前在统计选项卡，更新图表
        if (App.currentTab === 'stats') {
            renderExecutionChart();
        }
    } catch (error) {
        console.error('Failed to load stats:', error);
        UI.showNotification('加载统计数据失败', 'error');
    }
}

// 更新统计UI
function updateStatsUI() {
    const s = App.stats;
    document.getElementById('totalJobs').textContent = s.jobs?.total || 0;
    document.getElementById('activeJobs').textContent = s.jobs?.active || 0;
    document.getElementById('successJobs').textContent = s.recent_execution?.success || 0;
    document.getElementById('failedJobs').textContent = s.recent_execution?.failed || 0;
}

// 加载任务列表
async function loadJobs() {
    UI.showLoading('jobsLoading', true);
    try {
        App.jobs = await API.jobs.getAll();
        renderJobs();
    } catch (error) {
        console.error('Failed to load jobs:', error);
        UI.showNotification('加载任务列表失败', 'error');
    } finally {
        UI.showLoading('jobsLoading', false);
    }
}

// 渲染任务列表
function renderJobs() {
    const tbody = document.getElementById('jobsTableBody');
    if (!tbody) return;

    if (App.jobs.length === 0) {
        tbody.innerHTML = '';
        UI.showEmpty('jobsEmpty', true);
        return;
    }

    UI.showEmpty('jobsEmpty', false);
    tbody.innerHTML = App.jobs.map(job => `
        <tr class="hover:bg-gray-50">
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">${job.id}</td>
            <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">${escapeHtml(job.name)}</td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 font-mono">${escapeHtml(job.cron_expr)}</td>
            <td class="px-6 py-4 whitespace-nowrap">
                <label class="relative inline-flex items-center cursor-pointer">
                    <input type="checkbox" 
                        class="sr-only peer"
                        ${job.status === 1 ? 'checked' : ''} 
                        onchange="toggleJobStatus(${job.id}, this.checked)">
                    <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full rtl:peer-checked:after:-translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:start-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
                </label>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${UI.formatDateTime(job.updated_at)}</td>
            <td class="px-6 py-4 whitespace-nowrap text-right text-sm">
                <button onclick="viewJob(${job.id})" class="text-blue-600 hover:text-blue-900 mr-3">
                    <i class="fas fa-eye"></i>
                </button>
                <button onclick="editJob(${job.id})" class="text-yellow-600 hover:text-yellow-900 mr-3">
                    <i class="fas fa-edit"></i>
                </button>
                <button onclick="deleteJob(${job.id})" class="text-red-600 hover:text-red-900">
                    <i class="fas fa-trash"></i>
                </button>
            </td>
        </tr>
    `).join('');
}

// 显示任务模态框
function showJobModal(job = null) {
    document.getElementById('modalTitle').textContent = job ? '编辑任务' : '新增任务';
    document.getElementById('jobId').value = job?.id || '';
    document.getElementById('jobName').value = job?.name || '';
    document.getElementById('jobCronExpr').value = job?.cron_expr || '';
    document.getElementById('jobTaskData').value = job?.task_data || '';
    document.getElementById('jobStatus').checked = job ? job.status === 1 : true;
    UI.showModal('jobModal');
}

// 编辑任务
async function editJob(id) {
    const job = App.jobs.find(j => j.id === id);
    if (job) showJobModal(job);
}

// 保存任务
async function saveJob() {
    const id = document.getElementById('jobId').value;
    const data = {
        name: document.getElementById('jobName').value,
        cron_expr: document.getElementById('jobCronExpr').value,
        task_data: document.getElementById('jobTaskData').value,
        status: document.getElementById('jobStatus').checked ? 1 : 0
    };

    try {
        if (id) {
            await API.jobs.update(id, data);
            UI.showNotification('任务更新成功', 'success');
        } else {
            await API.jobs.create(data);
            UI.showNotification('任务创建成功', 'success');
        }
        UI.hideModal('jobModal');
        loadJobs();
        loadStats();
    } catch (error) {
        UI.showNotification(error.message, 'error');
    }
}

// 切换任务状态
async function toggleJobStatus(id, enabled) {
    try {
        await API.jobs.toggleStatus(id, enabled ? 1 : 0);
        UI.showNotification(enabled ? '任务已启用' : '任务已禁用', 'success');
        loadJobs();
        loadStats();
    } catch (error) {
        UI.showNotification(error.message, 'error');
        loadJobs(); // 恢复状态
    }
}

// 删除任务
async function deleteJob(id) {
    if (!await UI.confirm('确定要删除这个任务吗？')) return;
    
    try {
        await API.jobs.delete(id);
        UI.showNotification('任务已删除', 'success');
        loadJobs();
        loadStats();
    } catch (error) {
        UI.showNotification(error.message, 'error');
    }
}

// 查看任务详情
async function viewJob(id) {
    try {
        const data = await API.jobs.getById(id);
        const content = document.getElementById('jobDetailContent');
        if (!content) return;

        content.innerHTML = `
            <div class="grid grid-cols-2 gap-4 mb-6">
                <div><label class="text-sm text-gray-500">任务名称</label><p class="font-medium">${escapeHtml(data.job?.name || '')}</p></div>
                <div><label class="text-sm text-gray-500">Cron表达式</label><p class="font-medium font-mono">${escapeHtml(data.job?.cron_expr || '')}</p></div>
                <div><label class="text-sm text-gray-500">状态</label><p>${data.job?.status === 1 ? '启用' : '禁用'}</p></div>
                <div><label class="text-sm text-gray-500">是否调度</label><p>${data.scheduled ? '是' : '否'}</p></div>
            </div>
            <div class="mb-6"><label class="text-sm text-gray-500">任务数据</label><pre class="mt-1 p-3 bg-gray-50 rounded text-sm overflow-auto">${escapeHtml(data.job?.task_data || '')}</pre></div>
            <div class="mb-4"><label class="text-sm text-gray-500">执行统计 (最近7天)</label>
                <div class="mt-2 flex gap-4">${Object.entries(data.stats || {}).map(([k, v]) => `<span class="px-3 py-1 bg-gray-100 rounded">${k}: ${v}</span>`).join('')}</div>
            </div>
            <div><label class="text-sm text-gray-500">最近执行日志</label>
                <div class="mt-2 space-y-2 max-h-60 overflow-auto">${(data.logs || []).slice(0, 5).map(log => `
                    <div class="p-2 bg-gray-50 rounded text-sm">
                        <div class="flex justify-between"><span>${UI.formatDateTime(log.started_at)}</span>${UI.getStatusBadge(log.status)}<span>${UI.formatDuration(log.duration_ms)}</span></div>
                        ${log.error ? `<p class="text-red-500 mt-1">${escapeHtml(log.error)}</p>` : ''}
                    </div>
                `).join('') || '<p class="text-gray-400">暂无执行记录</p>'}</div>
            </div>
        `;
        UI.showModal('jobDetailModal');
    } catch (error) {
        UI.showNotification(error.message, 'error');
    }
}

// 加载日志
async function loadLogs() {
    const limit = document.getElementById('logLimit')?.value || 50;
    UI.showLoading('logsLoading', true);
    try {
        App.logs = await API.logs.getRecent(limit);
        renderLogs();
    } catch (error) {
        console.error('Failed to load logs:', error);
        UI.showNotification('加载日志失败', 'error');
    } finally {
        UI.showLoading('logsLoading', false);
    }
}

// 渲染日志
function renderLogs() {
    const tbody = document.getElementById('logsTableBody');
    if (!tbody) return;

    if (App.logs.length === 0) {
        tbody.innerHTML = '';
        UI.showEmpty('logsEmpty', true);
        return;
    }

    UI.showEmpty('logsEmpty', false);
    tbody.innerHTML = App.logs.map(log => `
        <tr class="hover:bg-gray-50">
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">${log.job_id}</td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${UI.formatDateTime(log.started_at)}</td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${UI.formatDuration(log.duration_ms)}</td>
            <td class="px-6 py-4 whitespace-nowrap">${UI.getStatusBadge(log.status)}</td>
            <td class="px-6 py-4 text-sm text-gray-500 max-w-xs truncate">${escapeHtml(log.output || log.error || '-')}</td>
        </tr>
    `).join('');
}

// 渲染统计
function renderStats() {
    // 渲染最近执行记录
    const container = document.getElementById('recentExecutions');
    if (container) {
        container.innerHTML = (App.logs.slice(0, 10) || []).map(log => `
            <div class="p-2 bg-white rounded flex justify-between items-center">
                <span class="text-sm">任务 #${log.job_id}</span>
                ${UI.getStatusBadge(log.status)}
                <span class="text-xs text-gray-400">${UI.formatDateTime(log.started_at)}</span>
            </div>
        `).join('') || '<p class="text-gray-400">暂无执行记录</p>';
    }
    
    // 渲染执行状态分布图表
    renderExecutionChart();
}

// 渲染执行状态分布图表
function renderExecutionChart() {
    const canvas = document.getElementById('executionChart');
    if (!canvas) return;

    // 准备图表数据
    const stats = App.stats.recent_execution || {};
    const data = {
        labels: ['成功', '失败', '其他'],
        datasets: [{
            label: '执行次数',
            data: [
                stats.success || 0,
                stats.failed || 0,
                Math.max(0, (stats.total || 0) - (stats.success || 0) - (stats.failed || 0))
            ],
            backgroundColor: [
                'rgba(34, 197, 94, 0.8)',   // green-500
                'rgba(239, 68, 68, 0.8)',   // red-500
                'rgba(156, 163, 175, 0.8)'  // gray-400
            ],
            borderColor: [
                'rgba(34, 197, 94, 1)',
                'rgba(239, 68, 68, 1)',
                'rgba(156, 163, 175, 1)'
            ],
            borderWidth: 1
        }]
    };

    // 销毁旧图表
    if (App.executionChart) {
        App.executionChart.destroy();
    }

    // 创建新的 canvas 元素
    canvas.innerHTML = '<canvas id="executionChartCanvas"></canvas>';
    const ctx = document.getElementById('executionChartCanvas').getContext('2d');

    // 创建图表
    App.executionChart = new Chart(ctx, {
        type: 'doughnut',
        data: data,
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: 'bottom',
                    labels: {
                        padding: 20,
                        usePointStyle: true,
                        font: {
                            size: 13
                        }
                    }
                },
                tooltip: {
                    callbacks: {
                        label: function(context) {
                            const label = context.label || '';
                            const value = context.parsed || 0;
                            const total = context.dataset.data.reduce((a, b) => a + b, 0);
                            const percentage = total > 0 ? ((value / total) * 100).toFixed(1) : 0;
                            return `${label}: ${value} (${percentage}%)`;
                        }
                    }
                }
            }
        }
    });
}

// HTML转义
function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
