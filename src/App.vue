<script setup lang="ts">
</script>

<template>
  <router-view />
</template>

<style>
/* Global styles can go here if needed */
body {
  margin: 0;
  padding: 0;
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', '微软雅黑', Arial, sans-serif;
  background-color: #f5f7fa;
}

/* 统一移动端卡片间距和边距 */
@media screen and (max-width: 768px) {
  .el-main {
    padding: 8px !important;
  }
  
  .el-card {
    margin-bottom: 8px !important;
  }
  
  .el-card__body {
    padding: 12px !important;
  }

  /* 让表格支持横向滚动 */
  .el-table {
    width: 100% !important;
  }
  
  /* 调整弹窗宽度 */
  .el-dialog {
    width: 90% !important;
    margin-top: 10vh !important;
  }

  /* 调整表单项在移动端占满一行 */
  .el-form-item {
    margin-bottom: 12px !important;
  }
  
  .el-form-item__label {
    float: none !important;
    display: block !important;
    text-align: left !important;
    margin-bottom: 4px !important;
    width: auto !important;
  }
  
  .el-form-item__content {
    margin-left: 0 !important;
  }

  /* 标题容器适配 */
  .page-title-container {
    flex-direction: column;
    align-items: flex-start !important;
    gap: 10px;
  }
  
  .header-actions {
    width: 100%;
    justify-content: space-between;
  }
}

/* 隐藏所有表格的滚动条样式，但保持功能 */
.el-table__body-wrapper::-webkit-scrollbar {
  display: none;
}
.el-table__body-wrapper {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
