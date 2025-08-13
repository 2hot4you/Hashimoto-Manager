<template>
  <div class="charts-page">
    <!-- 页面标题 -->
    <div class="page-header">
      <div class="header-title">
        <h2>趋势图表</h2>
        <p>可视化查看甲功指标的变化趋势（桥本氏甲状腺炎）</p>
      </div>
      <div class="header-actions">
        <el-button @click="refreshData">
          <el-icon><Refresh /></el-icon>
          刷新数据
        </el-button>
      </div>
    </div>

    <!-- 图表选项 -->
    <el-card class="options-card">
      <div class="options-content">
        <div class="option-item">
          <label>显示指标：</label>
          <el-checkbox-group v-model="selectedIndicators" @change="updateChart">
            <el-checkbox
              v-for="indicator in availableIndicators"
              :key="indicator.key"
              :label="indicator.key"
              :disabled="loading"
            >
              {{ indicator.name }}
            </el-checkbox>
          </el-checkbox-group>
        </div>
        
        <div class="option-item">
          <label>显示记录数：</label>
          <el-select v-model="recordLimit" @change="fetchTrendData" :disabled="loading">
            <el-option label="最近10次" :value="10" />
            <el-option label="最近20次" :value="20" />
            <el-option label="最近50次" :value="50" />
            <el-option label="全部记录" :value="999" />
          </el-select>
        </div>
        
        <div class="option-item">
          <label>显示参考线：</label>
          <el-switch v-model="showReference" @change="updateChart" :disabled="loading" />
        </div>
      </div>
    </el-card>

    <!-- 图表区域 -->
    <el-card v-loading="loading" class="chart-card">
      <div v-if="!loading && trendsData.dates && trendsData.dates.length === 0" class="empty-state">
        <el-empty description="暂无检查记录">
          <el-button type="primary" @click="$router.push('/add-test')">
            添加检查记录
          </el-button>
        </el-empty>
      </div>
      
      <div v-else class="chart-container">
        <div ref="chartRef" class="chart" />
      </div>
    </el-card>

    <!-- 数据统计 -->
    <div v-if="trendsData.dates && trendsData.dates.length > 0" class="stats-grid">
      <el-card
        v-for="indicator in selectedIndicators"
        :key="indicator"
        class="stat-card"
      >
        <div class="stat-header">
          <h4>{{ getIndicatorName(indicator) }}</h4>
          <el-tag :type="getIndicatorTagType(indicator)" size="small">
            {{ getIndicatorReference(indicator) }}
          </el-tag>
        </div>
        
        <div class="stat-values">
          <div class="stat-item">
            <span class="stat-label">最新值</span>
            <span class="stat-value" :class="getValueClass(indicator, getLatestValue(indicator))">
              {{ getLatestValue(indicator) || '-' }}
            </span>
          </div>
          
          <div class="stat-item">
            <span class="stat-label">平均值</span>
            <span class="stat-value">
              {{ getAverageValue(indicator) || '-' }}
            </span>
          </div>
          
          <div class="stat-item">
            <span class="stat-label">变化趋势</span>
            <span class="stat-trend" :class="getTrendClass(indicator)">
              <el-icon>
                <component :is="getTrendIcon(indicator)" />
              </el-icon>
              {{ getTrendText(indicator) }}
            </span>
          </div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'
import * as echarts from 'echarts'
import dayjs from 'dayjs'

const chartRef = ref()
const loading = ref(false)
const trendsData = ref({})
const selectedIndicators = ref(['TSH', 'FT3', 'FT4', 'T3', 'T4', 'TPO-Ab', 'Anti-Tg'])
const recordLimit = ref(50)
const showReference = ref(true)
let chartInstance = null

const availableIndicators = [
  { key: 'TSH', name: 'TSH (促甲状腺激素)' },
  { key: 'FT3', name: 'FT3 (游离T3)' },
  { key: 'FT4', name: 'FT4 (游离T4)' },
  { key: 'T3', name: 'T3 (总T3)' },
  { key: 'T4', name: 'T4 (总T4)' },
  { key: 'TPO-Ab', name: 'TPO-Ab (抗TPO抗体)' },
  { key: 'Anti-Tg', name: 'Anti-Tg (抗甲状腺球蛋白抗体)' }
]

// 获取趋势数据
const fetchTrendData = async () => {
  loading.value = true
  try {
    const response = await axios.get('/api/v1/thyroid/trends', {
      params: { limit: recordLimit.value }
    })
    trendsData.value = response.data
    await nextTick()
    updateChart()
  } catch (error) {
    ElMessage.error('获取趋势数据失败')
    console.error('获取趋势数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 更新图表
const updateChart = () => {
  if (!chartRef.value || !trendsData.value.dates) return
  
  // 销毁已存在的图表实例
  if (chartInstance) {
    chartInstance.dispose()
  }
  
  // 创建新的图表实例
  chartInstance = echarts.init(chartRef.value)
  
  // 构造系列数据
  const series = []
  const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399', '#C0C4CC', '#D4EDDA']
  
  selectedIndicators.value.forEach((indicator, index) => {
    const data = trendsData.value.trends[indicator] || []
    const color = colors[index % colors.length]
    
    // 添加数据系列
    series.push({
      name: getIndicatorName(indicator),
      type: 'line',
      data: data,
      smooth: true,
      symbol: 'circle',
      symbolSize: 6,
      lineStyle: {
        width: 2,
        color: color
      },
      itemStyle: {
        color: color
      },
      connectNulls: false
    })
    
    // 添加参考线
    if (showReference.value) {
      const reference = getReference(indicator)
      if (reference) {
        // 上限参考线
        if (reference.max_value < 999) {
          series.push({
            name: `${indicator} 上限`,
            type: 'line',
            data: new Array(trendsData.value.dates.length).fill(reference.max_value),
            lineStyle: {
              type: 'dashed',
              color: '#F56C6C',
              width: 1
            },
            symbol: 'none',
            silent: true,
            animation: false
          })
        }
        
        // 下限参考线
        if (reference.min_value > 0) {
          series.push({
            name: `${indicator} 下限`,
            type: 'line',
            data: new Array(trendsData.value.dates.length).fill(reference.min_value),
            lineStyle: {
              type: 'dashed',
              color: '#67C23A',
              width: 1
            },
            symbol: 'none',
            silent: true,
            animation: false
          })
        }
      }
    }
  })
  
  // 图表配置
  const option = {
    title: {
      text: '甲功指标趋势图（桥本氏甲状腺炎）',
      left: 'center',
      textStyle: {
        fontSize: 20,
        fontWeight: 600,
        color: '#333'
      }
    },
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(255, 255, 255, 0.95)',
      borderColor: '#ccc',
      borderWidth: 1,
      textStyle: {
        color: '#333'
      },
      axisPointer: {
        type: 'cross',
        crossStyle: {
          color: '#999'
        }
      },
      formatter: function(params) {
        let html = `<div style="font-weight: 600; margin-bottom: 8px; font-size: 14px;">${params[0].axisValue}</div>`
        
        params.forEach(param => {
          if (param.seriesName.includes('上限') || param.seriesName.includes('下限')) return
          
          const indicator = selectedIndicators.value.find(ind => getIndicatorName(ind) === param.seriesName)
          const reference = getReference(indicator)
          let status = '正常'
          let statusColor = '#67C23A'
          
          if (reference && param.value !== null) {
            if (param.value < reference.min_value || param.value > reference.max_value) {
              status = '异常'
              statusColor = '#F56C6C'
            }
          }
          
          html += `
            <div style="margin: 6px 0; display: flex; align-items: center;">
              <span style="display: inline-block; width: 12px; height: 12px; background-color: ${param.color}; border-radius: 50%; margin-right: 10px;"></span>
              <span style="flex: 1; font-size: 13px;">${param.seriesName}: </span>
              <span style="font-weight: 600; margin-right: 10px; font-size: 13px;">${param.value || '-'}</span>
              <span style="color: ${statusColor}; font-size: 12px; font-weight: 500;">${status}</span>
            </div>
          `
        })
        
        return html
      }
    },
    legend: {
      top: 50,
      type: 'scroll',
      pageButtonItemGap: 8,
      pageButtonGap: 15,
      pageIconSize: 14,
      itemGap: 20,
      textStyle: {
        fontSize: 12
      }
    },
    grid: {
      left: '5%',
      right: '5%',
      bottom: '12%',
      top: '20%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: trendsData.value.dates.map(date => dayjs(date).format('MM-DD')),
      axisLine: {
        lineStyle: {
          color: '#ddd'
        }
      },
      axisLabel: {
        color: '#666',
        fontSize: 12
      },
      axisTick: {
        alignWithLabel: true
      }
    },
    yAxis: {
      type: 'value',
      axisLine: {
        show: false
      },
      axisLabel: {
        color: '#666',
        fontSize: 11
      },
      splitLine: {
        lineStyle: {
          color: '#f0f0f0',
          type: 'dashed'
        }
      }
    },
    series: series,
    animation: true,
    animationDuration: 1000,
    animationEasing: 'cubicOut'
  }
  
  chartInstance.setOption(option)
  
  // 响应式处理
  const handleResize = () => {
    if (chartInstance) {
      chartInstance.resize()
    }
  }
  
  window.addEventListener('resize', handleResize)
}

// 获取指标名称
const getIndicatorName = (key) => {
  const indicator = availableIndicators.find(ind => ind.key === key)
  return indicator ? indicator.name : key
}

// 获取指标参考范围
const getReference = (indicator) => {
  if (!trendsData.value.references) return null
  return trendsData.value.references.find(ref => ref.indicator === indicator)
}

// 获取指标参考范围文本
const getIndicatorReference = (indicator) => {
  const ref = getReference(indicator)
  if (!ref) return ''
  
  if (indicator === 'TPO-Ab' || indicator === 'Anti-Tg') {
    return `<${ref.max_value} ${ref.unit}`
  }
  return `${ref.min_value}-${ref.max_value} ${ref.unit}`
}

// 获取指标标签类型
const getIndicatorTagType = (indicator) => {
  const typeMap = {
    'TSH': 'success',
    'FT3': 'success',
    'FT4': 'success',
    'T3': 'success',
    'T4': 'success',
    'TPO-Ab': 'success',
    'Anti-Tg': 'success'
  }
  return typeMap[indicator] || 'success'
}

// 获取最新值
const getLatestValue = (indicator) => {
  const data = trendsData.value.trends[indicator] || []
  for (let i = data.length - 1; i >= 0; i--) {
    if (data[i] !== null && data[i] !== undefined) {
      return data[i]
    }
  }
  return null
}

// 获取平均值
const getAverageValue = (indicator) => {
  const data = trendsData.value.trends[indicator] || []
  const validValues = data.filter(val => val !== null && val !== undefined)
  if (validValues.length === 0) return null
  
  const sum = validValues.reduce((acc, val) => acc + val, 0)
  return sum / validValues.length
}

// 获取值的样式类
const getValueClass = (indicator, value) => {
  if (!value) return ''
  
  const ref = getReference(indicator)
  if (!ref) return ''
  
  const numValue = parseFloat(value)
  if (numValue < ref.min_value || numValue > ref.max_value) {
    return 'abnormal-value'
  }
  return 'normal-value'
}

// 获取趋势
const getTrend = (indicator) => {
  const data = trendsData.value.trends[indicator] || []
  const validValues = data.filter(val => val !== null && val !== undefined)
  if (validValues.length < 2) return 'stable'
  
  const recent = validValues.slice(-3) // 最近3个值
  if (recent.length < 2) return 'stable'
  
  const diff = recent[recent.length - 1] - recent[0]
  const threshold = recent[0] * 0.1 // 10%的变化阈值
  
  if (Math.abs(diff) < threshold) return 'stable'
  return diff > 0 ? 'up' : 'down'
}

// 获取趋势样式类
const getTrendClass = (indicator) => {
  const trend = getTrend(indicator)
  return `trend-${trend}`
}

// 获取趋势图标
const getTrendIcon = (indicator) => {
  const trend = getTrend(indicator)
  const iconMap = {
    'up': 'ArrowUp',
    'down': 'ArrowDown',
    'stable': 'Minus'
  }
  return iconMap[trend]
}

// 获取趋势文本
const getTrendText = (indicator) => {
  const trend = getTrend(indicator)
  const textMap = {
    'up': '上升',
    'down': '下降',
    'stable': '稳定'
  }
  return textMap[trend]
}

// 刷新数据
const refreshData = () => {
  fetchTrendData()
}

onMounted(() => {
  fetchTrendData()
})

onUnmounted(() => {
  if (chartInstance) {
    chartInstance.dispose()
  }
  window.removeEventListener('resize', () => {
    if (chartInstance) {
      chartInstance.resize()
    }
  })
})
</script>

<style scoped>
.charts-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 20px;
}

.header-title h2 {
  margin: 0 0 8px 0;
  color: #333;
  font-size: 24px;
}

.header-title p {
  margin: 0;
  color: #666;
  font-size: 14px;
}

.options-card {
  margin-bottom: 8px;
}

.options-content {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
  align-items: center;
}

.option-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.option-item label {
  font-size: 14px;
  color: #333;
  white-space: nowrap;
  font-weight: 500;
}

.chart-card {
  min-height: 500px;
}

.chart-container {
  width: 100%;
  height: 100%;
}

.chart {
  width: 100%;
  height: 600px;
}

.empty-state {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 400px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.stat-card {
  transition: transform 0.2s ease;
}

.stat-card:hover {
  transform: translateY(-2px);
}

.stat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding-bottom: 8px;
  border-bottom: 1px solid #eee;
}

.stat-header h4 {
  margin: 0;
  color: #333;
  font-size: 16px;
}

.stat-values {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.stat-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.stat-value {
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.normal-value {
  color: #67C23A;
}

.abnormal-value {
  color: #F56C6C;
}

.stat-trend {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
  font-weight: 500;
}

.trend-up {
  color: #F56C6C;
}

.trend-down {
  color: #67C23A;
}

.trend-stable {
  color: #909399;
}

/* 响应式设计 */
@media (max-width: 767px) {
  .page-header {
    flex-direction: column;
    align-items: stretch;
  }
  
  .options-content {
    flex-direction: column;
    align-items: stretch;
    gap: 16px;
  }
  
  .option-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .chart {
    height: 450px;
  }
  
  .stats-grid {
    grid-template-columns: 1fr;
  }
  
  .stat-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
}

/* Checkbox组样式 */
.el-checkbox-group {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

@media (max-width: 767px) {
  .el-checkbox-group {
    flex-direction: column;
    gap: 8px;
  }
}
</style>
