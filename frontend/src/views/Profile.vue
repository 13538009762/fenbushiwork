<template>
  <div class="profile-page fade-in">
    <div class="page-header">
      <div>
        <h1 class="page-title">个人中心</h1>
        <p class="page-subtitle">查看或修改您的账户信息、绑定的以太坊地址和登录密码。</p>
      </div>
    </div>

    <div class="profile-container">
      <el-card class="profile-card" shadow="never">
        <template #header>
          <div class="card-header-row">
            <div class="card-header-icon profile-icon">
              <el-icon><User /></el-icon>
            </div>
            <div>
              <h3 class="card-title">基本信息</h3>
              <p class="card-subtitle">请妥善管理您的以太坊钱包地址及登录密码</p>
            </div>
          </div>
        </template>

        <el-form :model="profileForm" label-position="top" class="profile-form">
          <el-form-item label="用户名 (Username)" required>
            <el-input v-model="profileForm.username" placeholder="请输入用户名" size="large">
              <template #prefix>
                <el-icon><User /></el-icon>
              </template>
            </el-input>
          </el-form-item>

          <el-form-item label="当前角色">
            <div>
              <el-tag :type="profileForm.role === 'ADMIN' ? 'danger' : 'success'" size="large" effect="dark" round>
                {{ profileForm.role === 'ADMIN' ? '系统管理员' : '社区投票人' }}
              </el-tag>
            </div>
          </el-form-item>

          <el-form-item label="姓名 (可选)">
            <el-input v-model="profileForm.realName" placeholder="请输入您的真实姓名" size="large">
              <template #prefix>
                <el-icon><UserFilled /></el-icon>
              </template>
            </el-input>
          </el-form-item>

          <el-form-item label="手机号 (可选)">
            <el-input v-model="profileForm.phone" placeholder="请输入您的手机号" size="large">
              <template #prefix>
                <el-icon><Phone /></el-icon>
              </template>
            </el-input>
          </el-form-item>

          <el-form-item label="绑定以太坊钱包地址 (Eth Address)" required>
            <el-input
              v-model="profileForm.ethAddress"
              placeholder="请输入 42 位以太坊钱包地址（0x...）"
              size="large"
              clearable
            >
              <template #prefix>
                <el-icon><Wallet /></el-icon>
              </template>
            </el-input>
            <div class="form-tip">
              重要提示：请确保填写的地址已被管理员录入投票人白名单中，否则将无法在大厅参与投票。
            </div>
          </el-form-item>

          <el-form-item label="新登录密码 (留空表示不修改)">
            <el-input
              v-model="profileForm.password"
              placeholder="请输入新密码"
              size="large"
              type="password"
              show-password
              clearable
            >
              <template #prefix>
                <el-icon><Lock /></el-icon>
              </template>
            </el-input>
          </el-form-item>

          <el-form-item label="确认新密码" v-if="profileForm.password">
            <el-input
              v-model="profileForm.confirmPassword"
              placeholder="请再次输入新密码进行确认"
              size="large"
              type="password"
              show-password
              clearable
            >
              <template #prefix>
                <el-icon><Lock /></el-icon>
              </template>
            </el-input>
          </el-form-item>

          <el-button
            type="primary"
            size="large"
            class="save-btn"
            :loading="isSaving"
            @click="saveProfile"
          >
            保存个人修改
          </el-button>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { User, Wallet, Lock, UserFilled, Phone } from '@element-plus/icons-vue'
import axios from 'axios'

const isSaving = ref(false)
const profileForm = reactive({
  username: '',
  role: '',
  ethAddress: '',
  realName: '',
  phone: '',
  password: '',
  confirmPassword: ''
})

const loadProfile = () => {
  profileForm.username = localStorage.getItem('username') || ''
  profileForm.role = localStorage.getItem('isAdmin') === 'true' ? 'ADMIN' : 'USER'
  profileForm.ethAddress = localStorage.getItem('address') || ''
  profileForm.realName = localStorage.getItem('realName') || ''
  profileForm.phone = localStorage.getItem('phone') || ''
  profileForm.password = ''
  profileForm.confirmPassword = ''
}

const saveProfile = async () => {
  const uname = profileForm.username.trim()
  const addr = profileForm.ethAddress.trim()
  const pwd = profileForm.password.trim()
  const confPwd = profileForm.confirmPassword.trim()

  if (!uname) {
    ElMessage.warning('用户名不能为空')
    return
  }

  if (!addr) {
    ElMessage.warning('以太坊钱包地址不能为空')
    return
  }

  if (!addr.startsWith('0x') || addr.length !== 42) {
    ElMessage.warning('请输入有效的以太坊地址（42位，0x开头）')
    return
  }

  if (pwd) {
    if (pwd.length < 4) {
      ElMessage.warning('密码长度不能少于4位')
      return
    }
    if (pwd !== confPwd) {
      ElMessage.warning('两次输入的新密码不一致')
      return
    }
  }

  isSaving.value = true
  try {
    const oldUsername = localStorage.getItem('username') || ''
    const formData = new URLSearchParams()
    formData.append('username', oldUsername)
    formData.append('newUsername', uname)
    formData.append('ethAddress', addr)
    formData.append('realName', profileForm.realName.trim())
    formData.append('phone', profileForm.phone.trim())
    if (pwd) {
      formData.append('password', pwd)
    }

    const res = await axios.post('http://127.0.0.1:8080/api/v1/auth/profile/update', formData)
    if (res.data.code === 200) {
      ElMessage.success('个人信息更新成功！')
      localStorage.setItem('username', uname)
      localStorage.setItem('address', addr)
      localStorage.setItem('realName', profileForm.realName.trim())
      localStorage.setItem('phone', profileForm.phone.trim())
      if (res.data.token) {
        localStorage.setItem('token', res.data.token)
      }
      window.dispatchEvent(new CustomEvent('auth-change'))
      
      // If password was changed, we recommend logging in again or just resetting form
      profileForm.password = ''
      profileForm.confirmPassword = ''
    } else {
      ElMessage.error(res.data.message || '保存失败')
    }
  } catch (e) {
    ElMessage.error('保存失败: ' + (e.response?.data?.message || e.message))
  } finally {
    isSaving.value = false
  }
}

onMounted(() => {
  loadProfile()
})
</script>

<style scoped>
.profile-page {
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

.profile-container {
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

.profile-icon {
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

.profile-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-tip {
  font-size: 11px;
  color: var(--warning);
  margin-top: 4px;
  line-height: 1.4;
}

.save-btn {
  width: 100%;
  margin-top: 24px;
  font-weight: 700;
}
</style>
