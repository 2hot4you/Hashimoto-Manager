<template>
  <div class="home-page">
    <!-- 欢迎卡片 -->
    <el-card class="welcome-card">
      <div class="welcome-content">
        <div class="welcome-text">
          <h1>甲功指标可视化工具</h1>
          <p class="welcome-desc">
            专为桥本氏甲状腺炎甲亢患者设计的甲状腺功能指标追踪和可视化工具，帮助您更好地管理病情和用药。
          </p>
          <div class="welcome-actions">
            <el-button type="primary" size="large" @click="$router.push('/add-test')">
              <el-icon><Plus /></el-icon>
              添加检查记录
            </el-button>
            <el-button size="large" @click="$router.push('/charts')">
              <el-icon><TrendCharts /></el-icon>
              查看趋势图表
            </el-button>
          </div>
        </div>
        <div class="welcome-image">
          <el-icon size="120" color="#409EFF">
            <DataAnalysis />
          </el-icon>
        </div>
      </div>
    </el-card>

    <!-- 统计卡片 -->
    <div class="stats-grid">
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-icon">
            <el-icon size="32" color="#67C23A">
              <Document />
            </el-icon>
          </div>
          <div class="stat-info">
            <div class="stat-number">{{ totalTests }}</div>
            <div class="stat-label">检查记录</div>
          </div>
        </div>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-icon">
            <el-icon size="32" color="#E6A23C">
              <Warning />
            </el-icon>
          </div>
          <div class="stat-info">
            <div class="stat-number">{{ abnormalCount }}</div>
            <div class="stat-label">异常指标</div>
          </div>
        </div>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-icon">
            <el-icon size="32" color="#409EFF">
              <Calendar />
            </el-icon>
          </div>
          <div class="stat-info">
            <div class="stat-number">{{ daysSinceLastTest }}</div>
            <div class="stat-label">距上次检查</div>
          </div>
        </div>
      </el-card>
    </div>

    <!-- 甲功指标说明 -->
    <el-card class="indicators-card">
      <template #header>
        <div class="card-header">
          <span>甲功指标说明（桥本氏甲状腺炎）</span>
        </div>
      </template>
      
      <div class="indicators-grid">
        <div v-for="indicator in indicators" :key="indicator.name" class="indicator-item">
          <div class="indicator-header">
            <h4>{{ indicator.name }}</h4>
            <el-tag :type="indicator.tagType" size="small">
              {{ indicator.range }}
            </el-tag>
          </div>
          <p class="indicator-desc">{{ indicator.description }}</p>
        </div>
      </div>
    </el-card>

    <!-- 最近检查记录 -->
    <el-card v-if="recentTests.length > 0" class="recent-tests-card">
      <template #header>
        <div class="card-header">
          <span>最近检查记录</span>
          <el-button type="text" @click="$router.push('/tests')">
            查看全部
            <el-icon><ArrowRight /></el-icon>
          </el-button>
        </div>
      </template>
      
      <div class="recent-tests-list">
        <div v-for="test in recentTests" :key="test.id" class="recent-test-item">
          <div class="test-date">
            {{ formatDate(test.test_date) }}
          </div>
          <div class="test-indicators">
            <el-tag
              v-for="(value, key) in getTestValues(test)"
              :key="key"
              :type="isAbnormal(key, value) ? 'danger' : 'success'"
              size="small"
              class="indicator-tag"
            >
              {{ key }}: {{ value }}
            </el-tag>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import axios from 'axios'
import dayjs from 'dayjs'

const totalTests = ref(0)
const abnormalCount = ref(0)
const daysSinceLastTest = ref(0)
const recentTests = ref([])
const references = ref([])

const indicators = [
  {
    name: 'TSH',
    range: '0.35-5.1 mIU/L',
    tagType: 'success',
    description: '促甲状腺激素，调节甲状腺功能的重要激素'
  },
  {
    name: 'FT3',
    range: '2.76-6.45 pmol/L',
    tagType: 'success',
    description: '游离三碘甲状腺原氨酸，活性甲状腺激素'
  },
  {
    name: 'FT4',
    range: '11.20-23.81 pmol/L',
    tagType: 'success',
    description: '游离甲状腺素，主要的甲状腺激素'
  },
  {
    name: 'T3',
    range: '0.89-2.49 nmol/L',
    tagType: 'success',
    description: '总三碘甲状腺原氨酸'
  },
  {
    name: 'T4',
    range: '64.35-186.62 nmol/L',
    tagType: 'success',
    description: '总甲状腺素'
  },
  {
    name: 'TPO-Ab',
    range: '<9 IU/mL',
    tagType: 'success',
    description: '抗甲状腺过氧化物酶抗体，桥本氏甲状腺炎重要指标'
  },
  {
    name: 'Anti-Tg',
    range: '<4 IU/mL',
    tagType: 'success',
    description: '抗甲状腺球蛋白抗体，桥本氏甲状腺炎的特异性指标'
  }
]

// 获取统计数据
const fetchStats = async () => {
  try {
    // 获取检查记录总数和最近记录
    const testsResponse = await axios.get('/api/v1/thyroid/tests?page=1&page_size=5')
    const tests = testsResponse.data.data
    totalTests.value = testsResponse.data.pagination.total
    recentTests.value = tests

    // 计算距离上次检查的天数
    if (tests.length > 0) {
      const lastTestDate = dayjs(tests[0].test_date)
      daysSinceLastTest.value = dayjs().diff(lastTestDate, 'day')
    }

    // 获取参考范围
    const refResponse = await axios.get('/api/v1/thyroid/references')
    references.value = refResponse.data.data

    // 计算异常指标数量
    let abnormalTotal = 0
    tests.forEach(test => {
      const testValues = getTestValues(test)
      Object.keys(testValues).forEach(key => {
        if (isAbnormal(key, testValues[key])) {
          abnormalTotal++
        }
      })
    })
    abnormalCount.value = abnormalTotal

  } catch (error) {
    console.error('获取统计数据失败:', error)
  }
}

// 获取检查记录的值
const getTestValues = (test) => {
  const values = {}
  if (test.tsh !== null) values.TSH = test.tsh
  if (test.ft3 !== null) values.FT3 = test.ft3
  if (test.ft4 !== null) values.FT4 = test.ft4
  if (test.t3 !== null) values.T3 = test.t3
  if (test.t4 !== null) values.T4 = test.t4
  if (test.tpo_ab !== null) values['TPO-Ab'] = test.tpo_ab
  if (test.anti_tg !== null) values['Anti-Tg'] = test.anti_tg
  return values
}

// 判断指标是否异常
const isAbnormal = (indicator, value) => {
  const ref = references.value.find(r => r.indicator === indicator)
  if (!ref || value === null || value === undefined) return false
  return value < ref.min_value || value > ref.max_value
}

// 格式化日期
const formatDate = (dateString) => {
  return dayjs(dateString).format('YYYY-MM-DD')
}

onMounted(() => {
  fetchStats()
})
</script>

<style scoped>
.home-page {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.welcome-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
}

.welcome-card :deep(.el-card__body) {
  padding: 40px;
}

.welcome-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 40px;
}

.welcome-text h1 {
  font-size: 32px;
  margin: 0 0 16px 0;
  font-weight: 700;
}

.welcome-desc {
  font-size: 18px;
  margin: 0 0 32px 0;
  opacity: 0.9;
  line-height: 1.6;
}

.welcome-actions {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}

.welcome-image {
  flex-shrink: 0;
  opacity: 0.8;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

.stat-card {
  transition: transform 0.2s ease;
}

.stat-card:hover {
  transform: translateY(-4px);
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-icon {
  flex-shrink: 0;
}

.stat-number {
  font-size: 28px;
  font-weight: 700;
  color: #333;
  line-height: 1;
}

.stat-label {
  font-size: 14px;
  color: #666;
  margin-top: 4px;
}

.indicators-card,
.recent-tests-card {
  margin-top: 8px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 600;
}

.indicators-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 24px;
}

.indicator-item {
  padding: 20px;
  border: 1px solid #eee;
  border-radius: 8px;
  background: #fafafa;
}

.indicator-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.indicator-header h4 {
  margin: 0;
  color: #333;
  font-size: 16px;
}

.indicator-desc {
  margin: 0;
  color: #666;
  font-size: 14px;
  line-height: 1.5;
}

.recent-tests-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.recent-test-item {
  padding: 16px;
  border: 1px solid #eee;
  border-radius: 8px;
  background: #fafafa;
}

.test-date {
  font-weight: 600;
  color: #333;
  margin-bottom: 12px;
}

.test-indicators {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.indicator-tag {
  font-size: 12px;
}

/* 响应式设计 */
@media (max-width: 767px) {
  .welcome-content {
    flex-direction: column;
    text-align: center;
    gap: 24px;
  }
  
  .welcome-text h1 {
    font-size: 24px;
  }
  
  .welcome-desc {
    font-size: 16px;
  }
  
  .welcome-actions {
    justify-content: center;
  }
  
  .stats-grid {
    grid-template-columns: 1fr;
  }
  
  .indicators-grid {
    grid-template-columns: 1fr;
  }
  
  .indicator-item {
    padding: 16px;
  }
  
  .welcome-card :deep(.el-card__body) {
    padding: 24px;
  }
}
</style>
