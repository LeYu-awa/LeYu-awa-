<template>
  <div>
    <el-card style="height: calc(50vh - 40px);">
      <template #header>
        <div class="card-header">
          <span>销售前十产品</span>
          <div class="header-controls">
            <el-radio-group v-model="rangeLabel" size="small" @change="handleRangeChange">
              <el-radio-button label="7天">7天</el-radio-button>
              <el-radio-button label="15天">15天</el-radio-button>
              <el-radio-button label="30天">30天</el-radio-button>
            </el-radio-group>
          </div>
        </div>
      </template>
      <div id="salesGoods" style="height: 100%; min-height: 300px;"></div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import moment from 'moment'
import { salesTopTenList } from '@/api/system'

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
  const chartDom = document.getElementById('salesGoods')
  if (chartDom) {
    chartInstance = echarts.init(chartDom)
    window.addEventListener('resize', () => chartInstance?.resize())
  }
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
    updateChart(resp)
  } catch (error) {
    console.error(error)
    updateChart([])
  } finally {
    loading.value = false
  }
}

const updateChart = (data: any[]) => {
  if (!chartInstance) return

  // G2: .interval().position('goods_name*total_sales_quantity').color('#50799e')
  const goodsNames = data.map(item => item.goods_name)
  const quantities = data.map(item => item.total_sales_quantity)

  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow'
      }
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: goodsNames,
      axisTick: {
        alignWithLabel: true
      }
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: '销量',
        type: 'bar',
        barWidth: '60%',
        data: quantities,
        itemStyle: {
          color: '#50799e'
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
