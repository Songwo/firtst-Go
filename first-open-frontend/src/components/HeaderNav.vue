<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { UserDataStore } from '@/store/userData'
import { TokenDataStore } from '../store/tokenData'
import { ArrowRight } from '@element-plus/icons-vue'

const router = useRouter()
const userState = UserDataStore()
const tokenState = TokenDataStore()
const userName = ref('')
const isLoading = ref(false)
const isFirstLogin = ref(false)
const currentTitle = ref({ name: '普通用户', type: 'info' })

onMounted(() => {
  updateUserName()
})

// 更新用户名显示
function updateUserName() {
  userName.value = userState.getUserInfo?.name || ''
  // console.log('当前用户名:', userName.value)
  isFirstLogin.value = localStorage.getItem('firstLogin') !== 'false'
  if (isFirstLogin.value && userName.value) {
    localStorage.setItem('firstLogin', 'false')
  }
}

// 检查用户是否登录
const isLogin = computed(() => {
  const loggedIn = userState.getUserInfo && userState.getUserInfo.name && userState.getUserInfo.name !== ''
  // console.log('登录状态:', loggedIn, '用户信息:', userState.getUserInfo)
  return loggedIn
})

function go(path) {
  router.push(path)
}

function goToMine() {
  router.push('/profile')
}

function logout() {
  userState.setUserInfo({ id: '', name: '' })
  tokenState.setToken('')
  ElMessage.success('已退出登录')
  router.push('/login')
}
</script>

<template>
  <div class="header-bar">
    <el-menu
      mode="horizontal"
      class="header-nav"
      :default-active="'home'"
      background-color="#000000"
      text-color="#ffffff"
      active-text-color="#ffffff"
    >
      <el-menu-item index="home" @click="go('/')">首页</el-menu-item>
      <el-menu-item index="dashboard" @click="go('/dashboard')">仪表盘</el-menu-item>
      <el-menu-item index="about" @click="go('/about')">关于</el-menu-item>
      <el-menu-item index="contact" @click="go('/contact')">联系</el-menu-item>
    </el-menu>

    <div class="user-right">
      <!-- 用户信息 --> 
       <template v-if="isLogin"> 
         <el-dropdown class="user-dropdown" trigger="click"> 
           <span class="user-info"> 
             <el-avatar :size="32" class="user-avatar">{{ userName && userName[0] ? userName[0].toUpperCase() : 'U' }}</el-avatar> 
             <template v-if="isFirstLogin"> 
               你好，{{ userName }} 
             </template> 
             <template v-else> 
               <span class="welcome-text">欢迎回来，{{ userName }}</span> 
               <el-tag 
                 v-if="currentTitle && currentTitle.name !== '未设置'" 
                 :type="currentTitle.type" 
                 effect="dark" 
                 size="small" 
                 class="user-title" 
               > 
                 {{ currentTitle.name }} 
               </el-tag> 
             </template> 
           </span> 
           <template #dropdown> 
             <el-dropdown-menu> 
               <el-dropdown-item @click="goToMine">个人信息</el-dropdown-item> 
               <el-dropdown-item @click="logout">退出</el-dropdown-item> 
             </el-dropdown-menu> 
           </template> 
         </el-dropdown> 
       </template> 
       <template v-else> 
         <div class="login-buttons"> 
           <el-button 
             type="primary" 
             @click="go('/login')" 
             class="login-button" 
             :loading="isLoading" 
           > 
             <span class="button-content"> 
               <span class="button-text">登录</span> 
               <el-icon class="button-icon"><ArrowRight /></el-icon> 
             </span> 
           </el-button> 
         </div> 
       </template>
    </div>
  </div>
</template>

<style scoped>
.header-bar {
  background: #000;
  height: 60px;
  width: 100%;
  display: flex;
  align-items: center;
  position: relative;
}
.header-nav {
  flex: 1;
  display: flex;
  justify-content: center;
  background: transparent;
  border-bottom: none;
}
/* 发光白字效果 */
.header-nav :deep(.el-menu-item) {
  color: #fff;
  text-shadow: 0 0 6px rgba(255,255,255,0.25), 0 0 12px rgba(255,255,255,0.35);
}
.header-nav :deep(.el-menu-item:hover),
.header-nav :deep(.el-menu-item.is-active) {
  color: #fff;
  filter: drop-shadow(0 0 6px rgba(255,255,255,0.6));
}
.user-right {
  position: absolute;
  right: 16px;
  top: 50%;
  transform: translateY(-50%);
  display: flex;
  align-items: center;
}
.user-info {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: #fff;
  cursor: pointer;
}
.user-avatar {
  border: 1px solid rgba(255,255,255,0.5);
  background: rgba(0,0,0,0.2);
  color: #fff;
  text-shadow: 0 0 8px rgba(255,255,255,0.5);
}
.welcome-text { 
  font-size: 14px; 
  color: #fff; 
  text-shadow: 0 0 6px rgba(255,255,255,0.3);
}
.user-title {
  margin-left: 6px;
}
.login-buttons {
  display: flex;
  align-items: center;
}
.login-button {
  background: linear-gradient(90deg, #1a1a1a, #333);
  border: none;
}
.button-content {
  display: flex;
  align-items: center;
  gap: 4px;
}
.button-text {
  color: #fff;
  text-shadow: 0 0 6px rgba(255,255,255,0.4);
}
.button-icon {
  margin-left: 4px;
}
/* 下拉菜单样式增强，确保文字清晰可见 */
:deep(.el-dropdown-menu) { 
  background-color: #333 !important; 
  border: 2px solid #555 !important;
  box-shadow: 0 0 15px rgba(255,255,255,0.2) !important;
}
:deep(.el-popper.is-light) {
  background-color: #333 !important;
  border: 2px solid #555 !important;
}
:deep(.el-popper__arrow::before) {
  background-color: #333 !important;
  border: 2px solid #555 !important;
}
:deep(.el-dropdown-menu__item) { 
  font-weight: 500;
  text-shadow: 0 0 2px rgba(255,255,255,0.3);
  padding: 10px 20px;
}
:deep(.el-dropdown-menu__item:not(.is-disabled)) { 
  color: rgb(0, 0, 0) !important; 
}
:deep(.el-dropdown-menu__item:hover) { 
  background-color: #444 !important;
  color: #fff !important;
  text-shadow: 0 0 4px rgba(255,255,255,0.5);
}
</style>