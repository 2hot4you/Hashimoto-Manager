<template>
  <div id="app">
    <!-- 顶部导航栏 -->
    <el-header class="app-header">
      <div class="header-content">
        <div class="logo">
          <el-icon size="24" color="#409EFF">
            <DataAnalysis />
          </el-icon>
          <span class="logo-text">甲功七项追踪</span>
        </div>
        
        <!-- 桌面端导航菜单 -->
        <el-menu
          v-if="!isMobile"
          :default-active="$route.path"
          class="desktop-menu"
          mode="horizontal"
          background-color="transparent"
          text-color="#333"
          active-text-color="#409EFF"
          router
        >
          <el-menu-item index="/">
            <el-icon><House /></el-icon>
            <span>首页</span>
          </el-menu-item>
          <el-menu-item index="/charts">
            <el-icon><TrendCharts /></el-icon>
            <span>趋势图表</span>
          </el-menu-item>
          <el-menu-item index="/tests">
            <el-icon><Document /></el-icon>
            <span>检查记录</span>
          </el-menu-item>
          <el-menu-item index="/add-test">
            <el-icon><Plus /></el-icon>
            <span>添加记录</span>
          </el-menu-item>
        </el-menu>
        
        <!-- 移动端菜单按钮 -->
        <el-button
          v-if="isMobile"
          type="text"
          @click="drawerVisible = true"
          class="mobile-menu-btn"
        >
          <el-icon size="20"><Menu /></el-icon>
        </el-button>
      </div>
    </el-header>

    <!-- 移动端抽屉菜单 -->
    <el-drawer
      v-model="drawerVisible"
      direction="rtl"
      size="280px"
      :with-header="false"
    >
      <div class="mobile-menu">
        <div class="mobile-logo">
          <el-icon size="32" color="#409EFF">
            <DataAnalysis />
          </el-icon>
          <span class="mobile-logo-text">甲功七项追踪</span>
        </div>
        
        <el-menu
          :default-active="$route.path"
          class="mobile-nav"
          router
          @select="drawerVisible = false"
        >
          <el-menu-item index="/">
            <el-icon><House /></el-icon>
            <span>首页</span>
          </el-menu-item>
          <el-menu-item index="/charts">
            <el-icon><TrendCharts /></el-icon>
            <span>趋势图表</span>
          </el-menu-item>
          <el-menu-item index="/tests">
            <el-icon><Document /></el-icon>
            <span>检查记录</span>
          </el-menu-item>
          <el-menu-item index="/add-test">
            <el-icon><Plus /></el-icon>
            <span>添加记录</span>
          </el-menu-item>
        </el-menu>
      </div>
    </el-drawer>

    <!-- 主要内容区域 -->
    <el-main class="app-main">
      <div class="main-content">
        <router-view />
      </div>
    </el-main>

    <!-- 底部版权信息 -->
    <el-footer class="app-footer">
      <div class="footer-content">
        <p>&copy; 2024 甲功七项可视化工具 - 为甲亢患者健康管理而设计</p>
      </div>
    </el-footer>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const drawerVisible = ref(false)
const isMobile = ref(false)

// 检测屏幕尺寸
const checkScreenSize = () => {
  isMobile.value = window.innerWidth < 768
}

onMounted(() => {
  checkScreenSize()
  window.addEventListener('resize', checkScreenSize)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkScreenSize)
})
</script>

<style scoped>
#app {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.app-header {
  background: #fff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 0;
  height: 60px;
  line-height: 60px;
}

.header-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 100%;
}

.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 18px;
  font-weight: 600;
  color: #333;
}

.logo-text {
  display: none;
}

@media (min-width: 480px) {
  .logo-text {
    display: inline;
  }
}

.desktop-menu {
  border: none;
}

.mobile-menu-btn {
  color: #333;
}

.mobile-menu {
  padding: 20px 0;
}

.mobile-logo {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 20px 30px;
  border-bottom: 1px solid #eee;
  margin-bottom: 20px;
}

.mobile-logo-text {
  font-size: 20px;
  font-weight: 600;
  color: #333;
}

.mobile-nav {
  border: none;
}

.app-main {
  flex: 1;
  background: #f5f7fa;
  padding: 20px 0;
}

.main-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.app-footer {
  background: #fff;
  border-top: 1px solid #eee;
  padding: 20px 0;
  height: auto;
}

.footer-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
  text-align: center;
  color: #666;
  font-size: 14px;
}

@media (max-width: 767px) {
  .header-content {
    padding: 0 15px;
  }
  
  .main-content {
    padding: 0 15px;
  }
  
  .footer-content {
    padding: 0 15px;
  }
}
</style>

<style>
/* 全局样式 */
* {
  box-sizing: border-box;
}

body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB',
    'Microsoft YaHei', 'Helvetica Neue', Helvetica, Arial, sans-serif, 'Apple Color Emoji',
    'Segoe UI Emoji', 'Segoe UI Symbol';
  background-color: #f5f7fa;
}

.el-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.el-button {
  border-radius: 6px;
}

.el-input__wrapper {
  border-radius: 6px;
}

.el-select .el-input__wrapper {
  border-radius: 6px;
}

.el-date-editor.el-input {
  border-radius: 6px;
}

/* 响应式表格 */
@media (max-width: 767px) {
  .el-table {
    font-size: 14px;
  }
  
  .el-table .cell {
    padding-left: 8px;
    padding-right: 8px;
  }
}
</style>
