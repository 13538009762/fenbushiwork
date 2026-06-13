<template>
  <div class="proposal-hall fade-in">
    <!-- Page header -->
    <div class="page-header">
      <div>
        <h1 class="page-title">提案大厅</h1>
        <p class="page-subtitle">在这里查看社区所有提案，并投出您神圣的一票。</p>
      </div>
      <el-button @click="fetchProposals" :loading="loading" :icon="Refresh" circle />
    </div>

    <!-- Stats Bar -->
    <div class="stats-bar">
      <div class="stat-card">
        <div class="stat-number">{{ proposals.length }}</div>
        <div class="stat-label">全部提案</div>
      </div>
      <div class="stat-card">
        <div class="stat-number text-success">{{ activeCount }}</div>
        <div class="stat-label">投票中</div>
      </div>
      <div class="stat-card">
        <div class="stat-number text-primary">{{ passedCount }}</div>
        <div class="stat-label">已通过</div>
      </div>
      <div class="stat-card">
        <div class="stat-number text-muted">{{ failedCount }}</div>
        <div class="stat-label">未通过</div>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="loading-state">
      <el-skeleton :rows="4" animated />
    </div>

    <template v-else>
      <!-- Category Tabs -->
      <div class="tabs-container" v-if="proposals.length > 0">
        <el-tabs v-model="activeTab" class="custom-tabs">
          <el-tab-pane label="全部提案" name="all" />
          <el-tab-pane label="投票中" name="active" />
          <el-tab-pane label="已通过" name="passed" />
          <el-tab-pane label="未通过" name="failed" />
        </el-tabs>
      </div>

      <!-- Empty (Global) -->
      <div v-if="proposals.length === 0" class="empty-state">
        <el-empty description="暂无提案，请联系管理员发起新提案">
          <el-button type="primary" @click="fetchProposals">重新加载</el-button>
        </el-empty>
      </div>

      <!-- Empty (Filtered) -->
      <div v-else-if="filteredProposals.length === 0" class="empty-state">
        <el-empty description="该分类下暂无提案" />
      </div>

      <!-- Proposal Grid -->
      <div v-else class="proposal-grid">
        <div
          v-for="proposal in filteredProposals"
          :key="proposal.id"
          class="proposal-card"
          @click="openDetail(proposal)"
        >
          <!-- Status Strip -->
          <div class="card-strip" :class="getStripClass(proposal)" />

          <div class="card-inner">
            <!-- Header -->
            <div class="card-top">
              <span class="proposal-id">#{{ proposal.id }}</span>
              <el-tag :type="getStatusType(proposal)" effect="light" round size="small">
                {{ getStatusText(proposal) }}
              </el-tag>
            </div>

            <h3 class="proposal-title">{{ proposal.title }}</h3>
            <p class="proposal-desc">{{ proposal.description }}</p>

            <!-- Meta -->
            <div class="meta-row">
              <span class="meta-item"><el-icon><Timer /></el-icon> 截止时间 {{ formatTime(proposal.deadlineTime) }}</span>
              <span class="meta-item" v-if="!(proposal.hideVotes && !proposal.isClosed && !isAdmin)">
                <el-icon><User /></el-icon> {{ proposal.yesVotes + proposal.noVotes }} 票
              </span>
              <span class="meta-item" v-else>
                <el-icon><User /></el-icon> 票数已隐藏
              </span>
            </div>

            <!-- Progress -->
            <div class="vote-bar-section" v-if="!(proposal.hideVotes && !proposal.isClosed && !isAdmin)">
              <div class="vote-labels">
                <span class="yes-label">赞成 {{ proposal.yesVotes }}</span>
                <span class="percentage">{{ calculatePercentage(proposal.yesVotes, proposal.noVotes) }}%</span>
                <span class="no-label">反对 {{ proposal.noVotes }}</span>
              </div>
              <div class="vote-track">
                <div
                  class="vote-fill"
                  :style="{ width: calculatePercentage(proposal.yesVotes, proposal.noVotes) + '%' }"
                  :class="{ 'passed': isPassed(proposal) }"
                />
                <!-- 50% threshold line -->
                <div class="threshold-line" />
              </div>
            </div>
            <div class="vote-bar-section hidden-votes-placeholder" v-else>
              <div class="hidden-votes-badge">
                <el-icon><InfoFilled /></el-icon>
                <span>票数隐藏 (截止后公开)</span>
              </div>
            </div>

            <!-- Footer Actions -->
            <div class="card-actions" @click.stop>
              <template v-if="!proposal.isClosed">
                <el-button
                  type="success"
                  size="small"
                  round
                  :disabled="!canVote || proposal.hasVoted"
                  :loading="votingId === proposal.id + '-yes'"
                  @click="submitVote(proposal.id, true)"
                >
                  <el-icon class="el-icon--left"><Check /></el-icon>
                  {{ proposal.hasVoted ? '已投票' : '赞成' }}
                </el-button>
                <el-button
                  type="danger"
                  size="small"
                  round
                  plain
                  :disabled="!canVote || proposal.hasVoted"
                  :loading="votingId === proposal.id + '-no'"
                  @click="submitVote(proposal.id, false)"
                >
                  <el-icon class="el-icon--left"><Close /></el-icon>
                  反对
                </el-button>
              </template>
              <el-tag v-else :type="isPassed(proposal) ? 'success' : 'danger'" effect="dark" round>
                {{ isPassed(proposal) ? '✓ 已通过' : '✗ 未通过' }}
              </el-tag>

              <el-button size="small" text @click.stop="openDetail(proposal)" class="detail-btn">
                查看详情 →
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Detail Dialog -->
    <el-dialog
      v-model="showDetail"
      :title="'提案详情'"
      width="560px"
      class="detail-dialog"
    >
      <template v-if="selectedProposal">
        <div class="detail-header">
          <el-tag :type="getStatusType(selectedProposal)" effect="light" round>
            {{ getStatusText(selectedProposal) }}
          </el-tag>
          <span class="detail-id">提案 #{{ selectedProposal.id }}</span>
        </div>
        <h2 class="detail-title">{{ selectedProposal.title }}</h2>
        <p class="detail-desc">{{ selectedProposal.description }}</p>

        <el-descriptions border :column="2" size="small" class="detail-meta">
          <el-descriptions-item label="截止时间">
            {{ formatTime(selectedProposal.deadlineTime) }}
          </el-descriptions-item>
          <template v-if="!(selectedProposal.hideVotes && !selectedProposal.isClosed && !isAdmin)">
            <el-descriptions-item label="总投票数">
              {{ selectedProposal.yesVotes + selectedProposal.noVotes }} 票
            </el-descriptions-item>
            <el-descriptions-item label="赞成票">
              <span class="text-success">{{ selectedProposal.yesVotes }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="反对票">
              <span class="text-danger">{{ selectedProposal.noVotes }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="赞成率" :span="2">
              <el-progress
                :percentage="calculatePercentage(selectedProposal.yesVotes, selectedProposal.noVotes)"
                :status="isPassed(selectedProposal) ? 'success' : (selectedProposal.isClosed ? 'exception' : '')"
                :stroke-width="10"
              />
            </el-descriptions-item>
          </template>
          <template v-else>
            <el-descriptions-item label="当前票数" :span="2">
              <div class="detail-hidden-votes-placeholder">
                <el-icon class="warning-icon"><InfoFilled /></el-icon>
                <span>管理员已开启“隐藏票数”模式，票数将在投票截止后（{{ formatTime(selectedProposal.deadlineTime) }}）公开。</span>
              </div>
            </el-descriptions-item>
          </template>
          <el-descriptions-item label="投票结果" v-if="selectedProposal.isClosed" :span="2">
            <el-tag :type="isPassed(selectedProposal) ? 'success' : 'danger'" effect="dark">
              {{ isPassed(selectedProposal) ? '✓ 提案已通过（赞成率 > 50%）' : '✗ 提案未通过' }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>

        <div class="vote-records-section">
          <h3>投票记录</h3>
          <div v-if="voteRecordsLoading" class="records-loading">
            <el-skeleton :rows="2" animated />
          </div>
          <div v-else-if="voteRecordsError" class="records-error">
            <el-alert :title="voteRecordsError" type="info" :closable="false" show-icon />
          </div>
          <div v-else-if="voteRecords.length === 0" class="records-empty">
            <el-empty description="暂无投票记录" :image-size="60" />
          </div>
          <div v-else class="records-table-wrapper">
            <el-table :data="voteRecords" style="width: 100%" size="small" stripe border height="200">
              <el-table-column prop="username" label="对应用户" width="100" show-overflow-tooltip>
                <template #default="scope">
                  <span class="voter-username">{{ scope.row.username || '未知' }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="voterAddress" label="投票者地址" show-overflow-tooltip>
                <template #default="scope">
                  <span class="voter-address">{{ scope.row.voterAddress }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="support" label="态度" width="100" align="center">
                <template #default="scope">
                  <el-tag :type="scope.row.support ? 'success' : 'danger'" size="small" effect="light">
                    {{ scope.row.support ? '赞成' : '反对' }}
                  </el-tag>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </div>

        <div class="detail-actions" v-if="!selectedProposal.isClosed">
          <el-button
            type="success"
            :disabled="!canVote || selectedProposal.hasVoted"
            @click="submitVote(selectedProposal.id, true); showDetail = false"
          >
            投赞成票
          </el-button>
          <el-button
            type="danger"
            plain
            :disabled="!canVote || selectedProposal.hasVoted"
            @click="submitVote(selectedProposal.id, false); showDetail = false"
          >
            投反对票
          </el-button>
          <span v-if="!canVote" class="vote-hint">（您不在投票人白名单中）</span>
          <span v-else-if="selectedProposal.hasVoted" class="vote-hint">（您已对此提案投票）</span>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'
import { Timer, User, Check, Close, Refresh, DataLine, InfoFilled } from '@element-plus/icons-vue'

const proposals = ref([])
const activeTab = ref('all')

const filteredProposals = computed(() => {
  if (activeTab.value === 'all') return proposals.value
  if (activeTab.value === 'active') return proposals.value.filter(p => !p.isClosed)
  if (activeTab.value === 'passed') return proposals.value.filter(p => p.isClosed && isPassed(p))
  if (activeTab.value === 'failed') return proposals.value.filter(p => p.isClosed && !isPassed(p))
  return proposals.value
})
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
const loading = ref(true)
const votingId = ref('')
const showDetail = ref(false)
const selectedProposal = ref(null)

const voteRecords = ref([])
const voteRecordsLoading = ref(false)
const voteRecordsError = ref('')

const userAddress = localStorage.getItem('address') || ''
const isAdmin = localStorage.getItem('isAdmin') === 'true'
const canVote = ref(false)

const activeCount = computed(() => proposals.value.filter(p => !p.isClosed).length)
const passedCount = computed(() => proposals.value.filter(p => p.isClosed && isPassed(p)).length)
const failedCount = computed(() => proposals.value.filter(p => p.isClosed && !isPassed(p)).length)

const isPassed = (p) => {
  const total = p.yesVotes + p.noVotes
  if (total === 0) return false
  return (p.yesVotes / total) > 0.5
}

const calculatePercentage = (yes, no) => {
  const total = yes + no
  if (total === 0) return 0
  return Math.round((yes / total) * 100)
}

const getStatusType = (p) => {
  if (!p.isClosed) return 'primary'
  return isPassed(p) ? 'success' : 'danger'
}

const getStatusText = (p) => {
  if (!p.isClosed) return '投票中'
  return isPassed(p) ? '已通过' : '未通过'
}

const getStripClass = (p) => {
  if (!p.isClosed) return 'strip-active'
  return isPassed(p) ? 'strip-passed' : 'strip-failed'
}

const fetchProposals = async () => {
  loading.value = true
  try {
    const role = isAdmin ? 'ADMIN' : 'USER'
    const res = await axios.get(`http://127.0.0.1:8080/api/v1/proposals?voter=${userAddress}&role=${role}`)
    if (res.data.code === 200) {
      proposals.value = res.data.data || []
    }
  } catch (error) {
    ElMessage.error('无法获取提案列表，请确保后端服务正在运行')
  } finally {
    loading.value = false
  }
}

const checkVoterStatus = async () => {
  if (!userAddress) return
  try {
    const res = await axios.get(`http://127.0.0.1:8080/api/v1/whitelist`)
    if (res.data.code === 200) {
      const list = res.data.data || []
      canVote.value = list.some(v =>
        v.address?.toLowerCase() === userAddress.toLowerCase() && v.isActive
      )
    }
  } catch {}
}

const submitVote = async (proposalId, support) => {
  if (!userAddress) {
    ElMessage.warning('请先登录！')
    return
  }
  if (!canVote.value) {
    ElMessage.warning('您不在投票人白名单中，无法投票')
    return
  }

  const key = proposalId + (support ? '-yes' : '-no')
  votingId.value = key

  try {
    const formData = new URLSearchParams()
    formData.append('voterAddress', userAddress)
    formData.append('proposalId', proposalId.toString())
    formData.append('support', support.toString())

    const res = await axios.post('http://127.0.0.1:8080/api/v1/vote', formData)
    if (res.data.code === 200) {
      ElMessage.success('投票请求已提交，正在链上打包...')
      setTimeout(fetchProposals, 2000)
    } else {
      ElMessage.error(res.data.message || '投票失败')
    }
  } catch (error) {
    ElMessage.error('投票失败: ' + (error.response?.data?.message || error.message))
  } finally {
    votingId.value = ''
  }
}

const openDetail = async (proposal) => {
  selectedProposal.value = proposal
  showDetail.value = true

  // Fetch voters
  voteRecords.value = []
  voteRecordsError.value = ''
  voteRecordsLoading.value = true
  try {
    const role = isAdmin ? 'ADMIN' : 'USER'
    const res = await axios.get(`http://127.0.0.1:8080/api/v1/proposals/${proposal.id}/votes?role=${role}`)
    if (res.data.code === 200) {
      let records = res.data.data || []
      
      // Fetch users to map address to username
      try {
        const usersRes = await axios.get('http://127.0.0.1:8080/api/v1/auth/users')
        if (usersRes.data.code === 200) {
          const users = usersRes.data.data || []
          const addressToUsername = {}
          users.forEach(u => {
            if (u.ethAddress) addressToUsername[u.ethAddress.toLowerCase()] = u.username
          })
          records = records.map(r => ({
            ...r,
            username: addressToUsername[r.voterAddress.toLowerCase()] || '未知用户'
          }))
        }
      } catch (err) {
        console.error('Failed to fetch users for mapping:', err)
      }
      
      voteRecords.value = records
    } else {
      voteRecordsError.value = res.data.message || '获取投票记录失败'
    }
  } catch (err) {
    if (err.response && err.response.status === 403) {
      voteRecordsError.value = err.response.data.message || '无权查看投票记录'
    } else {
      voteRecordsError.value = '无法获取投票记录'
    }
  } finally {
    voteRecordsLoading.value = false
  }
}

let pollTimer = null

onMounted(async () => {
  await fetchProposals()
  await checkVoterStatus()
  pollTimer = setInterval(fetchProposals, 10000)
})

onUnmounted(() => {
  clearInterval(pollTimer)
})
</script>

<style scoped>
.proposal-hall {
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
  padding-bottom: 40px;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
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

/* Stats */
.stats-bar {
  display: flex;
  gap: 16px;
  margin-bottom: 28px;
}
.stat-card {
  flex: 1;
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 12px;
  padding: 16px 20px;
  box-shadow: var(--shadow-sm);
}
.stat-number {
  font-size: 1.8rem;
  font-weight: 800;
  font-family: 'Outfit', sans-serif;
  color: var(--text-main);
  line-height: 1;
}
.stat-label {
  font-size: 0.8rem;
  color: var(--text-muted);
  margin-top: 4px;
}
.text-success { color: var(--success) !important; }
.text-primary { color: var(--primary) !important; }
.text-muted { color: var(--text-muted) !important; }
.text-danger { color: var(--danger) !important; }

.empty-state, .loading-state {
  background: var(--bg-card);
  border-radius: 16px;
  padding: 60px 20px;
  text-align: center;
  border: 1px solid var(--border-color);
}

/* Grid */
.proposal-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 20px;
}

.proposal-card {
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 16px;
  box-shadow: var(--shadow-sm);
  overflow: hidden;
  cursor: pointer;
  display: flex;
  transition: box-shadow 0.2s, transform 0.2s;
}
.proposal-card:hover {
  box-shadow: var(--shadow-md);
  transform: translateY(-2px);
}

.card-strip {
  width: 5px;
  min-height: 100%;
  flex-shrink: 0;
}
.strip-active { background: var(--primary); }
.strip-passed { background: var(--success); }
.strip-failed { background: #cbd5e1; }

.card-inner {
  padding: 18px 20px;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.proposal-id {
  font-size: 12px;
  font-weight: 700;
  color: var(--text-muted);
  font-family: monospace;
}
.proposal-title {
  font-size: 1.05rem;
  font-weight: 700;
  color: var(--text-main);
  margin: 0;
  line-height: 1.3;
}
.proposal-desc {
  font-size: 0.875rem;
  color: var(--text-muted);
  margin: 0;
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.meta-row {
  display: flex;
  gap: 12px;
}
.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-muted);
}

/* Vote bar */
.vote-bar-section { margin-top: 4px; }
.vote-labels {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  font-weight: 600;
  margin-bottom: 6px;
}
.yes-label { color: var(--success); }
.no-label { color: var(--danger); }
.percentage { color: var(--text-muted); }

.vote-track {
  height: 8px;
  background: #fee2e2;
  border-radius: 100px;
  overflow: hidden;
  position: relative;
}
.vote-fill {
  height: 100%;
  background: var(--success);
  border-radius: 100px;
  transition: width 0.5s ease;
}
.threshold-line {
  position: absolute;
  top: 0;
  left: 50%;
  width: 2px;
  height: 100%;
  background: rgba(255,255,255,0.8);
}

/* Actions */
.card-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 4px;
}
.detail-btn {
  margin-left: auto !important;
  color: var(--primary) !important;
  font-size: 12px !important;
}

/* Dialog */
.detail-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.detail-id {
  font-size: 13px;
  color: var(--text-muted);
  font-family: monospace;
}
.detail-title {
  font-size: 1.4rem;
  font-weight: 700;
  margin: 0 0 12px 0;
  color: var(--text-main);
}
.detail-desc {
  color: var(--text-muted);
  line-height: 1.6;
  margin: 0 0 20px 0;
}
.detail-meta { margin-bottom: 20px; }
.detail-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.vote-hint {
  font-size: 12px;
  color: var(--text-muted);
}

/* Category Tabs Styling */
.tabs-container {
  margin-bottom: 24px;
  background: var(--bg-card);
  border-radius: 12px;
  padding: 0 16px;
  border: 1px solid var(--border-color);
  box-shadow: var(--shadow-sm);
}
.custom-tabs :deep(.el-tabs__header) {
  margin: 0;
}
.custom-tabs :deep(.el-tabs__item) {
  font-family: 'Outfit', sans-serif;
  font-weight: 600;
  height: 48px;
  line-height: 48px;
  color: var(--text-muted);
}
.custom-tabs :deep(.el-tabs__item:hover) {
  color: var(--primary);
}
.custom-tabs :deep(.el-tabs__item.is-active) {
  color: var(--primary) !important;
}
.custom-tabs :deep(.el-tabs__active-bar) {
  background-color: var(--primary) !important;
  height: 3px;
  border-radius: 2px;
}
.custom-tabs :deep(.el-tabs__nav-wrap::after) {
  display: none;
}

/* Hidden votes styling */
.hidden-votes-placeholder {
  margin-top: 8px;
  padding: 10px;
  background: rgba(245, 158, 11, 0.05); /* warm orange tint */
  border: 1px dashed rgba(245, 158, 11, 0.3);
  border-radius: 8px;
  display: flex;
  justify-content: center;
  align-items: center;
}
.hidden-votes-badge {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #d97706; /* amber-600 */
  font-weight: 600;
}
.detail-hidden-votes-placeholder {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #d97706;
  font-weight: 500;
  padding: 8px 0;
  line-height: 1.4;
}
.detail-hidden-votes-placeholder .warning-icon {
  font-size: 16px;
  flex-shrink: 0;
}

/* Vote Records Section */
.vote-records-section {
  margin-top: 24px;
  margin-bottom: 24px;
  background: var(--bg-main);
  border-radius: 8px;
  padding: 16px;
  border: 1px solid var(--border-color);
}
.vote-records-section h3 {
  font-size: 1rem;
  font-weight: 600;
  margin: 0 0 12px 0;
  color: var(--text-main);
}
.records-loading, .records-empty, .records-error {
  padding: 20px 0;
}
.voter-address {
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
  font-size: 12px;
  color: var(--text-main);
}
.voter-username {
  font-weight: 600;
  color: var(--primary);
}
</style>
