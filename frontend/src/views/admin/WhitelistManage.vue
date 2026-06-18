<template>
  <div class="admin-page fade-in">
    <div class="page-header">
      <div>
        <h1 class="page-title">白名单管理</h1>
        <p class="page-subtitle">添加或移除投票人地址，只有白名单内的合格投票人能参与投票。</p>
      </div>
    </div>

    <div class="whitelist-container">
      <el-card class="admin-card" shadow="never">
        <template #header>
          <div class="card-header-row">
            <div class="card-header-icon voter-icon">
              <el-icon><UserFilled /></el-icon>
            </div>
            <div>
              <h3 class="card-title">白名单操作</h3>
              <p class="card-subtitle">录入合格的投票人以太坊地址</p>
            </div>
          </div>
        </template>

        <div class="whitelist-input-row">
          <el-select
            v-model="voterAddress"
            placeholder="选择已注册用户或输入以太坊地址（0x...）"
            size="large"
            clearable
            filterable
            allow-create
            default-first-option
            style="width: 100%"
          >
            <template #prefix>
              <el-icon><Wallet /></el-icon>
            </template>
            <el-option
              v-for="user in users"
              :key="user.ethAddress"
              :label="`${user.username} (${user.ethAddress})`"
              :value="user.ethAddress"
            >
              <span style="float: left; font-weight: bold">{{ user.username }}</span>
              <span style="float: right; color: var(--text-muted); font-size: 12px">{{ user.ethAddress }}</span>
            </el-option>
          </el-select>
        </div>


        <div class="action-btns">
          <el-button
            type="success"
            size="large"
            :loading="isManaging === 'add'"
            @click="manageVoter('add')"
            style="flex: 1"
          >
            <el-icon class="el-icon--left"><Plus /></el-icon>
            添加到白名单
          </el-button>
          <el-button
            type="danger"
            size="large"
            plain
            :loading="isManaging === 'remove'"
            @click="manageVoter('remove')"
            style="flex: 1"
          >
            <el-icon class="el-icon--left"><Minus /></el-icon>
            从白名单移除
          </el-button>
        </div>

        <el-divider>当前白名单（{{ activeWhitelist.length }} 人）</el-divider>

        <div v-if="loadingWhitelist" class="loading-state-sm">
          <el-skeleton :rows="3" animated />
        </div>
        <el-table v-else :data="activeWhitelist" stripe style="width: 100%">
          <el-table-column label="#" type="index" width="50" />
          <el-table-column prop="address" label="钱包地址">
            <template #default="{ row }">
              <code class="addr-code">{{ row.address }}</code>
            </template>
          </el-table-column>
          <el-table-column label="对应用户" width="180" align="center">
            <template #default="{ row }">
              <el-tag v-if="getUserForAddress(row.address) !== '-'" type="info" size="small" effect="plain" round>
                {{ getUserForAddress(row.address) }}
              </el-tag>
              <span v-else style="color: var(--text-muted); font-size: 13px">-</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="100" align="center">
            <template #default="{ row }">
              <el-tag :type="row.isActive ? 'success' : 'info'" size="small" effect="light">
                {{ row.isActive ? '有效' : '已移除' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100" align="center">
            <template #default="{ row }">
              <el-button
                v-if="row.isActive"
                type="danger"
                size="small"
                text
                @click="voterAddress = row.address; manageVoter('remove')"
              >
                移除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'
import {
  UserFilled, Wallet, Plus, Minus
} from '@element-plus/icons-vue'

const voterAddress = ref('')
const isManaging = ref('')
const whitelist = ref([])
const activeWhitelist = computed(() => whitelist.value.filter(w => w.isActive))
const loadingWhitelist = ref(false)
const users = ref([])

const fetchUsers = async () => {
  try {
    const res = await axios.get('http://127.0.0.1:8080/api/v1/auth/users')
    if (res.data.code === 200) {
      users.value = res.data.data || []
    }
  } catch (e) {
    console.error('无法获取用户列表', e)
  }
}

const getUserForAddress = (address) => {
  if (!address) return '-'
  const user = users.value.find(u => u.ethAddress?.toLowerCase() === address.toLowerCase())
  return user ? user.username : '-'
}



const fetchWhitelist = async () => {
  loadingWhitelist.value = true
  try {
    const res = await axios.get('http://127.0.0.1:8080/api/v1/whitelist')
    if (res.data.code === 200) whitelist.value = res.data.data || []
  } catch (e) {
    console.error('无法获取白名单', e)
  } finally {
    loadingWhitelist.value = false
  }
}

const manageVoter = async (action) => {
  const addr = voterAddress.value.trim()
  if (!addr.startsWith('0x') || addr.length !== 42) {
    ElMessage.warning('请输入有效的以太坊地址（42位，0x开头）')
    return
  }
  isManaging.value = action
  try {
    const formData = new URLSearchParams()
    formData.append('address', addr)
    const endpoint = action === 'add' ? '/api/v1/whitelist/add' : '/api/v1/whitelist/remove'
    const res = await axios.post(`http://127.0.0.1:8080${endpoint}`, formData)
    if (res.data.code === 200) {
      ElMessage.success(action === 'add' ? `已将 ${addr.slice(0, 10)}... 加入白名单` : `已将 ${addr.slice(0, 10)}... 移出白名单`)
      voterAddress.value = ''
      fetchWhitelist()
    } else {
      ElMessage.error(res.data.message || '操作失败')
    }
  } catch (e) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    isManaging.value = ''
  }
}

onMounted(() => {
  fetchWhitelist()
  fetchUsers()
})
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

.whitelist-container {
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

.voter-icon {
  background: rgba(16, 185, 129, 0.1);
  color: var(--success);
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

.whitelist-input-row {
  margin-bottom: 14px;
}


.action-btns {
  display: flex;
  gap: 10px;
  margin-bottom: 0;
}

.loading-state-sm {
  padding: 20px 0;
}

.addr-code {
  font-family: monospace;
  font-size: 12px;
  color: var(--text-muted);
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 4px;
}
</style>
