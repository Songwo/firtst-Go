<script setup>
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import { User, Lock, Message, Phone, ArrowRight } from '@element-plus/icons-vue'
import request from '@/utils/request.js'

const router = useRouter()
const isLoading = ref(false)

// 表单数据
const registerForm = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  email: '',
  phone: '',
  role: ''
})


// 表单验证规则
const rules = reactive({
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名长度应在3到20个字符之间', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度应在6到20个字符之间', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请确认密码', trigger: 'blur' },
    { validator: (rule, value, callback) => {
      if (value !== registerForm.password) {
        callback(new Error('两次输入密码不一致'));
      } else {
        callback();
      }
    }, trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号格式', trigger: 'blur' }
  ],
  role: [
    { required: true, message: '请选择角色', trigger: 'change' }
  ]
})

// 表单引用
const registerFormRef = ref(null)

// 注册处理
const handleregister = async () => {
  if (!registerFormRef.value) return

  isLoading.value = true
  try {
    // 等待验证结果
    await registerFormRef.value.validate()

    const response = await request.post('/auth/register', {
      user_name: registerForm.username,
      password: registerForm.password,
      email: registerForm.email,
      phone_number: registerForm.phone,
      role: registerForm.role
    })
   // console.log(response.data.msg, response.data)
    if (response.data.msg === "注册成功") {
      ElMessage.success('注册成功')
      // 注册成功后跳转到首页（当前路由配置首页为'/'）
      router.push('/login')
    }

  } catch (err) {
    ElMessage.error('请正确填写注册信息')
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="register-container">
    <div class="register-card">
      <div class="card-header">
        <img src="@/assets/logo.png" alt="logo" class="logo" />
        <div class="title-wrap">
          <div class="main-title">欢迎注册</div>
          <div class="sub-title">请填写信息注册系统</div>
        </div>
      </div>
      <el-form ref="registerFormRef" :model="registerForm" :rules="rules" label-position="top" class="register-form">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="registerForm.username" placeholder="请输入用户名" clearable>
            <template #prefix>
              <el-icon>
                <User />
              </el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input v-model="registerForm.password" type="password" placeholder="请输入密码" show-password clearable
            @keyup.enter="handleregister">
            <template #prefix>
              <el-icon>
                <Lock />
              </el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input v-model="registerForm.confirmPassword" type="password" placeholder="请确认密码" show-password clearable>
            <template #prefix>
              <el-icon>
                <Lock />
              </el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="registerForm.email" placeholder="请输入邮箱" clearable>
            <template #prefix>
              <el-icon>
                <Message />
              </el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="手机号" prop="phone">
          <el-input v-model="registerForm.phone" placeholder="请输入手机号" clearable>
            <template #prefix>
              <el-icon>
                <Phone />
              </el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="角色" prop="role">
          <el-radio-group v-model="registerForm.role">
            <el-radio label="user">用户</el-radio>
            <el-radio label="admin">管理员</el-radio>
          </el-radio-group>
        </el-form-item>
        <div class="form-actions">
          <el-button type="primary" @click="handleregister" class="register-button" :loading="isLoading" size="large">
            <span class="button-content">
              <span class="button-text">注 册</span>
              <el-icon class="button-icon">
                <ArrowRight />
              </el-icon>
            </span>
          </el-button>
          <div class="login-link">
            已有账号? <el-link type="primary" @click="router.push('/login')">立即登录</el-link>
          </div>
        </div>
      </el-form>
    </div>
  </div>
</template>

<style scoped>
.register-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: calc(100vh - 60px);
  background: linear-gradient(135deg, #000000, #1a1a1a);
  padding: 20px;
}

.register-card {
  width: 450px;
  background: rgba(0, 0, 0, 0.8);
  border-radius: 10px;
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.5), 0 0 20px rgba(255, 255, 255, 0.1);
  padding: 30px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.card-header {
  display: flex;
  align-items: center;
  margin-bottom: 30px;
  padding-bottom: 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.logo {
  width: 50px;
  height: 50px;
  margin-right: 15px;
}

.title-wrap {
  flex: 1;
}

.main-title {
  font-size: 24px;
  font-weight: 600;
  color: #fff;
  margin-bottom: 5px;
  text-shadow: 0 0 10px rgba(255, 255, 255, 0.3);
}

.sub-title {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.7);
}

.register-form {
  margin-top: 20px;
}

.register-form :deep(.el-form-item__label) {
  color: rgba(255, 255, 255, 0.8);
  font-weight: 500;
}

.register-form :deep(.el-input__wrapper) {
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  box-shadow: none;
}

.register-form :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 10px rgba(255, 255, 255, 0.2);
  border-color: rgba(255, 255, 255, 0.3);
}

.register-form :deep(.el-input__inner) {
  color: #fff;
}

.register-form :deep(.el-input__prefix-inner) {
  color: rgba(255, 255, 255, 0.6);
}

.register-form :deep(.el-radio__label) {
  color: rgba(255, 255, 255, 0.8);
}

.register-form :deep(.el-checkbox__label) {
  color: rgba(255, 255, 255, 0.8);
}

.register-form :deep(.el-checkbox__input.is-checked .el-checkbox__inner) {
  background-color: #409EFF;
  border-color: #409EFF;
}

.form-actions {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 15px;
}

.register-button {
  width: 100%;
  height: 44px;
  background: linear-gradient(90deg, #1a1a1a, #333);
  border: none;
  border-radius: 4px;
  font-size: 16px;
}

.register-button:hover {
  background: linear-gradient(90deg, #222, #444);
  box-shadow: 0 0 15px rgba(255, 255, 255, 0.1);
}

.button-content {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.button-text {
  color: #fff;
  text-shadow: 0 0 6px rgba(255, 255, 255, 0.4);
}

.button-icon {
  margin-left: 4px;
}

.login-link {
  color: rgba(255, 255, 255, 0.7);
  font-size: 14px;
  margin-top: 5px;
}

@media (max-width: 480px) {
  .register-card {
    width: 100%;
  }
}
</style>