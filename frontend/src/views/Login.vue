<template>
  <div class="login-container">
    <!-- Top Navigation -->
    <div class="top-nav">
      <div class="logo-section">
        <img src="/favicon.png" class="app-logo" alt="Logo" />
        <div class="logo-text">
          <span class="brand">NovaVote</span>
          <span class="divider">|</span>
          <span class="app-name">分布式社区提案投票系统</span>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="main-content">
      <!-- Left Hero Area -->
      <div class="hero-area">
        <div class="hero-content">
          <h1 class="hero-title">
            公开 · 透明 · <span class="text-gradient">不可抵赖</span>
          </h1>
          <p class="hero-subtitle">依托以太坊区块链与智能合约，我们致力于构建最公正、去中心化的社区治理平台。</p>

          <div class="feature-list">
            <div class="feature-item" v-for="(f, i) in features" :key="i">
              <div class="feature-icon" :style="{ background: f.bg }">
                <el-icon><component :is="f.icon" /></el-icon>
              </div>
              <div class="feature-info">
                <h3>{{ f.title }}</h3>
                <p>{{ f.desc }}</p>
              </div>
            </div>
          </div>

          <!-- Bottom Left Floating Card -->
          <div class="system-intro-card">
            <h3>下一代 DApp 架构</h3>
            <p>本系统采用先进的 Web2.5 混合架构，在确保区块链存证和智能合约自裁定的同时，为用户提供极其顺滑的传统账号密码无感知登录体验，兼顾安全与易用。</p>
          </div>
        </div>
      </div>

      <!-- Right Login Panel -->
      <div class="login-panel">
        <div class="login-glass-card">
          <transition name="form-fade" mode="out-in">
            <div v-if="mode === 'login'" key="login">
              <div class="card-header">
                <h2>欢迎回来</h2>
                <p>请输入您的用户名和密码以登录系统。</p>
              </div>

              <div class="login-tabs">
                <div class="tab-item active">账号密码登录</div>
              </div>

              <el-form class="login-form" @submit.prevent="submit">
                <el-form-item>
                  <el-input 
                    v-model="loginName" 
                    placeholder="请输入用户名 (如 admin 或 user1)" 
                    :prefix-icon="User"
                    size="large"
                  />
                </el-form-item>

                <el-form-item>
                  <el-input 
                    v-model="password" 
                    type="password" 
                    placeholder="请输入密码 (如 123456)" 
                    :prefix-icon="Lock"
                    size="large"
                    show-password
                  />
                </el-form-item>

                <div class="form-utils">
                  <el-checkbox v-model="rememberMe">记住我</el-checkbox>
                </div>

                <el-button type="primary" class="login-btn" :loading="loading" native-type="submit">
                  安全登录
                </el-button>

                <div class="register-footer">
                  <span>没有账号？</span>
                  <el-link class="purple-link" @click="mode = 'register'">立即注册</el-link>
                </div>
              </el-form>
            </div>

            <!-- Registration Form Section -->
            <div v-else key="register" class="register-section">
              <div class="card-header">
                <h2>注册新账号</h2>
                <p>请输入以下信息以创建新用户</p>
              </div>

              <el-form ref="regFormRef" :model="regForm" :rules="regRules" label-position="top" @submit.prevent="handleRegister">
                <el-form-item label="用户名" prop="username">
                  <el-input v-model="regForm.username" :prefix-icon="User" placeholder="请输入用户名" size="large" />
                  <div class="form-tip">用户名必须唯一且不可更改</div>
                </el-form-item>

                <el-form-item label="密码" prop="password">
                  <el-input v-model="regForm.password" type="password" show-password :prefix-icon="Lock" placeholder="请输入密码" size="large" />
                  <div class="form-tip">密码不少于6个字符</div>
                </el-form-item>

                <el-form-item label="以太坊地址 (可选)" prop="ethAddress">
                  <el-input v-model="regForm.ethAddress" :prefix-icon="Monitor" placeholder="留空系统将自动生成钱包对" size="large" />
                </el-form-item>

                <el-button type="primary" class="login-btn" :loading="loading" native-type="submit">
                  立即注册
                </el-button>

                <div class="register-footer">
                  <el-link type="info" @click="mode = 'login'">
                    返回登录
                  </el-link>
                </div>
              </el-form>
            </div>
          </transition>
        </div>
      </div>
    </div>

    <!-- Security Icons Right Bottom -->
    <div class="security-footer">
      <div class="security-badges">
        <div class="badge-item">
          <el-icon><Lock /></el-icon> 密码学安全
        </div>
        <div class="badge-item">
          <el-icon><Finished /></el-icon> 智能合约仲裁
        </div>
        <div class="badge-item">
          <el-icon><Bell /></el-icon> 链上数据存证
        </div>
      </div>
      <div class="copyright">
        &copy; 2026 NovaVote. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from "vue";
import { useRouter, useRoute } from "vue-router";
import { ElMessage } from "element-plus";
import axios from 'axios';
import { 
  User, Lock, Cpu, Finished, Connection, Monitor, Bell
} from "@element-plus/icons-vue";

const router = useRouter();
const route = useRoute();

const loginName = ref("");
const password = ref("");
const rememberMe = ref(false);
const loading = ref(false);

const mode = ref('login');
const regFormRef = ref(null);
const regForm = ref({
  username: '',
  password: '',
  ethAddress: ''
});

const regRules = computed(() => ({
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '长度在 3 到 20 个字符', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '只能包含字母、数字和下划线', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '长度在 6 到 20 个字符', trigger: 'blur' }
  ]
}));

const features = computed(() => [
  {
    icon: Cpu,
    title: "智能合约执行",
    desc: "所有提案进度和结果统计由合约完成，杜绝人为篡改。",
    bg: "rgba(167, 139, 250, 0.15)"
  },
  {
    icon: Finished,
    title: "多重签名验证",
    desc: "依托以太坊底层签名机制，投票记录永久留痕。",
    bg: "rgba(139, 92, 246, 0.15)"
  },
  {
    icon: Connection,
    title: "去中心化网络",
    desc: "所有关键数据上链存储，分布式网络保证高可用。",
    bg: "rgba(124, 58, 237, 0.15)"
  },
  {
    icon: Monitor,
    title: "无感知交互",
    desc: "极简 Web2 体验，后端代为上链，体验如丝般顺滑。",
    bg: "rgba(109, 40, 217, 0.15)"
  }
]);

async function submit() {
  if (!loginName.value || !password.value) {
    ElMessage.warning("请填写完整的用户名和密码");
    return;
  }
  loading.value = true;
  try {
    const formData = new URLSearchParams()
    formData.append('username', loginName.value.trim())
    formData.append('password', password.value)

    const response = await axios.post('http://127.0.0.1:8080/api/v1/auth/login', formData)
    if (response.data.code === 200) {
      localStorage.setItem('token', response.data.token)
      localStorage.setItem('username', loginName.value.trim())
      localStorage.setItem('address', response.data.address)
      localStorage.setItem('isAdmin', response.data.role === 'ADMIN' ? 'true' : 'false')
      localStorage.setItem('realName', response.data.realName || '')
      localStorage.setItem('phone', response.data.phone || '')
      
      ElMessage.success('登录成功')
      const r = (route.query.redirect) || "/";
      router.replace(r);
    } else {
      ElMessage.error(response.data.message)
    }
  } catch (err) {
    ElMessage.error(err.response?.data?.message || "网络错误，登录失败");
  } finally {
    loading.value = false;
  }
}

async function handleRegister() {
  if (!regFormRef.value) return;
  await regFormRef.value.validate(async (valid) => {
    if (!valid) {
      ElMessage.warning('请填写完整的注册信息');
      return;
    }
    loading.value = true;
    try {
      const formData = new URLSearchParams();
      formData.append('username', regForm.value.username);
      formData.append('password', regForm.value.password);
      formData.append('ethAddress', regForm.value.ethAddress);
      formData.append('role', 'USER');

      const response = await axios.post('http://127.0.0.1:8080/api/v1/auth/users', formData);
      if (response.data.code === 200) {
        ElMessage.success('注册成功，请登录');
        mode.value = 'login';
        regFormRef.value.resetFields();
      } else {
        ElMessage.error(response.data.message);
      }
    } catch (err) {
      ElMessage.error(err?.response?.data?.message || '注册失败');
    } finally {
      loading.value = false;
    }
  });
}
</script>

<style scoped>
.login-container {
  /* 🌟 Local Theme Override: Purple */
  --el-color-primary: #8b5cf6;
  --el-color-primary-light-3: #a78bfa;
  --el-color-primary-light-5: #c4b5fd;
  --el-color-primary-light-7: #ddd6fe;
  --el-color-primary-light-8: #ede9fe;
  --el-color-primary-light-9: #f5f3ff;
  --el-color-primary-dark-2: #7c3aed;

  width: 100vw;
  min-height: 100vh;
  background: #f8fafc url('/images/v1.png') no-repeat center center;
  background-size: cover;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  color: #1e293b;
  position: relative;
}

/* Top Nav */
.top-nav {
  padding: 32px 64px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  z-index: 10;
}

.logo-section {
  display: flex;
  align-items: center;
  gap: 12px;
}

.app-logo {
  width: 40px;
  height: 40px;
}

.brand {
  font-size: 26px;
  font-weight: 900;
  color: #8b5cf6;
  letter-spacing: -1px;
}

.divider {
  color: #cbd5e1;
  margin: 0 12px;
  font-weight: 300;
}

.app-name {
  font-size: 15px;
  color: #64748b;
  font-weight: 600;
}

/* Main Content */
.main-content {
  flex: 1;
  display: flex;
  padding: 0 80px;
  align-items: center;
  justify-content: space-between;
  max-width: 1600px;
  margin: 0 auto;
  width: 100%;
}

/* Left Area */
.hero-area {
  flex: 1;
  max-width: 600px;
  position: relative;
  transition: all 0.5s ease;
}

/* Add a subtle glow behind the text to separate it from the busy background */
.hero-area::before {
  content: "";
  position: absolute;
  top: -50px;
  left: -80px;
  right: -40px;
  bottom: -50px;
  /* Frosted glass effect specifically for the text area */
  background: linear-gradient(
    to right, 
    rgba(255, 255, 255, 0.8) 0%, 
    rgba(255, 255, 255, 0.5) 50%, 
    rgba(255, 255, 255, 0) 100%
  );
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  z-index: -1;
  pointer-events: none;
  border-radius: 40px;
}

.hero-title {
  font-size: clamp(32px, 4vw, 52px);
  font-weight: 850;
  color: #0f172a;
  margin-bottom: 24px;
  line-height: 1.1;
  letter-spacing: -1px;
  text-shadow: 0 2px 10px rgba(255, 255, 255, 0.8);
}

.text-gradient {
  color: #7c3aed; /* Deep purple */
}

.hero-subtitle {
  font-size: 18px;
  color: #1e293b; /* Darker for readability */
  line-height: 1.6;
  margin-bottom: 56px;
  max-width: 480px;
  text-shadow: 0 1px 4px rgba(255, 255, 255, 0.6);
}

.feature-list {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-bottom: 60px;
}

.feature-item {
  display: flex;
  align-items: center; /* 确保图标和文字垂直居中 */
  gap: 16px;
  background: rgba(255, 255, 255, 0.3);
  padding: 16px;
  border-radius: 16px;
  border: 1px solid rgba(255, 255, 255, 0.4);
  transition: all 0.3s ease;
}

.feature-item:hover {
  background: rgba(255, 255, 255, 0.5);
  transform: translateY(-2px);
}

.feature-icon {
  width: 48px;
  height: 48px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  color: #7c3aed;
  flex-shrink: 0;
}

.feature-info h3 {
  font-size: 17px;
  font-weight: 700;
  margin: 0 0 6px 0;
  color: #0f172a;
  text-shadow: 0 1px 2px rgba(255, 255, 255, 0.8);
}

.feature-info p {
  font-size: 14px;
  color: #334155; /* Darker */
  margin: 0;
  line-height: 1.4;
  text-shadow: 0 1px 2px rgba(255, 255, 255, 0.8);
}

.system-intro-card {
  padding: 28px;
  background: rgba(255, 255, 255, 0.4);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border: 1px solid rgba(255, 255, 255, 0.6);
  border-radius: 20px;
  max-width: 400px;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.02);
}

.system-intro-card h3 {
  font-size: 17px;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 12px 0;
}

.system-intro-card p {
  font-size: 14px;
  color: #475569;
  line-height: 1.6;
  margin: 0;
  font-weight: 500;
}

.login-panel {
  flex-shrink: 0;
  margin-right: 60px; /* 往左移一点，向中心靠拢 */
  transition: all 0.5s ease;
}

/* 🌟 核心登录卡片：极光白亚克力材质 */
/* 1. 修复登录舱，变得更加晶莹剔透 */
.login-glass-card {
  width: clamp(320px, 26vw, 400px); /* 缩小宽度 */
  padding: 40px 32px; /* 减小内边距 */
  background: rgba(255, 255, 255, 0.45) !important; 
  backdrop-filter: blur(24px) !important;
  -webkit-backdrop-filter: blur(24px) !important;
  border: 1px solid rgba(255, 255, 255, 0.7) !important;
  box-shadow: 0 20px 40px rgba(139, 92, 246, 0.05) !important; 
  border-radius: 24px;
  transition: all 0.3s ease;
}

.card-header {
  margin-bottom: 32px;
}

.card-header h2 {
  font-size: 30px;
  font-weight: 800;
  color: #0f172a;
  margin: 0 0 10px 0;
}

.card-header p {
  font-size: 15px;
  color: #64748b;
}

.login-tabs {
  display: flex;
  margin-bottom: 32px;
}

.tab-item {
  padding: 8px 0;
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
  margin-right: 36px;
  position: relative;
  opacity: 0.8;
}

.tab-item.active {
  color: #8b5cf6;
}

/* 🌟 输入框重塑：融合进卡片 */
/* 2. 强化输入框的边界感 */
:deep(.el-input__wrapper) {
  background: rgba(255, 255, 255, 0.6) !important;
  box-shadow: 0 0 0 1px rgba(148, 163, 184, 0.3) inset !important; /* 加上极其精致的内边框 */
  border: none !important;
  border-radius: 10px;
  height: 52px;
  transition: all 0.3s;
}

:deep(.el-input__wrapper.is-focus) {
  background: #ffffff !important;
  border-color: #8b5cf6 !important;
  box-shadow: 0 0 0 4px rgba(139, 92, 246, 0.08) !important;
}

:deep(.el-input__inner) {
  font-weight: 500;
}

.form-utils {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 12px 0 36px 0;
}

/* 强化 Checkbox 可视化 */
:deep(.el-checkbox__inner) {
  border-color: #cbd5e1 !important;
  background-color: rgba(255, 255, 255, 0.8) !important;
}
:deep(.el-checkbox__label) {
  color: #475569 !important;
  font-weight: 500;
}

/* 🌟 登录按钮：科技感主色调 */
/* 3. 让登录按钮焕发微光 */
.login-btn {
  width: 100%;
  height: 52px;
  border-radius: 10px;
  font-size: 17px;
  font-weight: 700;
  letter-spacing: 2px;
  background: linear-gradient(135deg, #a78bfa 0%, #8b5cf6 100%) !important;
  border: none;
  box-shadow: 0 8px 16px rgba(139, 92, 246, 0.25) !important; /* 给按钮加一层紫色的发光阴影 */
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  color: white !important;
}

.login-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 28px rgba(139, 92, 246, 0.35);
  filter: brightness(1.05);
}

:deep(.el-checkbox.is-checked .el-checkbox__inner) {
  background-color: #8b5cf6 !important;
  border-color: #8b5cf6 !important;
}
:deep(.el-checkbox.is-checked .el-checkbox__label) {
  color: #8b5cf6 !important;
}

.purple-link {
  color: #7c3aed !important;
  font-weight: 600;
  transition: all 0.3s;
}

.purple-link:hover {
  color: #6d28d9 !important;
  opacity: 0.8;
}

.register-footer {
  margin-top: 32px;
  text-align: center;
  font-size: 14px;
  color: #64748b;
  display: flex;
  justify-content: center;
  gap: 8px;
}

/* Transitions */
.form-fade-enter-active,
.form-fade-leave-active {
  transition: all 0.5s cubic-bezier(0.4, 0, 0.2, 1);
}
.form-fade-enter-from {
  opacity: 0;
  transform: translateX(40px);
}
.form-fade-leave-to {
  opacity: 0;
  transform: translateX(-40px);
}

.register-section :deep(.el-form-item__label) {
  padding-bottom: 6px;
  font-weight: 600;
  color: #475569;
}

.form-tip {
  font-size: 11px;
  color: #64748b;
  margin-top: 4px;
  line-height: 1.4;
  transition: all 0.3s ease;
  opacity: 0.85;
}

.register-section :deep(.el-form-item):focus-within .form-tip {
  color: #8b5cf6;
  opacity: 1;
}

.register-section :deep(.el-form-item.is-error) .form-tip {
  opacity: 0.5;
}

.register-section :deep(.el-form-item) {
  margin-bottom: 22px;
}

/* Security Footer */
.security-footer {
  padding: 40px 80px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
  color: #64748b; /* 加深辅助文字颜色 */
  text-shadow: 0 0 4px rgba(255,255,255,0.8); /* 文字发光以剥离复杂背景 */
}

.security-badges {
  display: flex;
  gap: 40px;
}

.badge-item {
  display: flex;
  align-items: center;
  gap: 10px;
}

.badge-item .el-icon {
  font-size: 18px;
  color: #cbd5e1;
}

/* Responsive */
@media (max-width: 1440px) {
  .main-content {
    padding: 0 40px;
    gap: 40px;
  }
}

@media (max-width: 1024px) {
  .hero-area {
    display: none;
  }
  .main-content {
    justify-content: center;
  }
  .login-glass-card {
    width: 440px;
    max-width: 100%;
  }
}

@media (max-width: 480px) {
  .login-glass-card {
    padding: 32px 20px;
    border-radius: 0;
    width: 100vw;
    height: 100vh;
    min-height: 100vh;
  }
}
</style>
