<script setup>
import { onMounted, ref, computed } from 'vue'
import { formatDate } from '@/utils/formatDate'
import { ElMessage } from 'element-plus'
import { UserDataStore } from '../store/userData'
import HeaderNav from '@/components/HeaderNav.vue'
import request from '@/utils/request.js'

const userState = UserDataStore()

const isLogin = ref(false)
const searchKeyword = ref('')
const allSearchResults = ref([])


const TodoList = ref([
  { id: 1, content: "测试数据", status: "未过期", create_time: "2026-01-01" }
])
// 定义弹窗是否显示属性
const dialogVisible = ref(false)
// 定义弹窗表单数据
const form = ref({
  content: ''
})
const formRef = ref()
// 定义弹窗规则
const rules = ref({
  content: [{ required: true, message: '请输入待办内容', trigger: 'blur' }]
})

// 编辑状态管理
const editingRow = ref(null)
const editForm = ref({
  id:'',
  content: '',
  status: false
})

// 统一将状态转换为布尔值
function normalizeStatus(value) {
  if (typeof value === 'string') return value === 'true'
  return !!value
}

// 状态筛选与时间排序
const statusFilter = ref(null) // null=全部, true=已完成, false=未完成
const timeOrder = ref('desc')  // 'asc' 或 'desc'

// 分页状态
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const isLoading = ref(false)
const currentMode = ref('all') // 'all' | 'status' | 'time' | 'search'

// 根据状态筛选（JSON请求体）
async function fetchByStatus() {
  const response = await request.post('/lip/by_status', {
    status: statusFilter.value,
    page: page.value,
    pageSize: pageSize.value,
  })
  const payload = response.data || {}
  const list = payload.data || []
  TodoList.value = list.map(item => ({
    ...item,
    status: normalizeStatus(item.status)
  }))
  total.value = payload.total ?? total.value
  currentMode.value = 'status'
}

// 根据时间排序（JSON请求体）
async function fetchByTime() {
  const response = await request.post('/lip/by_time', {
    order_type: timeOrder.value,
    page: page.value,
    pageSize: pageSize.value,
  })
  const payload = response.data || {}
  const list = payload.data || []
  TodoList.value = list.map(item => ({
    ...item,
    status: normalizeStatus(item.status)
  }))
  total.value = payload.total ?? total.value
  currentMode.value = 'time'
}

// 切换状态筛选：全部 -> 已完成 -> 未完成 -> 全部
async function toggleStatusFilter() {
  if (statusFilter.value === null) {
    statusFilter.value = true
  } else if (statusFilter.value === true) {
    statusFilter.value = false
  } else {
    statusFilter.value = null
  }
  if (statusFilter.value === null) {
    await fetchList()
  } else {
    await fetchByStatus()
  }
}

// 切换时间排序：asc/desc
async function toggleTimeOrder() {
  timeOrder.value = timeOrder.value === 'asc' ? 'desc' : 'asc'
  await fetchByTime()
}

// 加载所有列表清单项
onMounted(async () => {
  if(userState.userInfo.name) {
    isLogin.value = true
  }
  await fetchList()
})

async function fetchSearch() {
  page.value = 1
  const response = await request.post('/lip/search', { content: searchKeyword.value })
  const payload = response.data || {}
  const list = Array.isArray(payload) ? payload : (payload.data || [])
  allSearchResults.value = list.map(item => ({
    ...item,
    status: normalizeStatus(item.status)
  }))
  total.value = allSearchResults.value.length
  currentMode.value = 'search'
}
// 加载全部列表（分页）
async function fetchList() {
  isLoading.value = true
  try {
    const response = await request.get('/lip/down', {
      params: { page: page.value, pageSize: pageSize.value }
    })
    const payload = response.data || {}
    const list = payload.data || []
    TodoList.value = list.map(item => ({
      ...item,
      status: normalizeStatus(item.status)
    }))
    total.value = payload.total ?? total.value
    currentMode.value = 'all'
  } finally {
    isLoading.value = false
  }
}

// 分页交互
async function handlePageChange(p) {
  page.value = p
  if (statusFilter.value !== null) {
    await fetchByStatus()
  } else if (currentMode.value === 'time') {
    await fetchByTime()
  } else if (currentMode.value === 'search') {
    // 本地切片，无需请求
  } else {
    await fetchList()
  }
}

async function handleSizeChange(s) {
  pageSize.value = s
  page.value = 1
  if (statusFilter.value !== null) {
    await fetchByStatus()
  } else if (currentMode.value === 'time') {
    await fetchByTime()
  } else if (currentMode.value === 'search') {
    // 本地切片，无需请求
  } else {
    await fetchList()
  }
}

const displayedList = computed(() => {
  if (currentMode.value === 'search') {
    const start = (page.value - 1) * pageSize.value
    const end = start + pageSize.value
    return allSearchResults.value.slice(start, end)
  }
  return TodoList.value
})

async function handleSearch() {
  if (!searchKeyword.value.trim()) {
    currentMode.value = 'all'
    await fetchList()
    return
  }
  await fetchSearch()
}

async function clearSearch() {
  searchKeyword.value = ''
  currentMode.value = 'all'
  page.value = 1
  await fetchList()
}

// 定义添加代办函数
async function submitForm() {
  // 校验表单
  await formRef.value.validate()
  const response = await request.post("/neb/list/add", {
    content: form.value.content }
  )
  response.data.msg === "SUCCESSFUL" ? ElMessage.success("添加成功") && TodoList.value.push({
    id: TodoList.value.length + 1,
    content: form.value.content,
    status: false,
    create_time: formatDate(new Date())
  }) : ElMessage.error("添加失败")

  dialogVisible.value = false
}

// 定义删除待办函数
async function handlerDelete(row) {
  const id = row.id
  try {
    const response = await request.delete(`/neb/list/${id}`)
    if (response.data.msg === "DELETE_SUCCESSFUL") {
      TodoList.value = TodoList.value.filter(item => item.id !== id)
      if (currentMode.value === 'search') {
        allSearchResults.value = allSearchResults.value.filter(item => item.id !== id)
        total.value = allSearchResults.value.length
      }
      ElMessage.success("删除成功")
    } else {
      ElMessage.error("删除失败")
    }
  } catch (error) {
    ElMessage.error("请求出错：" + error.message)
  }
}

// 开始编辑行
function startEdit(row) {
  editingRow.value = row.id
  editForm.value = {
    content: row.content,
    status: normalizeStatus(row.status)
  }
}

// 保存编辑
async function saveEdit(row) {
  try {
    editForm.value.id = row.id
    const response = await request.put(`/neb/list/update`, editForm.value)
    if (response.data.msg === "UPDATE_SUCCESSFUL") {
      row.content = editForm.value.content
      row.status = editForm.value.status
      if (currentMode.value === 'search') {
        const idx = allSearchResults.value.findIndex(i => i.id === row.id)
        if (idx !== -1) {
          allSearchResults.value[idx] = { ...allSearchResults.value[idx], content: editForm.value.content, status: editForm.value.status }
        }
      }
      ElMessage.success("更新成功")
      editingRow.value = null
    } else {
      ElMessage.error("更新失败")
    }
  } catch (error) {
    ElMessage.error("请求出错：" + error.message)
  }
}

// 取消编辑
function cancelEdit() {
  editingRow.value = null
  editForm.value = {
    content: '',
    status: false
  }
}
</script>

<template>
  <div class="common-layout">
    <el-container>
      <el-header>
        <HeaderNav />
      </el-header>
      <el-main class="main">
        <div class="toolbar">
          <h2>待办列表</h2>
          <el-input
            v-model="searchKeyword"
            class="search-input"
            placeholder="输入关键词，回车或点搜索"
            clearable
            @keyup.enter="handleSearch"
          />
          <el-button type="primary" size="small" @click="handleSearch">搜索</el-button>
          <el-button size="small" @click="clearSearch">清空</el-button>
          <el-button class="add-btn" size="small" type="primary" @click="dialogVisible = true">添加</el-button>
        </div>
        <el-table :data="displayedList" class="todo-table">
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="70" />
          
          <el-table-column prop="content" label="内容" width="200">
            <template #default="{ row }">
              <div v-if="editingRow === row.id">
                <el-input v-model="editForm.content" placeholder="请输入待办内容" size="medium" />
              </div>
              <div v-else>{{ row.content }}</div>
            </template>
          </el-table-column>
          
          <el-table-column prop="status" label="状态" width="140">
            <template #header>
              <div class="header-action" @click="toggleStatusFilter">
                状态
                <span class="header-chip">{{ statusFilter === null ? '全部' : (statusFilter ? '已完成' : '未完成') }}</span>
              </div>
            </template>
            <template #default="{ row }">
              <div v-if="editingRow === row.id">
                <el-radio-group v-model="editForm.status" size="medium">
                  <el-radio :label="true">已完成</el-radio>
                  <el-radio :label="false">未完成</el-radio>
                </el-radio-group>
              </div>
              <div v-else>
                <el-tag :type="row.status ? 'success' : 'danger'" size="medium">
                  {{ row.status ? '已完成' : '未完成' }}
                </el-tag>
              </div>
            </template>
          </el-table-column>
          
          <el-table-column prop="create_time" label="创建时间" width="200">
            <template #header>
              <div class="header-action" @click="toggleTimeOrder">
                创建时间
                <span class="header-chip">{{ timeOrder === 'asc' ? '升序' : '降序' }}</span>
              </div>
            </template>
            <template #default="{ row }">
              {{ formatDate(row.create_time) }}
            </template>
          </el-table-column>
          
          <el-table-column label="操作" width="150">
            <template #default="{ row }">
              <div v-if="editingRow === row.id">
                <el-button size="small" type="primary" @click="saveEdit(row)">保存</el-button>
                <el-button size="small" @click="cancelEdit">取消</el-button>
              </div>
              <div v-else>
                <el-button size="small" type="primary" @click="startEdit(row)">编辑</el-button>
                <el-button size="small" type="danger" @click="handlerDelete(row)">删除</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
        <div class="pagination">
          <el-pagination
            background
            layout="prev, pager, next, sizes, total"
            :current-page="page"
            :page-size="pageSize"
            :total="total"
            :page-sizes="[5,10,20,50]"
            @current-change="handlePageChange"
            @size-change="handleSizeChange"
          />
        </div>
      </el-main>

      <el-footer align="center">
        <span>BY - DESIGN - SONG</span>
        <span>2026-01-01</span>
        <span>All Rights Reserved</span>
      </el-footer>
    </el-container>
    <el-dialog title="添加待办" v-model="dialogVisible" width="30%">
      <el-form :model="form" :rules="rules" ref="formRef">
        <el-form-item label="内容" prop="content">
          <el-input v-model="form.content" placeholder="请输入待办内容" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button type="primary" @click="submitForm()">确定</el-button>
        <el-button @click="dialogVisible = false">取消</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.common-layout {
  height: 750px;
  width: 100%;
}
.common-layout>.el-container { height: 100%; }

.main {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start;
  padding-top: 20px;
}

.toolbar {
  width: 50%;
  margin: 12px auto;
  display: flex;
  gap: 8px;
  align-items: center;
}
.toolbar h2 { margin: 0; }
.search-input { flex: 1; }

.todo-table {
  height: 800px;
  width: 50%;
  font-size: 16px;
}

.pagination {
  width: 40%;
  margin: 26px auto 0;
  display: flex;
  justify-content: flex-end;
}

/* 编辑模式样式 */
.edit-mode {
  padding: 8px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

/* 操作按钮组样式 */
.operation-buttons {
  display: flex;
  gap: 8px;
  align-items: center;
}

/* 列表表头交互样式 */
.header-action {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  user-select: none;
}
.header-action:hover .header-chip {
  color: #409eff;
}
.header-chip {
  font-size: 12px;
  color: #909399;
}
</style>