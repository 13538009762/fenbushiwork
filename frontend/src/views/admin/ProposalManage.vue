<template>
  <div class="admin-page fade-in">
    <div class="page-header">
      <div>
        <h1 class="page-title">提案管理</h1>
        <p class="page-subtitle">监控与查看平台所有已发起的提案状态与详细投票比例。</p>
      </div>
    </div>

    <div class="table-container">
      <el-card class="admin-card" shadow="never">
        <template #header>
          <div class="card-header-row" style="justify-content: space-between">
            <div style="display: flex; align-items: center; gap: 12px">
              <div class="card-header-icon list-icon">
                <el-icon><List /></el-icon>
              </div>
              <div>
                <h3 class="card-title">提案列表</h3>
                <p class="card-subtitle">系统当前所有的提案记录与结果</p>
              </div>
            </div>
            <el-button @click="fetchProposals" :loading="loadingProposals" :icon="Refresh" round>
              刷新数据
            </el-button>
          </div>
        </template>

        <el-table
          :data="proposals"
          v-loading="loadingProposals"
          style="width: 100%"
          stripe
        >
          <el-table-column label="ID" prop="id" width="140" align="center">
            <template #default="{ row }">
              <span class="table-id">#{{ row.id }}</span>
            </template>
          </el-table-column>
          <el-table-column label="标题" prop="title" min-width="200" show-overflow-tooltip />
          <el-table-column label="截止时间" prop="deadlineTime" width="160" align="center">
            <template #default="{ row }">
              <span>{{ formatTime(row.deadlineTime) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="赞成票" width="90" align="center">
            <template #default="{ row }">
              <span class="text-success font-bold">{{ row.yesVotes }}</span>
            </template>
          </el-table-column>
          <el-table-column label="反对票" width="90" align="center">
            <template #default="{ row }">
              <span class="text-danger font-bold">{{ row.noVotes }}</span>
            </template>
          </el-table-column>
          <el-table-column label="赞成率" min-width="150" align="center">
            <template #default="{ row }">
              <el-progress
                :percentage="calcPct(row)"
                :stroke-width="6"
                :show-text="false"
                :status="row.isClosed ? (calcPct(row) > 50 ? 'success' : 'exception') : ''"
              />
              <span style="font-size:11px; color: var(--text-muted)">{{ calcPct(row) }}%</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="110" align="center">
            <template #default="{ row }">
              <el-tag
                :type="!row.isClosed ? 'primary' : (calcPct(row) > 50 ? 'success' : 'danger')"
                size="small"
                effect="light"
                round
              >
                {{ !row.isClosed ? '投票中' : (calcPct(row) > 50 ? '已通过' : '未通过') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100" align="center">
            <template #default="{ row }">
              <el-button
                v-if="!row.isClosed"
                type="primary"
                size="small"
                text
                @click="openManageDialog(row)"
              >
                管理
              </el-button>
              <span v-else style="color: var(--text-muted); font-size: 12px">-</span>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </div>

    <!-- Manage Dialog -->
    <el-dialog
      v-model="manageDialogVisible"
      title="管理提案"
      width="400px"
      destroy-on-close
    >
      <div v-if="currentManageRow" class="manage-content">
        <p style="margin-top:0"><strong>当前提案:</strong> #{{ currentManageRow.id }} - {{ currentManageRow.title }}</p>
        <p><strong>当前截止:</strong> {{ formatTime(currentManageRow.deadlineTime) }}</p>
        
        <el-divider />
        
        <div class="manage-action-group">
          <h4>修改截止时间</h4>
          <el-date-picker
            v-model="newDeadline"
            type="datetime"
            placeholder="选择新的截止时间"
            :disabled-date="disabledDate"
            style="width: 100%; margin-bottom: 10px;"
          />
          <el-button type="primary" @click="updateDeadline" :loading="updatingDeadline" style="width: 100%">确认修改时间</el-button>
        </div>

        <el-divider />

        <div class="manage-action-group text-center">
          <h4>立即结束提案</h4>
          <p style="font-size: 12px; color: var(--text-muted); margin-bottom: 10px; text-align: left;">此操作将同时在数据库和区块链上关闭该提案投票。</p>
          <el-button type="danger" @click="closeProposalImmediately" :loading="closingProposal" style="width: 100%">立即停止投票</el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'
import {
  List, Refresh
} from '@element-plus/icons-vue'

const proposals = ref([])
const loadingProposals = ref(false)

const formatTime = (unixSecs) => {
  if (!unixSecs) return '-'
  const date = new Date(unixSecs * 1000)
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  const h = String(date.getHours()).padStart(2, '0')
  const min = String(date.getMinutes()).padStart(2, '0')
  return `${y}-${m}-${d} ${h}:${min}`
}

const calcPct = (row) => {
  const total = row.yesVotes + row.noVotes
  if (total === 0) return 0
  return Math.round(row.yesVotes / total * 100)
}

const fetchProposals = async () => {
  loadingProposals.value = true
  try {
    const res = await axios.get('http://127.0.0.1:8080/api/v1/proposals?role=ADMIN')
    if (res.data.code === 200) proposals.value = res.data.data || []
  } catch (e) {
    console.error('无法获取提案列表', e)
  } finally {
    loadingProposals.value = false
  }
}

onMounted(() => {
  fetchProposals()
})

const manageDialogVisible = ref(false)
const currentManageRow = ref(null)
const newDeadline = ref(null)
const updatingDeadline = ref(false)
const closingProposal = ref(false)

const openManageDialog = (row) => {
  currentManageRow.value = row
  newDeadline.value = new Date(row.deadlineTime * 1000)
  manageDialogVisible.value = true
}

const disabledDate = (time) => {
  return time.getTime() < Date.now() - 86400000 // Disable dates before today
}

const updateDeadline = async () => {
  if (!newDeadline.value) {
    ElMessage.warning('请选择新的截止时间')
    return
  }
  const newTimestamp = Math.floor(newDeadline.value.getTime() / 1000)
  if (newTimestamp <= Math.floor(Date.now() / 1000)) {
    ElMessage.warning('新截止时间必须晚于当前时间')
    return
  }

  updatingDeadline.value = true
  try {
    const formData = new URLSearchParams()
    formData.append('role', 'ADMIN')
    formData.append('action', 'update_deadline')
    formData.append('deadline', newTimestamp)

    const res = await axios.post(`http://127.0.0.1:8080/api/v1/proposals/${currentManageRow.value.id}/manage`, formData)
    if (res.data.code === 200) {
      ElMessage.success('截止时间修改成功')
      manageDialogVisible.value = false
      fetchProposals()
    } else {
      ElMessage.error(res.data.message || '操作失败')
    }
  } catch (e) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    updatingDeadline.value = false
  }
}

const closeProposalImmediately = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要立即结束该提案的投票吗？此操作不可逆，将同时在链上关闭该提案。',
      '警告',
      { confirmButtonText: '确定结束', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }

  closingProposal.value = true
  try {
    const formData = new URLSearchParams()
    formData.append('role', 'ADMIN')
    formData.append('action', 'close')

    const res = await axios.post(`http://127.0.0.1:8080/api/v1/proposals/${currentManageRow.value.id}/manage`, formData)
    if (res.data.code === 200) {
      ElMessage.success('提案已成功结束')
      manageDialogVisible.value = false
      fetchProposals()
    } else {
      ElMessage.error(res.data.message || '操作失败')
    }
  } catch (e) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    closingProposal.value = false
  }
}

</script>

<style scoped>
.admin-page {
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
  padding-bottom: 40px;
}

.page-header {
  margin-bottom: 24px;
}

.page-title {
  font-size: 1.8rem;
  font-weight: 800;
  color: var(--text-main);
  margin: 0 0 4px 0;
}

.page-subtitle {
  color: var(--text-muted);
  font-size: 0.95rem;
  margin: 0;
}

.table-container {
  width: 100%;
}

.card-header-row {
  display: flex;
  align-items: center;
  gap: 14px;
}

.card-header-icon {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  flex-shrink: 0;
}

.list-icon {
  background: rgba(59, 130, 246, 0.1);
  color: #3b82f6;
}

.card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: var(--text-main);
}

.card-subtitle {
  margin: 2px 0 0;
  font-size: 12px;
  color: var(--text-muted);
}

.table-id {
  font-family: monospace;
  color: var(--text-muted);
  font-weight: 700;
}

.text-success {
  color: var(--success);
}

.text-danger {
  color: var(--danger);
}

.manage-action-group h4 {
  margin: 0 0 10px 0;
  font-size: 14px;
  color: var(--text-main);
}
.text-center {
  text-align: center;
}

.font-bold {
  font-weight: 700;
}
</style>
