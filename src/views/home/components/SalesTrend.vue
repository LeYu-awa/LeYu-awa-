<template>
  <div>
    <el-card shadow="always" class="box-shadow" style="height: 400px;">
      <div class="page-title-container">
        <div class="page-title">销售走势</div>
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
import { salesTrendList } from '@/api/system'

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
    const resp: any = await salesTrendList(form)
    // 后端返回的数据结构通常是 [{date: '2024-01-01', total_sales_amount: 100}, ...]
    updateChart(resp || [])
  } catch (error) {
    console.error('获取销售走势数据失败:', error)
    updateChart([]) 
  } finally {
    loading.value = false
  }
}

const updateChart = (data: any[]) => {
  if (!chartInstance) return

  // 按日期排序
  data.sort((a, b) => moment(a.date).valueOf() - moment(b.date).valueOf())
  
  const dates = data.map(item => item.date)
  const values = data.map(item => item.total_sales_amount)

  const option = {
    tooltip: {
      trigger: 'axis',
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
      boundaryGap: false,
      data: dates,
      axisLine: { lineStyle: { color: '#eee' } },
      axisLabel: { color: '#999' }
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
        name: '销售额',
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 8,
        itemStyle: {
          color: '#50799e',
          borderWidth: 2,
          borderColor: '#fff'
        },
        lineStyle: {
          width: 3,
          shadowBlur: 10,
          shadowColor: 'rgba(80, 121, 158, 0.3)'
        },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(80, 121, 158, 0.3)' },
            { offset: 1, color: 'rgba(80, 121, 158, 0)' }
          ])
        },
        data: values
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
