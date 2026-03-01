<template>
  <div class="home-container">
    <!-- 统计提示区 -->
    <el-alert
      title="未完成订单提醒"
      type="warning"
      description="当前有 5 个订单即将超期，请及时处理。"
      show-icon
      class="mb-4"
    />

    <!-- 快捷操作区 -->
    <el-card class="mb-4">
      <template #header>
        <div class="card-header">
          <span>订单查询快捷操作</span>
        </div>
      </template>
      <div class="query-area">
        <el-date-picker
          v-model="queryDate"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          style="margin-right: 15px"
        />
        <el-button type="primary" :icon="Search" @click="handleQuickQuery">查询</el-button>
      </div>
    </el-card>

    <!-- 模块入口卡片 -->
    <el-row :gutter="20">
      <el-col :span="8" v-for="item in modules" :key="item.path" class="mb-4">
        <el-card shadow="hover" class="module-card" @click="router.push(item.path)">
          <div class="module-content">
            <el-icon :size="40" :color="item.color">
              <component :is="item.icon" />
            </el-icon>
            <div class="module-info">
              <h3>{{ item.title }}</h3>
              <p>{{ item.desc }}</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Search, List, Tools, Checked, Box, Setting, DataLine } from '@element-plus/icons-vue'

const router = useRouter()
const queryDate = ref('')

const modules = [
  {
    title: '订单录入',
    desc: '新订单信息录入与管理',
    path: '/order/entry',
    icon: List,
    color: '#409EFF'
  },
  {
    title: '生产派工',
    desc: '生产任务分配与调度',
    path: '/production/dispatch',
    icon: Tools,
    color: '#E6A23C'
  },
  {
    title: '检验录入',
    desc: '产品质量检验结果记录',
    path: '/inspection/entry',
    icon: Checked,
    color: '#67C23A'
  },
  {
    title: '产品入库',
    desc: '成品入库登记',
    path: '/stock/in',
    icon: Box,
    color: '#F56C6C'
  },
  {
    title: '综合查询',
    desc: '多维度数据查询与分析',
    path: '/query/comprehensive',
    icon: DataLine,
    color: '#909399'
  },
  {
    title: '基础信息',
    desc: '客户、班组、工艺管理',
    path: '/basic/customer',
    icon: Setting,
    color: '#303133'
  }
]

const handleQuickQuery = () => {
  // 跳转到订单查询页并带上参数（后续实现）
  router.push('/order/query')
}
</script>

<style scoped>
.mb-4 {
  margin-bottom: 20px;
}
.query-area {
  display: flex;
  align-items: center;
}
.module-card {
  cursor: pointer;
  transition: all 0.3s;
}
.module-card:hover {
  transform: translateY(-5px);
}
.module-content {
  display: flex;
  align-items: center;
}
.module-info {
  margin-left: 20px;
}
.module-info h3 {
  margin: 0 0 5px 0;
  font-size: 18px;
}
.module-info p {
  margin: 0;
  color: #909399;
  font-size: 14px;
}
</style>
