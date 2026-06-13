<template>
  <el-config-provider namespace="el">
    <!-- Login page: no shell -->
    <template v-if="route.path === '/login'">
      <router-view v-slot="{ Component }">
        <transition name="fade-slide" mode="out-in">
          <component :is="Component" :key="$route.path" />
        </transition>
      </router-view>
    </template>

    <!-- Main layout -->
    <el-container v-else class="app-layout">
      <!-- Sidebar -->
      <el-aside :width="isCollapse ? '64px' : '220px'" class="app-sidebar">
        <div class="sidebar-logo">
          <div class="logo-icon">NV</div>
          <transition name="fade-slide">
            <span v-if="!isCollapse" class="logo-text">NovaVote</span>
          </transition>
        </div>

        <el-menu
          :default-active="route.path"
          router
          :collapse="isCollapse"
          :collapse-transition="false"
        >
          <el-menu-item index="/">
            <el-icon><Reading /></el-icon>
            <template #title>提案大厅</template>
          </el-menu-item>

          <el-menu-item index="/profile">
            <el-icon><User /></el-icon>
            <template #title>个人中心</template>
          </el-menu-item>

          <!-- Admin menu items -->
          <template v-if="isAdmin">
            <el-menu-item index="/admin/create">
              <el-icon><DocumentAdd /></el-icon>
              <template #title>发起提案</template>
            </el-menu-item>

            <el-menu-item index="/admin/whitelist">
              <el-icon><UserFilled /></el-icon>
              <template #title>白名单管理</template>
            </el-menu-item>

            <el-menu-item index="/admin/proposals">
              <el-icon><List /></el-icon>
              <template #title>提案管理</template>
            </el-menu-item>

            <el-menu-item index="/admin/users">
              <el-icon><Avatar /></el-icon>
              <template #title>用户管理</template>
            </el-menu-item>
          </template>
        </el-menu>
      </el-aside>

      <!-- Main -->
      <el-container class="main-wrapper">
        <!-- Header -->
        <el-header class="app-header">
          <div class="header-left">
            <el-button
              text
              class="collapse-btn-header"
              @click="isCollapse = !isCollapse"
              :icon="isCollapse ? Expand : Fold"
            />
            <span class="header-platform-title">NovaVote 分布式决策与可信社区投票治理平台</span>
          </div>

          <div class="header-right">
            <!-- Current block number -->
            <div class="block-badge" v-if="blockNumber > 0">
              <el-icon><DataLine /></el-icon>
              <span>区块 #{{ blockNumber }}</span>
            </div>

            <!-- User badge -->
            <div class="user-badge">
              <el-tag v-if="isAdmin" type="danger" effect="light" round>管理员</el-tag>
              <el-tag v-else type="success" effect="light" round>投票人</el-tag>
              <span class="username">{{ username }}</span>
            </div>

            <el-button
              type="default"
              round
              size="small"
              @click="logout"
              :icon="SwitchButton"
            >
              退出
            </el-button>
          </div>
        </el-header>

        <!-- Page content -->
        <el-main class="app-main">
          <router-view v-slot="{ Component }">
            <transition name="fade-slide" mode="out-in">
              <component :is="Component" :key="$route.path" />
            </transition>
          </router-view>
        </el-main>
      </el-container>
    </el-container>
  </el-config-provider>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Reading, DocumentAdd, UserFilled, List, Expand, Fold, DataLine, SwitchButton, User, Avatar
} from '@element-plus/icons-vue'
import axios from 'axios'

const route = useRoute()
const router = useRouter()

const isCollapse = ref(false)
const username = ref('')
const isAdmin = ref(false)
const blockNumber = ref(0)

const loadAuth = () => {
  username.value = localStorage.getItem('username') || ''
  isAdmin.value = localStorage.getItem('isAdmin') === 'true'
}

const logout = () => {
  localStorage.clear()
  ElMessage.success('已退出登录')
  router.push('/login')
}

// Poll current block from backend
let blockTimer = null
const fetchBlock = async () => {
  try {
    const res = await axios.get('http://127.0.0.1:8080/api/v1/block')
    if (res.data.code === 200) blockNumber.value = res.data.block
  } catch {}
}

const checkResize = () => {
  isCollapse.value = window.innerWidth < 1200
}

watch(() => route.path, () => { if (route.path !== '/login') loadAuth() })

onMounted(() => {
  checkResize()
  window.addEventListener('resize', checkResize)
  window.addEventListener('auth-change', loadAuth)
  loadAuth()
  fetchBlock()
  blockTimer = setInterval(fetchBlock, 5000)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', checkResize)
  window.removeEventListener('auth-change', loadAuth)
  clearInterval(blockTimer)
})
</script>

<style scoped>
/* ===== Layout ===== */
.app-layout {
  height: 100vh;
  overflow: hidden;
  background: var(--bg-color);
}

/* ===== Sidebar ===== */
.app-sidebar {
  background: var(--bg-sidebar);
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  transition: width 0.25s ease;
  overflow: hidden;
}

.sidebar-logo {
  height: 60px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 16px;
  border-bottom: 1px solid var(--border-color);
  overflow: hidden;
}

.logo-icon {
  width: 32px;
  height: 32px;
  min-width: 32px;
  background: linear-gradient(135deg, #a78bfa, #7c3aed);
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-weight: 800;
  font-size: 12px;
  font-family: 'Outfit', sans-serif;
}

.logo-text {
  font-size: 18px;
  font-weight: 800;
  color: var(--primary-dark);
  font-family: 'Outfit', sans-serif;
  white-space: nowrap;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
  min-width: 0;
}

.collapse-btn-header {
  font-size: 18px !important;
  color: var(--text-muted) !important;
  padding: 8px !important;
  height: 36px !important;
  width: 36px !important;
}
.collapse-btn-header:hover {
  background-color: #f1f5f9 !important;
  border-radius: 6px !important;
}

.header-platform-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-family: 'Outfit', sans-serif;
}

/* ===== Header ===== */
.app-header {
  height: 60px !important;
  background: var(--bg-card);
  border-bottom: 1px solid var(--border-color);
  display: flex;
  align-items: center;
  padding: 0 24px;
  gap: 16px;
  box-shadow: var(--shadow-sm);
}

.header-title {
  flex: 1;
}

.current-page-name {
  font-size: 16px;
  font-weight: 700;
  color: var(--text-main);
  font-family: 'Outfit', sans-serif;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.block-badge {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-muted);
  background: #f1f5f9;
  padding: 4px 10px;
  border-radius: 20px;
  border: 1px solid var(--border-color);
}

.user-badge {
  display: flex;
  align-items: center;
  gap: 8px;
}

.username {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

/* ===== Main ===== */
.main-wrapper {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.app-main {
  flex: 1;
  overflow-y: auto;
  padding: 28px;
  background: var(--bg-color);
}

/* ===== Transitions ===== */
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}
.fade-slide-enter-from {
  opacity: 0;
  transform: translateY(12px);
}
.fade-slide-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}
</style>
