<template>
  <div>
    <el-card shadow="always" class="box-shadow" style="height: 400px;">
      <div class="page-title-container">
        <div class="page-title">销售前十产品</div>
        <div class="header-controls">
          <el-radio-group v-model="rangeLabel" size="small" @change="handleRangeChange">
            <el-radio-button label="7天">7天</el-radio-button>
            <el-radio-button label="15天">15天</el-radio-button>
            <el-radio-button label="30天">30天</el-radio-button>
          </el-radio-group>
        </div>
      </div>
      <div ref="chartRef" style="height: 320px; width: 100%;"></div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick, onUnmounted } from 'vue'
import * as echarts from 'echarts'
import moment from 'moment'
import { salesTopTenList } from '@/api/system'

const rangeLabel = ref('7天')
const dateRange = ref<[moment.Moment, moment.Moment]>([moment().add(-7, 'days').startOf('day'), moment().startOf('day')])
const loading = ref(false)
const chartRef = ref<HTMLElement | null>(null)
let chartInstance: echarts.ECharts | null = null

const ranges: Record<string, [moment.Moment, moment.Moment]> = {
  '7天': [moment().add(-7, 'days').startOf('day'), moment().startOf('day')],
  '15天': [moment().add(-15, 'days').startOf('day'), moment().startOf('day')],
  '30天': [moment().add(-30, 'days').startOf('day'), moment().startOf('day')],
}

const handleRangeChange = (val: string | number | boolean | undefined) => {
  const key = String(val ?? '7天')
  dateRange.value = ranges[key] ?? ranges['7天']!
  fetchData()
}

const initChart = () => {
  if (chartRef.value) {
    chartInstance = echarts.init(chartRef.value)
    window.addEventListener('resize', handleResize)
  }
}

const handleResize = () => {
  chartInstance?.resize()
}

const fetchData = async () => {
  if (!dateRange.value) return
  
  const form = {
    start_date: dateRange.value[0].format('YYYY-MM-DD'),
    end_date: moment(dateRange.value[1]).add(1, 'days').format('YYYY-MM-DD'),
  }

  loading.value = true
  try {
    const resp: any = await salesTopTenList(form)
    updateChart(Array.isArray(resp.data) ? resp.data : [])
  } catch (error) {
    console.error('获取销售排行数据失败:', error)
    updateChart([])
  } finally {
    loading.value = false
  }
}

const updateChart = (data: any[]) => {
  if (!chartInstance) return

  const goodsNames = data.map(item => item.goods_name)
  const quantities = data.map(item => item.total_sales_quantity)

  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      backgroundColor: 'rgba(255, 255, 255, 0.9)',
      borderWidth: 0,
      shadowBlur: 10,
      shadowColor: 'rgba(0, 0, 0, 0.1)',
      textStyle: { color: '#333' }
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: goodsNames,
      axisTick: { alignWithLabel: true },
      axisLine: { lineStyle: { color: '#eee' } },
      axisLabel: { 
        color: '#999',
        interval: 0,
        rotate: 30
      }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      axisTick: { show: false },
      splitLine: { lineStyle: { type: 'dashed', color: '#eee' } },
      axisLabel: { color: '#999' }
    },
    series: [
      {
        name: '销量',
        type: 'bar',
        barWidth: '40%',
        data: quantities,
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#50799e' },
            { offset: 1, color: '#7da1c2' }
          ]),
          borderRadius: [4, 4, 0, 0]
        },
        emphasis: {
          itemStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: '#3a5c7a' },
              { offset: 1, color: '#50799e' }
            ])
          }
        }
      }
    ]
  }

  chartInstance.setOption(option)
}

onMounted(() => {
  nextTick(() => {
    initChart()
    fetchData()
  })
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  chartInstance?.dispose()
})
</script>

<style scoped>
.box-shadow {
  box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08) !important;
  border: 1px solid #ebeef5 !important;
  transition: all 0.3s;
}
.box-shadow:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1) !important;
}
.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}
.header-controls {
  display: flex;
  align-items: center;
}
:deep(.el-card__body) {
  overflow: hidden !important;
}
</style>
