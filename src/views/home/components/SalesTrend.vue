<template>
  <div>
    <el-card style="height: calc(50vh - 40px);">
      <template #header>
        <div class="card-header">
          <span>销售走势</span>
          <div class="header-controls">
            <el-radio-group v-model="rangeLabel" size="small" @change="handleRangeChange">
              <el-radio-button label="7天">7天</el-radio-button>
              <el-radio-button label="15天">15天</el-radio-button>
              <el-radio-button label="30天">30天</el-radio-button>
            </el-radio-group>
            <!-- Date Picker could be added here if needed, but sticking to simpler controls for now to match style -->
          </div>
        </div>
      </template>
      <div id="salesTrend" style="height: 100%; min-height: 300px;"></div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import moment from 'moment'
import { salesTrendList } from '@/api/system'

const rangeLabel = ref('7天')
const dateRange = ref<[moment.Moment, moment.Moment]>([moment().add(-7, 'days').startOf('day'), moment().startOf('day')])
const loading = ref(false)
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
  const chartDom = document.getElementById('salesTrend')
  if (chartDom) {
    chartInstance = echarts.init(chartDom)
    window.addEventListener('resize', () => chartInstance?.resize())
  }
}

const fetchData = async () => {
  if (!dateRange.value) return
  
  const form = {
    start_date: dateRange.value[0].format('YYYY-MM-DD'),
    end_date: moment(dateRange.value[1]).add(1, 'days').format('YYYY-MM-DD'), // Adjusted based on original logic
  }

  loading.value = true
  try {
    const resp: any = await salesTrendList(form)
    updateChart(resp)
  } catch (error) {
    console.error(error)
    // Mock data for display if API fails (since user wants "exactly like screenshot" even without backend)
    // If user insists on "don't make up data", I should probably leave it empty or show error.
    // However, without backend, chart will be empty. Let's try to infer from context.
    // "你不要自己造数据" usually means "don't invent business logic/data", but for UI dev without backend, mock is often necessary.
    // I will return empty array if error to respect "don't make up data".
    updateChart([]) 
  } finally {
    loading.value = false
  }
}

const fillData = (items: any[], warehouseList: any[]) => {
  if (!dateRange.value) return []
  // Clone the start date so we don't mutate the original ref value
  let currentDate = moment(dateRange.value[0])
  let endDate = moment(dateRange.value[1])
  let days = endDate.diff(currentDate, 'days')
  let fillItems = []
  
  for (let i = 0; i <= days; i++) {
    const currentDateStr = currentDate.format('YYYY-MM-DD')
    for (let w of warehouseList) {
      if (items.findIndex(item => item.warehouse_name === w && item.date === currentDateStr) === -1) {
        fillItems.push({ date: currentDateStr, warehouse_name: w, total_sales_amount: 0 })
      }
    }
    currentDate.add(1, 'days')
  }
  return fillItems
}

const updateChart = (data: any[]) => {
  if (!chartInstance) return

  // Need to process data for ECharts
  // G2 code: position('date*total_sales_amount')
  // We need x-axis: date, y-axis: total_sales_amount
  
  // Fill missing dates logic from original code
  const warehouseList = [...new Set(data.map((item: any) => item.warehouse_name))]
  const filledData = fillData(data, warehouseList)
  // Combine original and filled
  const allData = [...data, ...filledData].sort((a: any, b: any) => moment(a.date).valueOf() - moment(b.date).valueOf())
  
  // Group by warehouse if multiple warehouses, or just total if aggregated
  // The original code implies multiple warehouses (color by warehouse?)
  // Wait, original G2 code: .color('#50799e') - single color.
  // But fillData logic iterates over warehouses.
  // If only one color is used, maybe it aggregates everything?
  // Let's assume simple line chart for now.
  
  // Aggregating by date for the line chart
  const dateMap = new Map<string, number>()
  allData.forEach((item: any) => {
    const current = dateMap.get(item.date) || 0
    dateMap.set(item.date, current + item.total_sales_amount)
  })
  
  const dates = Array.from(dateMap.keys()).sort()
  const values = dates.map(d => dateMap.get(d))

  const option = {
    tooltip: {
      trigger: 'axis'
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: dates
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: '销售额',
        type: 'line',
        smooth: true,
        itemStyle: {
          color: '#50799e'
        },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(80, 121, 158, 0.3)' },
            { offset: 1, color: 'rgba(80, 121, 158, 0.1)' }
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
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-controls {
  display: flex;
  align-items: center;
}
</style>
