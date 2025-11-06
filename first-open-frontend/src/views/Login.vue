<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import { UserDataStore } from '@/store/userData'
import { TokenDataStore } from '@/store/tokenData'
import { User, Lock, ArrowRight } from '@element-plus/icons-vue'
import request from '@/utils/request.js'

const router = useRouter()
const userState = UserDataStore()
const tokenState = TokenDataStore()
const isLoading = ref(false)

// 表单数据
const loginForm = reactive({
    username: '',
    password: ''
})

// 记住我
const rememberMe = ref(true)

// 表单验证规则
const rules = reactive({
    username: [
        { required: true, message: '请输入用户名', trigger: 'blur' },
        { min: 3, max: 20, message: '用户名长度应在3到20个字符之间', trigger: 'blur' }
    ],
    password: [
        { required: true, message: '请输入密码', trigger: 'blur' },
        { min: 6, max: 20, message: '密码长度应在6到20个字符之间', trigger: 'blur' }
    ]
})

// 表单引用
const loginFormRef = ref(null)

// 登录处理
const handleLogin = async () => {
    // 确保表单存在
    if (!loginFormRef.value) return
    
    isLoading.value = true
    try {
        // 等待验证结果
        await loginFormRef.value.validate()

        // 表单验证通过后，继续发请求
        const response = await request.post('/auth/login', {
            user_name: loginForm.username,
            password: loginForm.password
        })

        // console.log(response.data,response)

        if (response.data.msg === '登录成功') {
            userState.setUserInfo({
                id: response.data.user.id,
                name: response.data.user.user_name
            })
            tokenState.setToken(response.data.token)
            //  记住我的信息存储到localstorage
            if (rememberMe.value) {
                localStorage.setItem('remember_username', loginForm.username)
            }

            ElMessage.success('登录成功')
            router.push(router.currentRoute.value.query.redirect || '/')
        } else {
            ElMessage.error(res.error)
        }

    } catch (err) {
        // 验证不通过时 validate() 会 reject
        ElMessage.error('请正确填写登录信息' + err.message)
    } finally {
        isLoading.value = false
    }
}

onMounted(() => {
    // 页面加载时，检查是否有记住的用户名
    loginForm.username = localStorage.getItem('remember_username') || ''
})

</script>

<template>
    <div class="login-container">
        <div class="login-card">
            <div class="card-header">
                <img src="@/assets/logo.png" alt="logo" class="logo" />
                <div class="title-wrap">
                    <div class="main-title">欢迎登录</div>
                    <div class="sub-title">请使用账号密码进入系统</div>
                </div>
            </div>
            <el-form ref="loginFormRef" :model="loginForm" :rules="rules" label-position="top" class="login-form">
                <el-form-item label="用户名" prop="username">
                    <el-input v-model="loginForm.username" placeholder="请输入用户名" clearable>
                        <template #prefix>
                            <el-icon><User /></el-icon>
                        </template>
                    </el-input>
                </el-form-item>
                <el-form-item label="密码" prop="password">
                    <el-input v-model="loginForm.password" type="password" placeholder="请输入密码" show-password clearable
                        @keyup.enter="handleLogin">
                        <template #prefix>
                            <el-icon><Lock /></el-icon>
                        </template>
                    </el-input>
                </el-form-item>
                <div class="remember-me">
                    <el-checkbox v-model="rememberMe">记住我</el-checkbox>
                    <el-link type="primary" class="forget-pwd">忘记密码?</el-link>
                </div>
                <div class="form-actions">
                    <el-button type="primary" @click="handleLogin" class="login-button" :loading="isLoading">
                        <span class="button-content">
                            <span class="button-text">登录</span>
                            <el-icon class="button-icon"><ArrowRight /></el-icon>
                        </span>
                    </el-button>
                    <div class="register-link">
                        还没有账号? <el-link type="primary" @click="router.push('/register')">立即注册</el-link>
                    </div>
                </div>
            </el-form>
        </div>
    </div>
</template>

<style scoped>
.login-container {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: calc(100vh - 60px);
    background: linear-gradient(135deg, #000000, #1a1a1a);
    padding: 20px;
}

.login-card {
    width: 420px;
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

.login-form {
    margin-top: 20px;
}

.login-form :deep(.el-form-item__label) {
    color: rgba(255, 255, 255, 0.8);
    font-weight: 500;
}

.login-form :deep(.el-input__wrapper) {
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid rgba(255, 255, 255, 0.1);
    box-shadow: none;
}

.login-form :deep(.el-input__wrapper.is-focus) {
    box-shadow: 0 0 10px rgba(255, 255, 255, 0.2);
    border-color: rgba(255, 255, 255, 0.3);
}

.login-form :deep(.el-input__inner) {
    color: #fff;
}

.login-form :deep(.el-input__prefix-inner) {
    color: rgba(255, 255, 255, 0.6);
}

.remember-me {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin: 10px 0 20px;
}

.login-form :deep(.el-checkbox__label) {
    color: rgba(255, 255, 255, 0.8);
}

.login-form :deep(.el-checkbox__input.is-checked .el-checkbox__inner) {
    background-color: #409EFF;
    border-color: #409EFF;
}

.form-actions {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 15px;
}

.login-button {
    width: 100%;
    height: 44px;
    background: linear-gradient(90deg, #1a1a1a, #333);
    border: none;
    border-radius: 4px;
    font-size: 16px;
}

.login-button:hover {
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

.register-link {
    color: rgba(255, 255, 255, 0.7);
    font-size: 14px;
    margin-top: 5px;
}

.forget-pwd {
    font-size: 14px;
}
</style>