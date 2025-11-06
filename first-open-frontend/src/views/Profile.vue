<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { UserDataStore } from '@/store/userData'
import request from '@/utils/request'
import HeaderNav from '@/components/HeaderNav.vue'
import { formatDate } from '@/utils/formatDate'

const userStore = UserDataStore()


const form = ref({
  id: userStore.getUserInfo?.id || '',
  user_name: '',
  email: '',
  phone_number: '',
  role: 'user',
  create_time: '',
  update_time: '',
  status: true
})


onMounted(async () => {
  try {
    const res = await request.get(`/neb/profileDetail/${userStore.getUserInfo?.id}`)
    const payload = res?.data?.data ?? res?.data
    if (payload) {
      form.value = {
        id: payload.id ?? form.value.id,
        user_name: payload.user_name ?? '',
        email: payload.email ?? '',
        phone_number: payload.phone_number ?? '',
        role: payload.role ?? 'user',
        create_time: payload.create_time ?? '',
        update_time: payload.update_time ?? '',
        status: !!payload.status,
      }
    }
  } catch (e) {
    ElMessage.error('获取个人信息失败:'+e.message)
  }
})

function saveProfile() {
  // 若后端尚未提供接口，可在此处替换为真实 API
  // 例如：request.put('/user/profile', form.value)
  request
    .put('/user/profile', {
      id: form.value.id,
      user_name: form.value.user_name,
      email: form.value.email,
      phone_number: form.value.phone_number,
      role: form.value.role, // 直接传后端约定的 'user'/'admin'
      status: form.value.status,
    })
    .then(() => {
      userStore.setUserInfo({ id: form.value.id, name: form.value.user_name })
      ElMessage.success('个人信息已保存')
      editing.value = false
      original.value = { ...form.value }
    })
    .catch(() => {
      // 没有真实接口时给出友好提示
      ElMessage.info('演示环境：已更新本地信息')
      userStore.setUserInfo({ id: form.value.id, name: form.value.user_name })
      editing.value = false
      original.value = { ...form.value }
    })
}

function resetProfile() {
  // 重置为进入编辑时的原始值
  if (original.value && Object.keys(original.value).length) {
    form.value = { ...original.value }
  }
}

// 编辑态控制与表格行定义
const editing = ref(false)
const original = ref({})
const rows = computed(() => ([
  { label: '用户ID', key: 'id', type: 'text' },
  { label: '昵称', key: 'user_name', type: 'text' },
  { label: '邮箱', key: 'email', type: 'text' },
  { label: '手机号', key: 'phone_number', type: 'text' },
  { label: '角色', key: 'role', type: 'select' },
  { label: '状态', key: 'status', type: 'readonly' },
  { label: '创建时间', key: 'create_time', type: 'readonly' },
  { label: '更新时间', key: 'update_time', type: 'readonly' },
]))

function startEdit() {
  original.value = { ...form.value }
  editing.value = true
}

function cancelEdit() {
  editing.value = false
  form.value = { ...original.value }
}
</script>

<template>
  <div class="profile-wrapper">
    <el-header class="fixed-header"><HeaderNav /></el-header>
    <div class="page-header">
      <h2 class="title">个人信息</h2>
      <div class="tools">
        <template v-if="!editing">
          <el-button type="primary" size="small" @click="startEdit">编辑</el-button>
        </template>
        <template v-else>
          <el-button type="success" size="small" @click="saveProfile">保存</el-button>
          <el-button type="warning" size="small" @click="cancelEdit">取消</el-button>
        </template>
      </div>
    </div>

    <el-table :data="rows" border class="profile-table">
      <el-table-column label="字段" prop="label" width="180" />
      <el-table-column label="值">
        <template #default="scope">
          <template v-if="!editing">
            <template v-if="scope.row.key === 'role'">
              <el-tag :type="form.role === 'admin' ? 'success' : 'info'" effect="dark" size="small">
                {{ form.role === 'admin' ? '管理员' : '普通用户' }}
              </el-tag>
            </template>
            <template v-else-if="scope.row.key === 'status'">
              <el-tag :type="form.status ? 'success' : 'danger'" effect="dark" size="small">
                {{ form.status ? '已激活' : '未激活' }}
              </el-tag>
            </template>
            <template v-else-if="scope.row.key === 'create_time' || scope.row.key === 'update_time'">
              {{ formatDate(form[scope.row.key]) || '未设置' }}
            </template>
            <template v-else>
              {{ form[scope.row.key] || '未设置' }}
            </template>
          </template>
          <template v-else>
            <template v-if="scope.row.type === 'text'">
              <el-input v-model="form[scope.row.key]" size="small" />
            </template>
            <template v-else-if="scope.row.type === 'select'">
              <el-select v-model="form.role" size="small" style="width: 240px">
                <el-option label="普通用户" value="user" />
                <el-option label="管理员" value="admin" />
              </el-select>
            </template>
            <template v-else>
              <!-- readonly 字段在编辑态也不变更 -->
              <template v-if="scope.row.key === 'status'">
                <el-tag :type="form.status ? 'success' : 'danger'" effect="dark" size="small">
                  {{ form.status ? '已激活' : '未激活' }}
                </el-tag>
              </template>
              <template v-else-if="scope.row.key === 'create_time' || scope.row.key === 'update_time'">
                {{ formatDate(form[scope.row.key]) || '未设置' }}
              </template>
              <template v-else>
                {{ form[scope.row.key] || '未设置' }}
              </template>
            </template>
          </template>
        </template>
      </el-table-column>
    </el-table>

    <div class="page-footer">
      <span>BY · DESIGN · SONG2026-01-01 All Rights Reserved</span>
    </div>
  </div>
</template>

<style scoped>
.profile-wrapper {
  min-height: calc(100vh - 60px);
  background: #fff;
  padding-top: 60px; /* 固定头部占位 */
}

.fixed-header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 10;
}

.page-header {
  max-width: 1100px;
  margin: 24px auto 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.title {
  font-size: 20px;
  font-weight: 600;
}

.tools {
  display: flex;
  gap: 8px;
}

.profile-table {
  max-width: 1100px;
  margin: 0 auto;
}

.page-footer {
  max-width: 1100px;
  margin: 18px auto 32px;
  text-align: center;
  color: #666;
  font-size: 12px;
}
</style>