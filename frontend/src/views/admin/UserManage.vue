<template>
  <div class="admin-page fade-in">
    <div class="page-header">
      <div>
        <h1 class="page-title">用户管理</h1>
        <p class="page-subtitle">添加或删除系统用户，并为其分配角色与以太坊地址。</p>
      </div>
    </div>

    <div class="user-container">
      <el-card class="admin-card" shadow="never">
        <template #header>
          <div class="card-header-row">
            <div class="card-header-icon user-icon">
              <el-icon><Avatar /></el-icon>
            </div>
            <div>
              <h3 class="card-title">新增系统用户</h3>
              <p class="card-subtitle">录入新用户的账号、密码、以太坊地址和角色</p>
            </div>
          </div>
        </template>

        <el-form :model="userForm" label-position="top" class="user-form">
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="用户名" required>
                <el-input
                  v-model="userForm.username"
                  placeholder="输入登录用户名"
                  size="large"
                  clearable
                />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="登录密码" required>
                <el-input
                  v-model="userForm.password"
                  placeholder="输入登录密码"
                  size="large"
                  type="password"
                  show-password
                  clearable
                />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="16">
              <el-form-item label="以太坊地址 (留空则系统自动生成密钥对)">
                <el-input
                  v-model="userForm.ethAddress"
                  placeholder="输入以太坊地址（0x...），留空则自动生成"
                  size="large"
                  clearable
                >
                  <template #prefix>
                    <el-icon><Wallet /></el-icon>
                  </template>
                </el-input>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="用户角色" required>
                <el-select v-model="userForm.role" placeholder="选择角色" size="large" style="width: 100%">
                  <el-option label="系统管理员" value="ADMIN" />
                  <el-option label="社区投票人" value="USER" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>

          <!-- Preset Ganache Addresses -->
          <div class="preset-section">
            <div class="preset-label">快捷选择测试地址：</div>
            <div class="preset-tags">
              <el-tag
                v-for="acc in ganacheAccounts"
                :key="acc.address"
                class="preset-tag"
                :type="acc.isAdmin ? 'danger' : 'info'"
                effect="light"
                round
                @click="userForm.ethAddress = acc.address"
              >
                {{ acc.label }}
              </el-tag>
            </div>
          </div>

          <el-button
            type="primary"
            size="large"
            class="submit-btn"
            :loading="isCreating"
            @click="addUser"
          >
            <el-icon class="el-icon--left"><Plus /></el-icon>
            创建用户账号
          </el-button>
        </el-form>

        <el-divider>当前系统用户（共 {{ users.length }} 人）</el-divider>

        <div v-if="loadingUsers" class="loading-state-sm">
          <el-skeleton :rows="3" animated />
        </div>
        <el-table v-else :data="users" stripe style="width: 100%">
          <el-table-column label="#" type="index" width="50" />
          <el-table-column prop="username" label="用户名" width="110" />
          <el-table-column prop="realName" label="姓名" width="110">
            <template #default="{ row }">
              <span>{{ row.realName || '-' }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="phone" label="手机号" width="140">
            <template #default="{ row }">
              <span>{{ row.phone || '-' }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="ethAddress" label="以太坊钱包地址">
            <template #default="{ row }">
              <code class="addr-code">{{ row.ethAddress }}</code>
            </template>
          </el-table-column>
          <el-table-column prop="role" label="角色" width="110" align="center">
            <template #default="{ row }">
              <el-tag :type="row.role === 'ADMIN' ? 'danger' : 'success'" size="small" effect="light">
                {{ row.role === 'ADMIN' ? '管理员' : '投票人' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100" align="center">
            <template #default="{ row }">
              <el-button
                v-if="row.username !== 'admin'"
                type="danger"
                size="small"
                text
                @click="confirmDelete(row)"
              >
                删除
              </el-button>
              <span v-else style="color: var(--text-muted); font-size: 11px">系统保护</span>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'
import {
  Avatar, Wallet, Plus
} from '@element-plus/icons-vue'

const users = ref([])
const loadingUsers = ref(false)
const isCreating = ref(false)

const userForm = reactive({
  username: '',
  password: '',
  ethAddress: '',
  role: 'USER'
})

const ganacheAccounts = [
  { label: '账户 6', address: '0x2191eF87E392377ec08E7c08Eb105Ef5448eCED5', isAdmin: false },
  { label: '账户 7', address: '0x0F4F2Ac550A1b4e2280d04c21cEa7EBD822934b5', isAdmin: false },
  { label: '账户 8', address: '0x6330A553Fc93768F612722BB8c2eC78aC90B3bbc', isAdmin: false },
  { label: '账户 9', address: '0x5AEDA56215b167893e80B4fE645BA6d5Bab767DE', isAdmin: false },
]

const fetchUsers = async () => {
  loadingUsers.value = true
  try {
    const res = await axios.get('http://127.0.0.1:8080/api/v1/auth/users')
    if (res.data.code === 200) {
      users.value = res.data.data || []
    } else {
      ElMessage.error(res.data.message || '获取用户列表失败')
    }
  } catch (e) {
    ElMessage.error('无法获取用户列表，网关可能未启动')
  } finally {
    loadingUsers.value = false
  }
}

const addUser = async () => {
  const uname = userForm.username.trim()
  const pwd = userForm.password.trim()
  const addr = userForm.ethAddress.trim()

  if (!uname || !pwd) {
    ElMessage.warning('请填写用户名和密码')
    return
  }

  if (addr && (!addr.startsWith('0x') || addr.length !== 42)) {
    ElMessage.warning('请输入有效的以太坊地址（42位，0x开头）')
    return
  }

  isCreating.value = true
  try {
    const formData = new URLSearchParams()
    formData.append('username', uname)
    formData.append('password', pwd)
    formData.append('ethAddress', addr)
    formData.append('role', userForm.role)

    const res = await axios.post('http://127.0.0.1:8080/api/v1/auth/users', formData)
    if (res.data.code === 200) {
      if (res.data.data && res.data.data.generated) {
        ElMessageBox.alert(
          `用户创建成功！系统自动生成的以太坊地址为：<br/><br/><code style="background:#f1f5f9;padding:6px 10px;border-radius:6px;word-break:break-all;display:block;font-family:monospace;font-size:12px;color:var(--text-main);border:1px solid var(--border-color);">${res.data.data.ethAddress}</code><br/>请注意：该地址的私钥已安全保存在数据库中。请前往<b>白名单管理</b>为该地址分配投票权。`,
          '钱包自动生成成功',
          { dangerouslyUseHTMLString: true, confirmButtonText: '我知道了' }
        )
      } else {
        ElMessage.success('用户创建成功！')
      }
      userForm.username = ''
      userForm.password = ''
      userForm.ethAddress = ''
      userForm.role = 'USER'
      fetchUsers()
    } else {
      ElMessage.error(res.data.message || '用户创建失败')
    }
  } catch (e) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    isCreating.value = false
  }
}

const confirmDelete = (row) => {
  ElMessageBox.confirm(
    `确定要删除用户 "${row.username}" 吗？此操作不可逆。`,
    '系统确认',
    {
      confirmButtonText: '确定删除',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(async () => {
    try {
      const res = await axios.delete(`http://127.0.0.1:8080/api/v1/auth/users/${row.id}`)
      if (res.data.code === 200) {
        ElMessage.success('删除成功')
        fetchUsers()
      } else {
        ElMessage.error(res.data.message || '删除失败')
      }
    } catch (e) {
      ElMessage.error('删除失败: ' + (e.response?.data?.message || e.message))
    }
  }).catch(() => {})
}

onMounted(() => {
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

.user-container {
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

.user-icon {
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

.user-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.preset-section {
  margin-bottom: 16px;
  margin-top: 8px;
}

.preset-label {
  font-size: 12px;
  color: var(--text-muted);
  margin-bottom: 8px;
}

.preset-tags {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.preset-tag {
  cursor: pointer;
}

.submit-btn {
  width: 100%;
  margin-top: 12px;
  font-weight: 700;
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
