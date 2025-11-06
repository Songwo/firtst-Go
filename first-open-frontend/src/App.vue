<template>
  <router-view></router-view>
</template>

<style>
/* 移除浏览器默认的 body 边距，避免左右出现空白 */
html, body, #app {
  height: 100%;
  margin: 0;
  padding: 0;
}
/* 去掉 Element Plus 默认的 el-header 左右内边距 */
.el-header {
  padding-left: 0 !important;
  padding-right: 0 !important;
}
</style>
