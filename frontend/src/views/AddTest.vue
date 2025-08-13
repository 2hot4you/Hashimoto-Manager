<template>
  <div class="add-test-page">
    <!-- 页面标题 -->
    <div class="page-header">
      <div class="header-title">
        <h2>{{ isEdit ? '编辑' : '添加' }}检查记录</h2>
        <p>{{ isEdit ? '修改您的甲功指标检查记录' : '记录您的甲功指标检查结果（桥本氏甲状腺炎）' }}</p>
      </div>
    </div>

    <el-card class="form-card">
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="120px"
        size="large"
      >
        <!-- 检查日期 -->
        <el-form-item label="检查日期" prop="test_date" required>
          <el-date-picker
            v-model="form.test_date"
            type="date"
            placeholder="选择检查日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
            style="width: 100%"
          />
        </el-form-item>

        <!-- 甲功指标 -->
        <div class="indicators-section">
          <h3>甲功指标（桥本氏甲状腺炎）</h3>
          <div class="indicators-grid">
            <!-- TSH -->
            <el-form-item label="TSH" prop="tsh">
              <div class="indicator-input">
                <el-input
                  v-model="form.tsh"
                  type="number"
                  step="any"
                  placeholder="请输入TSH值"
                  :class="getInputClass('TSH', form.tsh)"
                />
                <span class="unit">mIU/L</span>
              </div>
              <div class="reference-range">
                正常范围: 0.35-5.1 mIU/L
              </div>
            </el-form-item>

            <!-- FT3 -->
            <el-form-item label="FT3" prop="ft3">
              <div class="indicator-input">
                <el-input
                  v-model="form.ft3"
                  type="number"
                  step="any"
                  placeholder="请输入FT3值"
                  :class="getInputClass('FT3', form.ft3)"
                />
                <span class="unit">pmol/L</span>
              </div>
              <div class="reference-range">
                正常范围: 2.76-6.45 pmol/L
              </div>
            </el-form-item>

            <!-- FT4 -->
            <el-form-item label="FT4" prop="ft4">
              <div class="indicator-input">
                <el-input
                  v-model="form.ft4"
                  type="number"
                  step="any"
                  placeholder="请输入FT4值"
                  :class="getInputClass('FT4', form.ft4)"
                />
                <span class="unit">pmol/L</span>
              </div>
              <div class="reference-range">
                正常范围: 11.20-23.81 pmol/L
              </div>
            </el-form-item>

            <!-- T3 -->
            <el-form-item label="T3" prop="t3">
              <div class="indicator-input">
                <el-input
                  v-model="form.t3"
                  type="number"
                  step="any"
                  placeholder="请输入T3值"
                  :class="getInputClass('T3', form.t3)"
                />
                <span class="unit">nmol/L</span>
              </div>
              <div class="reference-range">
                正常范围: 0.89-2.49 nmol/L
              </div>
            </el-form-item>

            <!-- T4 -->
            <el-form-item label="T4" prop="t4">
              <div class="indicator-input">
                <el-input
                  v-model="form.t4"
                  type="number"
                  step="any"
                  placeholder="请输入T4值"
                  :class="getInputClass('T4', form.t4)"
                />
                <span class="unit">nmol/L</span>
              </div>
              <div class="reference-range">
                正常范围: 64.35-186.62 nmol/L
              </div>
            </el-form-item>

            <!-- TPO-Ab -->
            <el-form-item label="TPO-Ab" prop="tpo_ab">
              <div class="indicator-input">
                <el-input
                  v-model="form.tpo_ab"
                  type="number"
                  step="any"
                  placeholder="请输入TPO-Ab值"
                  :class="getInputClass('TPO-Ab', form.tpo_ab)"
                />
                <span class="unit">IU/mL</span>
              </div>
              <div class="reference-range">
                正常范围: &lt;9 IU/mL
              </div>
            </el-form-item>

            <!-- Anti-Tg -->
            <el-form-item label="Anti-Tg" prop="anti_tg">
              <div class="indicator-input">
                <el-input
                  v-model="form.anti_tg"
                  type="number"
                  step="any"
                  placeholder="请输入Anti-Tg值"
                  :class="getInputClass('Anti-Tg', form.anti_tg)"
                />
                <span class="unit">IU/mL</span>
              </div>
              <div class="reference-range">
                正常范围: &lt;4 IU/mL (桥本氏特异性指标)
              </div>
            </el-form-item>
          </div>
        </div>

        <!-- 用药信息 -->
        <el-form-item label="用药信息" prop="medication">
          <el-input
            v-model="form.medication"
            type="textarea"
            :rows="3"
            placeholder="请输入当前用药情况（可选）"
          />
        </el-form-item>

        <!-- 备注 -->
        <el-form-item label="备注" prop="notes">
          <el-input
            v-model="form.notes"
            type="textarea"
            :rows="3"
            placeholder="请输入备注信息（可选）"
          />
        </el-form-item>

        <!-- 操作按钮 -->
        <el-form-item class="form-actions">
          <div class="action-buttons">
            <el-button @click="goBack">
              取消
            </el-button>
            <el-button type="primary" @click="submitForm" :loading="submitting">
              {{ isEdit ? '更新' : '保存' }}记录
            </el-button>
          </div>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 异常指标提示 -->
    <el-card v-if="abnormalIndicators.length > 0" class="warning-card">
      <template #header>
        <div class="warning-header">
          <el-icon color="#E6A23C"><Warning /></el-icon>
          <span>异常指标提醒</span>
        </div>
      </template>
      <div class="warning-content">
        <p>检测到以下指标可能异常，请注意：</p>
        <div class="abnormal-list">
          <el-tag
            v-for="indicator in abnormalIndicators"
            :key="indicator"
            type="warning"
            size="large"
            class="abnormal-indicator"
          >
            {{ indicator }}
          </el-tag>
        </div>
        <p class="warning-note">
          <el-icon><InfoFilled /></el-icon>
          建议及时咨询医生，调整治疗方案。
        </p>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import axios from 'axios'
import dayjs from 'dayjs'

const route = useRoute()
const router = useRouter()
const formRef = ref()

const isEdit = computed(() => !!route.params.id)
const submitting = ref(false)
const references = ref([])

// 表单数据
const form = reactive({
  test_date: dayjs().format('YYYY-MM-DD'),
  tsh: null,
  ft3: null,
  ft4: null,
  t3: null,
  t4: null,
  tpo_ab: null,
  anti_tg: null,
  medication: '',
  notes: ''
})

// 表单验证规则 - 不限制小数点输入
const rules = {
  test_date: [
    { required: true, message: '请选择检查日期', trigger: 'change' }
  ]
  // 移除所有数字类型验证，允许灵活输入小数
}

// 异常指标计算
const abnormalIndicators = computed(() => {
  const abnormal = []
  const indicators = {
    'TSH': form.tsh,
    'FT3': form.ft3,
    'FT4': form.ft4,
    'T3': form.t3,
    'T4': form.t4,
    'TPO-Ab': form.tpo_ab,
    'Anti-Tg': form.anti_tg
  }
  
  Object.keys(indicators).forEach(key => {
    const value = indicators[key]
    if (value !== null && value !== undefined && value !== '') {
      const ref = references.value.find(r => r.indicator === key)
      if (ref && (value < ref.min_value || value > ref.max_value)) {
        abnormal.push(key)
      }
    }
  })
  
  return abnormal
})

// 获取输入框样式类
const getInputClass = (indicator, value) => {
  if (value === null || value === undefined || value === '') return ''
  
  const ref = references.value.find(r => r.indicator === indicator)
  if (!ref) return ''
  
  if (value < ref.min_value || value > ref.max_value) {
    return 'abnormal-input'
  }
  return 'normal-input'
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

// 加载编辑数据
const loadEditData = async () => {
  if (!isEdit.value) return
  
  try {
    const response = await axios.get(`/api/v1/thyroid/tests/${route.params.id}`)
    const data = response.data.data
    
    // 填充表单数据
    form.test_date = dayjs(data.test_date).format('YYYY-MM-DD')
    form.tsh = data.tsh
    form.ft3 = data.ft3
    form.ft4 = data.ft4
    form.t3 = data.t3
    form.t4 = data.t4
    form.tpo_ab = data.tpo_ab
    form.anti_tg = data.anti_tg
    form.medication = data.medication || ''
    form.notes = data.notes || ''
  } catch (error) {
    ElMessage.error('加载记录失败')
    console.error('加载记录失败:', error)
    goBack()
  }
}

// 提交表单
const submitForm = async () => {
  try {
    await formRef.value.validate()
    
    submitting.value = true
    
    // 准备提交数据
    const submitData = {
      test_date: form.test_date,
      tsh: parseFloat(form.tsh) || null,
      ft3: parseFloat(form.ft3) || null,
      ft4: parseFloat(form.ft4) || null,
      t3: parseFloat(form.t3) || null,
      t4: parseFloat(form.t4) || null,
      tpo_ab: parseFloat(form.tpo_ab) || null,
      anti_tg: parseFloat(form.anti_tg) || null,
      medication: form.medication || '',
      notes: form.notes || ''
    }
    
    if (isEdit.value) {
      // 更新记录
      await axios.put(`/api/v1/thyroid/tests/${route.params.id}`, submitData)
      ElMessage.success('记录更新成功')
    } else {
      // 创建记录
      await axios.post('/api/v1/thyroid/tests', submitData)
      ElMessage.success('记录保存成功')
    }
    
    goBack()
  } catch (error) {
    if (error.response) {
      ElMessage.error(error.response.data.error || '操作失败')
    } else {
      ElMessage.error('操作失败')
    }
    console.error('提交失败:', error)
  } finally {
    submitting.value = false
  }
}

// 返回上一页
const goBack = () => {
  router.push('/tests')
}

onMounted(() => {
  fetchReferences()
  if (isEdit.value) {
    loadEditData()
  }
})
</script>

<style scoped>
.add-test-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.page-header {
  margin-bottom: 8px;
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

.form-card {
  max-width: 800px;
  margin: 0 auto;
  width: 100%;
}

.indicators-section {
  margin: 24px 0;
}

.indicators-section h3 {
  margin: 0 0 20px 0;
  color: #333;
  font-size: 18px;
  padding-bottom: 8px;
  border-bottom: 2px solid #409EFF;
}

.indicators-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.indicator-input {
  display: flex;
  align-items: center;
  gap: 8px;
}

.indicator-input .el-input {
  flex: 1;
}

.unit {
  color: #666;
  font-size: 14px;
  white-space: nowrap;
  min-width: 60px;
}

.reference-range {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}

.normal-input :deep(.el-input__wrapper) {
  border-color: #67C23A;
}

.abnormal-input :deep(.el-input__wrapper) {
  border-color: #F56C6C;
}

.form-actions {
  margin-top: 32px;
}

.action-buttons {
  display: flex;
  justify-content: center;
  gap: 16px;
}

.warning-card {
  max-width: 800px;
  margin: 0 auto;
  width: 100%;
  border-color: #E6A23C;
}

.warning-header {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #E6A23C;
  font-weight: 600;
}

.warning-content {
  color: #333;
}

.warning-content p {
  margin: 0 0 16px 0;
}

.abnormal-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
}

.abnormal-indicator {
  font-size: 14px;
}

.warning-note {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  color: #E6A23C;
  margin: 0;
}

/* 响应式设计 */
@media (max-width: 767px) {
  .form-card,
  .warning-card {
    margin: 0;
  }
  
  .indicators-grid {
    grid-template-columns: 1fr;
    gap: 16px;
  }
  
  .action-buttons {
    flex-direction: column;
  }
  
  .abnormal-list {
    justify-content: center;
  }
}

/* 表单样式优化 */
.el-form-item {
  margin-bottom: 24px;
}

.el-form-item__label {
  font-weight: 600;
  color: #333;
}

.el-input--large {
  font-size: 16px;
}

.el-textarea__inner {
  font-family: inherit;
  resize: vertical;
}
</style>
