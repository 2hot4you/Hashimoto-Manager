<template>
  <div class="test-list-page">
    <!-- 页面标题和操作 -->
    <div class="page-header">
      <div class="header-title">
        <h2>检查记录</h2>
        <p>管理您的甲功指标检查记录（桥本氏甲状腺炎）</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" @click="$router.push('/add-test')">
          <el-icon><Plus /></el-icon>
          添加记录
        </el-button>
      </div>
    </div>

    <!-- 筛选和搜索 -->
    <el-card class="filter-card">
      <div class="filter-content">
        <div class="filter-item">
          <label>日期范围：</label>
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
            @change="handleDateRangeChange"
          />
        </div>
        <div class="filter-actions">
          <el-button @click="resetFilters">重置</el-button>
          <el-button type="primary" @click="refreshData">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </div>
    </el-card>

    <!-- 检查记录表格 -->
    <el-card class="table-card">
      <el-table
        v-loading="loading"
        :data="testList"
        stripe
        style="width: 100%"
        :default-sort="{ prop: 'test_date', order: 'descending' }"
        table-layout="auto"
      >
        <el-table-column prop="test_date" label="检查日期" min-width="110" sortable>
          <template #default="scope">
            {{ formatDate(scope.row.test_date) }}
          </template>
        </el-table-column>
        
        <el-table-column prop="tsh" label="TSH" min-width="70">
          <template #default="scope">
            <span v-if="scope.row.tsh !== null" :class="getIndicatorClass('TSH', scope.row.tsh)">
              {{ scope.row.tsh }}
            </span>
            <span v-else class="no-data">-</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="ft3" label="FT3" min-width="70">
          <template #default="scope">
            <span v-if="scope.row.ft3 !== null" :class="getIndicatorClass('FT3', scope.row.ft3)">
              {{ scope.row.ft3 }}
            </span>
            <span v-else class="no-data">-</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="ft4" label="FT4" min-width="70">
          <template #default="scope">
            <span v-if="scope.row.ft4 !== null" :class="getIndicatorClass('FT4', scope.row.ft4)">
              {{ scope.row.ft4 }}
            </span>
            <span v-else class="no-data">-</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="t3" label="T3" min-width="70">
          <template #default="scope">
            <span v-if="scope.row.t3 !== null" :class="getIndicatorClass('T3', scope.row.t3)">
              {{ scope.row.t3 }}
            </span>
            <span v-else class="no-data">-</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="t4" label="T4" min-width="70">
          <template #default="scope">
            <span v-if="scope.row.t4 !== null" :class="getIndicatorClass('T4', scope.row.t4)">
              {{ scope.row.t4 }}
            </span>
            <span v-else class="no-data">-</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="tpo_ab" label="TPO-Ab" min-width="90">
          <template #default="scope">
            <span v-if="scope.row.tpo_ab !== null" :class="getIndicatorClass('TPO-Ab', scope.row.tpo_ab)">
              {{ scope.row.tpo_ab }}
            </span>
            <span v-else class="no-data">-</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="anti_tg" label="Anti-Tg" min-width="80">
          <template #default="scope">
            <span v-if="scope.row.anti_tg !== null" :class="getIndicatorClass('Anti-Tg', scope.row.anti_tg)">
              {{ scope.row.anti_tg }}
            </span>
            <span v-else class="no-data">-</span>
          </template>
        </el-table-column>
        
        <el-table-column label="异常指标" min-width="120">
          <template #default="scope">
            <div class="abnormal-indicators">
              <el-tag
                v-for="indicator in getAbnormalIndicators(scope.row)"
                :key="indicator"
                type="danger"
                size="small"
                class="abnormal-tag"
              >
                {{ indicator }}
              </el-tag>
              <span v-if="getAbnormalIndicators(scope.row).length === 0" class="normal-text">
                正常
              </span>
            </div>
          </template>
        </el-table-column>
        
        <el-table-column label="操作" min-width="180" fixed="right">
          <template #default="scope">
            <div class="action-buttons">
              <el-button
                type="primary"
                size="small"
                link
                @click="viewDetail(scope.row)"
              >
                <el-icon><View /></el-icon>
                查看
              </el-button>
              <el-button
                type="warning"
                size="small"
                link
                @click="editTest(scope.row.id)"
              >
                <el-icon><Edit /></el-icon>
                编辑
              </el-button>
              <el-button
                type="danger"
                size="small"
                link
                @click="deleteTest(scope.row)"
              >
                <el-icon><Delete /></el-icon>
                删除
              </el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 详情弹窗 -->
    <el-dialog
      v-model="detailVisible"
      title="检查记录详情"
      width="90%"
      :max-width="600"
    >
      <div v-if="selectedTest" class="detail-content">
        <div class="detail-header">
          <h3>{{ formatDate(selectedTest.test_date) }} 检查记录</h3>
        </div>
        
        <div class="detail-indicators">
          <div
            v-for="(value, key) in getTestValues(selectedTest)"
            :key="key"
            class="detail-indicator"
          >
            <div class="indicator-name">{{ key }}</div>
            <div class="indicator-value" :class="getIndicatorClass(key, value)">
              {{ value }}
              <span class="indicator-unit">{{ getIndicatorUnit(key) }}</span>
            </div>
            <div class="indicator-reference">
              正常范围: {{ getIndicatorReference(key) }}
            </div>
          </div>
        </div>
        
        <div v-if="selectedTest.medication" class="detail-section">
          <h4>用药信息</h4>
          <p>{{ selectedTest.medication }}</p>
        </div>
        
        <div v-if="selectedTest.notes" class="detail-section">
          <h4>备注</h4>
          <p>{{ selectedTest.notes }}</p>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'
import dayjs from 'dayjs'
import { useRouter } from 'vue-router'

const router = useRouter()

const loading = ref(false)
const testList = ref([])
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const dateRange = ref([])
const references = ref([])
const detailVisible = ref(false)
const selectedTest = ref(null)

// 获取检查记录列表
const fetchTestList = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      page_size: pageSize.value
    }
    
    const response = await axios.get('/api/v1/thyroid/tests', { params })
    testList.value = response.data.data
    total.value = response.data.pagination.total
  } catch (error) {
    ElMessage.error('获取检查记录失败')
    console.error('获取检查记录失败:', error)
  } finally {
    loading.value = false
  }
}

// 获取参考范围
const fetchReferences = async () => {
  try {
    const response = await axios.get('/api/v1/thyroid/references')
    references.value = response.data.data
  } catch (error) {
    console.error('获取参考范围失败:', error)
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

// 获取指标样式类
const getIndicatorClass = (indicator, value) => {
  if (value === null || value === undefined) return ''
  const ref = references.value.find(r => r.indicator === indicator)
  if (!ref) return ''
  
  if (value < ref.min_value || value > ref.max_value) {
    return 'abnormal-value'
  }
  return 'normal-value'
}

// 获取异常指标
const getAbnormalIndicators = (test) => {
  const abnormal = []
  const values = getTestValues(test)
  
  Object.keys(values).forEach(key => {
    const ref = references.value.find(r => r.indicator === key)
    if (ref) {
      const value = values[key]
      if (value < ref.min_value || value > ref.max_value) {
        abnormal.push(key)
      }
    }
  })
  
  return abnormal
}

// 获取指标单位
const getIndicatorUnit = (indicator) => {
  const ref = references.value.find(r => r.indicator === indicator)
  return ref ? ref.unit : ''
}

// 获取指标参考范围
const getIndicatorReference = (indicator) => {
  const ref = references.value.find(r => r.indicator === indicator)
  if (!ref) return ''
  
  if (indicator === 'Anti-TPO' || indicator === 'TRAb') {
    return `<${ref.max_value} ${ref.unit}`
  }
  return `${ref.min_value}-${ref.max_value} ${ref.unit}`
}

// 格式化日期
const formatDate = (dateString) => {
  return dayjs(dateString).format('YYYY-MM-DD')
}

// 查看详情
const viewDetail = (test) => {
  selectedTest.value = test
  detailVisible.value = true
}

// 编辑记录
const editTest = (id) => {
  router.push(`/edit-test/${id}`)
}

// 删除记录
const deleteTest = (test) => {
  ElMessageBox.confirm(
    `确定要删除 ${formatDate(test.test_date)} 的检查记录吗？`,
    '确认删除',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    }
  ).then(async () => {
    try {
      await axios.delete(`/api/v1/thyroid/tests/${test.id}`)
      ElMessage.success('删除成功')
      fetchTestList()
    } catch (error) {
      ElMessage.error('删除失败')
      console.error('删除失败:', error)
    }
  }).catch(() => {
    // 用户取消删除
  })
}

// 处理分页大小变化
const handleSizeChange = (size) => {
  pageSize.value = size
  currentPage.value = 1
  fetchTestList()
}

// 处理页码变化
const handleCurrentChange = (page) => {
  currentPage.value = page
  fetchTestList()
}

// 处理日期范围变化
const handleDateRangeChange = () => {
  // TODO: 实现日期筛选
  console.log('日期筛选:', dateRange.value)
}

// 重置筛选
const resetFilters = () => {
  dateRange.value = []
  currentPage.value = 1
  fetchTestList()
}

// 刷新数据
const refreshData = () => {
  fetchTestList()
}

onMounted(() => {
  fetchReferences()
  fetchTestList()
})
</script>

<style scoped>
.test-list-page {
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

.filter-card {
  margin-bottom: 8px;
}

.filter-content {
  display: flex;
  align-items: center;
  gap: 20px;
  flex-wrap: wrap;
}

.filter-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-item label {
  font-size: 14px;
  color: #333;
  white-space: nowrap;
}

.filter-actions {
  margin-left: auto;
  display: flex;
  gap: 8px;
}

.table-card :deep(.el-card__body) {
  padding: 0;
}

.normal-value {
  color: #67C23A;
  font-weight: 500;
}

.abnormal-value {
  color: #F56C6C;
  font-weight: 600;
}

.no-data {
  color: #C0C4CC;
}

.abnormal-indicators {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.abnormal-tag {
  font-size: 10px;
}

.normal-text {
  color: #67C23A;
  font-size: 12px;
}

.action-buttons {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.pagination-wrapper {
  padding: 20px;
  display: flex;
  justify-content: center;
}

.detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.detail-header h3 {
  margin: 0;
  color: #333;
  text-align: center;
}

.detail-indicators {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 16px;
}

.detail-indicator {
  padding: 16px;
  border: 1px solid #eee;
  border-radius: 8px;
  background: #fafafa;
}

.indicator-name {
  font-weight: 600;
  color: #333;
  margin-bottom: 8px;
}

.indicator-value {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 4px;
}

.indicator-unit {
  font-size: 12px;
  color: #666;
  margin-left: 4px;
}

.indicator-reference {
  font-size: 12px;
  color: #999;
}

.detail-section {
  padding: 16px;
  border: 1px solid #eee;
  border-radius: 8px;
  background: #fafafa;
}

.detail-section h4 {
  margin: 0 0 12px 0;
  color: #333;
}

.detail-section p {
  margin: 0;
  color: #666;
  line-height: 1.6;
}

/* 响应式设计 */
@media (max-width: 767px) {
  .page-header {
    flex-direction: column;
    align-items: stretch;
  }
  
  .filter-content {
    flex-direction: column;
    align-items: stretch;
  }
  
  .filter-actions {
    margin-left: 0;
    justify-content: center;
  }
  
  .detail-indicators {
    grid-template-columns: 1fr;
  }
  
  .action-buttons {
    flex-direction: column;
    gap: 2px;
  }
}
</style>
