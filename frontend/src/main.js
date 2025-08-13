import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import zhCn from 'element-plus/dist/locale/zh-cn.mjs'

import App from './App.vue'
import Home from './views/Home.vue'
import TestList from './views/TestList.vue'
import AddTest from './views/AddTest.vue'
import Charts from './views/Charts.vue'

// 路由配置
const routes = [
  { path: '/', name: 'Home', component: Home },
  { path: '/tests', name: 'TestList', component: TestList },
  { path: '/add-test', name: 'AddTest', component: AddTest },
  { path: '/edit-test/:id', name: 'EditTest', component: AddTest, props: true },
  { path: '/charts', name: 'Charts', component: Charts },
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

const app = createApp(App)

// 注册Element Plus图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

app.use(router)
app.use(ElementPlus, {
  locale: zhCn,
})

app.mount('#app')
