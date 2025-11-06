<script setup>
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import HeaderNav from '@/components/HeaderNav.vue'
import request from '@/utils/request.js'

const formRef = ref()
const contactForm = ref({ name: '', email: '', message: '' })
const rules = {
  name: [{ required: true, message: '请输入称呼', trigger: 'blur' }],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '邮箱格式不正确', trigger: ['blur','change'] }
  ],
  message: [{ required: true, message: '请填写留言内容', trigger: 'blur' }]
}

async function submitContact() {
  await formRef.value.validate()
  try {
    const res = await request.post('/neb/contact', contactForm.value)
    if (res?.data?.msg === 'SUCCESSFUL') {
      ElMessage.success('已提交，谢谢你的留言')
      contactForm.value = { name: '', email: '', message: '' }
    } else {
      ElMessage.success('已提交')
      contactForm.value = { name: '', email: '', message: '' }
    }
  } catch (e) {
    ElMessage.error('提交失败：' + (e?.message || '网络错误'))
  }
}
</script>

<template>
  <div class="contact-layout">
    <el-container>
      <el-header>
        <HeaderNav />
      </el-header>
      <el-main>
        <section class="hero">
          <h1>保持联络</h1>
          <p>欢迎反馈与交流，我们一起把产品做得更好。</p>
        </section>

        <section class="grid">
          <el-card class="info-card">
            <h2>联系方式</h2>
            <ul>
              <li>邮箱：<span class="mono">zhaoqsnyah@gmail.com</span></li>
              <li>GitHub：<a href="https://github.com/Songwo" target="_blank">@yourname</a></li>
              <li>微信：<span class="mono">L-ZQs123</span></li>
            </ul>
          </el-card>

          <el-card class="form-card">
            <h2>留言反馈</h2>
            <el-form :model="contactForm" :rules="rules" ref="formRef" label-width="80px">
              <el-form-item label="称呼" prop="name">
                <el-input v-model="contactForm.name" placeholder="如何称呼你" />
              </el-form-item>
              <el-form-item label="邮箱" prop="email">
                <el-input v-model="contactForm.email" placeholder="用于回复你" />
              </el-form-item>
              <el-form-item label="内容" prop="message">
                <el-input v-model="contactForm.message" type="textarea" :rows="5" placeholder="请尽量描述清楚问题或建议" />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="submitContact">提交</el-button>
                <el-button @click="contactForm = { name: '', email: '', message: '' }">重置</el-button>
              </el-form-item>
            </el-form>
          </el-card>
        </section>
      </el-main>
      <el-footer class="footer" align="center">
        <span>BY - DESIGN - SONG</span>
      </el-footer>
    </el-container>
  </div>
  
</template>

<style scoped>
.contact-layout { min-height: 100vh; background: #fff; }
.hero {
  text-align: center;
  padding: 48px 0 24px;
}
.hero h1 { font-size: 28px; color: #000; }
.hero p { color: #606266; margin-top: 8px; }

.grid { max-width: 960px; margin: 0 auto; display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.info-card h2, .form-card h2 { margin: 0 0 8px; }
.info-card ul { padding-left: 16px; }
.mono { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace; }
.footer { color: #909399; }

@media (max-width: 900px) {
  .grid { grid-template-columns: 1fr; }
}
</style>