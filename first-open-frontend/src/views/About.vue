<script setup>
import HeaderNav from '@/components/HeaderNav.vue'
</script>

<template>
  <div class="about-layout">
    <el-container>
      <el-header>
        <HeaderNav />
      </el-header>
      <el-main>
        <section class="hero">
          <h1>没有人偶然奔向未来</h1>
          <p>以清晰、专注与行动，记录每一步前进。</p>
        </section>

        <section class="cards">
          <el-card class="card">
            <h2>我们的使命</h2>
            <p>帮助你以更轻的方式管理待办、追踪进度、并保持长期专注。让日常行动与长期目标相互呼应。</p>
          </el-card>

          <el-card class="card">
            <h2>核心特性</h2>
            <ul>
              <li>直观的待办列表与完成状态</li>
              <li>创建时间可视化、分页浏览</li>
              <li>搜索、筛选与编辑一体化</li>
              <li>账号与个人信息管理</li>
            </ul>
          </el-card>

          <el-card class="card">
            <h2>技术栈</h2>
            <ul>
              <li>前端：Vue 3、Element Plus、Vite</li>
              <li>后端：Go + Gin</li>
            </ul>
          </el-card>
        </section>

        <section class="timeline">
          <h2>里程碑</h2>
          <el-timeline>
            <el-timeline-item timestamp="2025" type="primary">完善分页、搜索与个人信息页</el-timeline-item>
            <el-timeline-item timestamp="2024" type="success">搭建前后端、完成待办基础功能</el-timeline-item>
          </el-timeline>
        </section>
      </el-main>
      <el-footer class="footer" align="center">
        <span>BY - DESIGN - SONG</span>
      </el-footer>
    </el-container>
  </div>
</template>

<style scoped>
.about-layout { min-height: 100vh; background: #fff; }
.hero {
  text-align: center;
  padding: 48px 0 24px;
}
.hero h1 {
  font-size: 32px;
  color: #000;
  text-shadow: 0 0 10px rgba(255,255,255,0.6);
}
.hero p { color: #606266; margin-top: 8px; }

.cards { max-width: 960px; margin: 0 auto; display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.cards .card h2 { margin: 0 0 8px; }
.cards .card ul { padding-left: 16px; }

.timeline { max-width: 960px; margin: 24px auto 0; }
.footer { color: #909399; }

@media (max-width: 900px) {
  .cards { grid-template-columns: 1fr; }
}
</style>