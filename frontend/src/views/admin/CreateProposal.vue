<template>
  <div class="admin-page fade-in">
    <div class="page-header">
      <div>
        <h1 class="page-title">发起新提案</h1>
        <p class="page-subtitle">填写提案信息，发布至区块链，让社区成员参与投票。</p>
      </div>
    </div>

    <div class="form-container">
      <el-card class="admin-card" shadow="never">
        <template #header>
          <div class="card-header-row">
            <div class="card-header-icon proposal-icon">
              <el-icon><DocumentAdd /></el-icon>
            </div>
            <div>
              <h3 class="card-title">填写提案表单</h3>
              <p class="card-subtitle">提案发布后无法修改，请谨慎填写</p>
            </div>
          </div>
        </template>

        <el-form :model="proposalForm" label-position="top" class="proposal-form">
          <el-form-item label="提案标题" required>
            <el-input
              v-model="proposalForm.title"
              placeholder="输入简明扼要的提案标题"
              size="large"
              clearable
            />
          </el-form-item>

          <el-form-item label="提案描述" required>
            <el-input
              v-model="proposalForm.description"
              type="textarea"
              :rows="6"
              placeholder="详细描述提案内容、背景、预期目标..."
              resize="none"
            />
          </el-form-item>

          <el-form-item label="截止日期" required>
            <div class="duration-row">
              <el-date-picker
                v-model="proposalForm.deadline"
                type="datetime"
                placeholder="选择投票截止时间"
                format="YYYY-MM-DD HH:mm:ss"
                value-format="x"
                size="large"
                style="width: 240px"
                :disabled-date="disabledDate"
              />
              <span class="block-estimate-text" v-if="proposalForm.deadline">
                预计折合约 <strong class="highlight-block">{{ calculateEstimatedBlocks() }}</strong> 个区块
              </span>
              <div class="duration-presets">
                <el-button
                  v-for="preset in deadlinePresets"
                  :key="preset.label"
                  size="small"
                  plain
                  round
                  @click="setDeadlinePreset(preset.value)"
                  :type="isPresetSelected(preset.value) ? 'primary' : 'default'"
                >
                  {{ preset.label }}
                </el-button>
              </div>
            </div>
            <div class="form-hint">
              <el-icon><InfoFilled /></el-icon>
              投票截止日期在底层以时间戳（秒）计算；区块估算基于以太坊标准出块速度（12秒/区块）。
            </div>
          </el-form-item>

          <el-form-item label="票数可见性">
            <div class="hide-votes-container">
              <el-switch
                v-model="proposalForm.hideVotes"
                active-text="截止后公开 (投票进行时隐藏票数，管理员除外)"
                inactive-text="实时公开 (所有人可实时查看票数)"
                style="--el-switch-on-color: var(--warning); --el-switch-off-color: var(--primary)"
              />
            </div>
            <div class="form-hint">
              <el-icon><InfoFilled /></el-icon>
              开启后，普通用户在投票截止前无法查看当前的赞成数与反对数。管理员可随时查看真实票数。
            </div>
          </el-form-item>

          <el-form-item label="投票匿名性">
            <div class="anonymous-container">
              <el-switch
                v-model="proposalForm.isAnonymous"
                active-text="匿名 (永远不公开投票人信息)"
                inactive-text="实名 (投票截止后公开投票人信息)"
                style="--el-switch-on-color: var(--warning); --el-switch-off-color: var(--primary)"
              />
            </div>
            <div class="form-hint">
              <el-icon><InfoFilled /></el-icon>
              实名投票仅在投票截止后对普通用户公开投票人列表。匿名投票永远不公开。管理员可随时查看。
            </div>
          </el-form-item>

          <el-button
            type="primary"
            size="large"
            class="submit-btn"
            :loading="isCreating"
            @click="createProposal"
          >
            <el-icon class="el-icon--left"><Upload /></el-icon>
            发布提案至区块链
          </el-button>
        </el-form>

        <!-- Recent Tx -->
        <transition name="fade">
          <div v-if="lastTxHash" class="tx-result">
            <el-icon><CircleCheckFilled /></el-icon>
            <div>
              <div class="tx-label">交易已提交</div>
              <code class="tx-hash">{{ lastTxHash }}</code>
            </div>
          </div>
        </transition>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'
import {
  DocumentAdd, InfoFilled, CircleCheckFilled, Upload
} from '@element-plus/icons-vue'

const isCreating = ref(false)
const lastTxHash = ref('')
const proposalForm = reactive({
  title: '',
  description: '',
  deadline: new Date(Date.now() + 60 * 60 * 1000),
  hideVotes: false,
  isAnonymous: false
})

const deadlinePresets = [
  { label: '10 分钟后', value: 10 * 60 * 1000 },
  { label: '30 分钟后', value: 30 * 60 * 1000 },
  { label: '1 小时后', value: 60 * 60 * 1000 },
  { label: '1 天后', value: 24 * 60 * 60 * 1000 },
]

const setDeadlinePreset = (ms) => {
  proposalForm.deadline = new Date(Date.now() + ms)
}

const getDeadlineTime = () => {
  if (!proposalForm.deadline) return 0
  if (proposalForm.deadline instanceof Date) {
    return proposalForm.deadline.getTime()
  }
  return parseInt(proposalForm.deadline)
}

const isPresetSelected = (ms) => {
  const time = getDeadlineTime()
  if (time <= 0) return false
  const diff = time - Date.now()
  return Math.abs(diff - ms) < 5000
}

const calculateEstimatedBlocks = () => {
  const time = getDeadlineTime()
  if (time <= 0) return 0
  const diffMs = time - Date.now()
  if (diffMs <= 0) return 0
  return Math.round((diffMs / 1000) / 12)
}

const disabledDate = (time) => {
  // Disable past dates, allow today and future
  return time.getTime() < Date.now() - 8.64e7
}

const createProposal = async () => {
  if (!proposalForm.title.trim() || !proposalForm.description.trim()) {
    ElMessage.warning('请填写完整的提案标题和描述')
    return
  }
  if (!proposalForm.deadline) {
    ElMessage.warning('请选择投票截止时间')
    return
  }
  isCreating.value = true
  lastTxHash.value = ''
  try {
    const formData = new URLSearchParams()
    formData.append('title', proposalForm.title.trim())
    formData.append('description', proposalForm.description.trim())
    formData.append('hideVotes', proposalForm.hideVotes ? "true" : "false")
    formData.append('isAnonymous', proposalForm.isAnonymous ? "true" : "false")
    
    let deadlineVal = ""
    if (proposalForm.deadline instanceof Date) {
      deadlineVal = proposalForm.deadline.getTime().toString()
    } else if (proposalForm.deadline) {
      deadlineVal = proposalForm.deadline.toString()
    }
    formData.append('deadline', deadlineVal)

    const res = await axios.post('http://127.0.0.1:8080/api/v1/proposals', formData)
    if (res.data.code === 200) {
      ElMessage.success('提案已成功发布！交易正在链上打包...')
      lastTxHash.value = res.data.txHash || '(等待链上确认)'
      proposalForm.title = ''
      proposalForm.description = ''
      proposalForm.deadline = new Date(Date.now() + 60 * 60 * 1000)
      proposalForm.hideVotes = false
      proposalForm.isAnonymous = false
    } else {
      ElMessage.error(res.data.message || '发布失败')
    }
  } catch (e) {
    ElMessage.error('发布失败: ' + (e.response?.data?.message || e.message))
  } finally {
    isCreating.value = false
  }
}
</script>

<style scoped>
.admin-page {
  max-width: 1100px;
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

.form-container {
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

.proposal-icon {
  background: rgba(139, 92, 246, 0.1);
  color: var(--primary);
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

.proposal-form {
  display: flex;
  flex-direction: column;
}

.duration-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.duration-presets {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.form-hint {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--text-muted);
  margin-top: 6px;
}

.submit-btn {
  width: 100%;
  margin-top: 24px;
  font-weight: 700;
  height: 44px;
}

.tx-result {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-top: 16px;
  padding: 12px 16px;
  background: rgba(16, 185, 129, 0.06);
  border: 1px solid rgba(16, 185, 129, 0.2);
  border-radius: 8px;
  color: var(--success);
  font-size: 13px;
}

.tx-label {
  font-weight: 600;
}

.tx-hash {
  display: block;
  font-size: 11px;
  color: var(--text-muted);
  word-break: break-all;
  margin-top: 2px;
}

/* Fade transition */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.block-estimate-text {
  font-size: 13px;
  color: var(--text-muted);
  margin-left: 8px;
}

.highlight-block {
  color: var(--primary);
  font-size: 15px;
}
</style>
