# 甲功指标可视化工具

> 专为桥本氏甲状腺炎甲亢患者设计的甲状腺功能指标追踪与可视化Web应用

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://golang.org/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vue.js)](https://vuejs.org/)

## 📖 项目简介

甲功指标可视化工具是一个专门为桥本氏甲状腺炎甲亢患者开发的健康管理平台。通过直观的图表和数据分析，帮助患者更好地追踪病情变化，优化用药方案，提升生活质量。

### 🎯 设计理念

- **专业性**：基于桥本氏甲状腺炎的临床特点，重点关注TPO-Ab和Anti-Tg等特异性指标
- **易用性**：简洁直观的界面设计，支持移动端操作
- **准确性**：原始数据展示，不进行四舍五入，保证数据精度
- **实用性**：实时异常检测，趋势分析，用药记录关联

## ✨ 功能特性

### 🏥 医学专业功能
- 📊 **甲功指标管理** - 支持7项关键指标的录入、编辑、删除
- 📈 **趋势可视化** - 多指标时间序列图表，支持参考范围显示
- ⚠️ **异常检测** - 基于桥本氏甲状腺炎参考范围的智能预警
- 💊 **用药记录** - 关联用药信息，便于医生调整治疗方案

### 💻 技术特性
- 📱 **响应式设计** - 完美适配桌面端、平板和手机
- 🔄 **实时数据** - 数据变更即时同步，支持多设备访问
- 📥 **数据导出** - 支持检查报告和趋势图表导出
- 🌙 **现代界面** - 基于Element Plus的美观UI设计

## 🩺 甲功指标说明

本系统专门针对**桥本氏甲状腺炎甲亢**进行优化，包含以下7项关键指标：

| 指标 | 全称 | 正常范围 | 单位 | 临床意义 |
|------|------|----------|------|----------|
| **TSH** | 促甲状腺激素 | 0.35-5.1 | mIU/L | 调节甲状腺功能的重要激素 |
| **FT3** | 游离三碘甲状腺原氨酸 | 2.76-6.45 | pmol/L | 活性甲状腺激素 |
| **FT4** | 游离甲状腺素 | 11.20-23.81 | pmol/L | 主要的甲状腺激素 |
| **T3** | 三碘甲状腺原氨酸 | 0.89-2.49 | nmol/L | 总T3水平 |
| **T4** | 甲状腺素 | 64.35-186.62 | nmol/L | 总T4水平 |
| **TPO-Ab** | 抗甲状腺过氧化物酶抗体 | <9 | IU/mL | 桥本氏甲状腺炎重要指标 |
| **Anti-Tg** | 抗甲状腺球蛋白抗体 | <4 | IU/mL | 🔴 桥本氏特异性指标 |

### 🎯 桥本氏甲状腺炎特点

- **不监测TRAb**：桥本氏甲状腺炎无需关注TSH受体抗体
- **重点关注Anti-Tg**：抗甲状腺球蛋白抗体是桥本氏的特异性标志物
- **参考范围优化**：基于桥本氏甲状腺炎的临床标准调整正常值范围

## 🛠 技术架构

### 后端技术栈
```
Go 1.21+
├── Gin Web Framework      # 高性能Web框架
├── GORM                  # 优雅的ORM库
├── SQLite               # 轻量级数据库
└── Custom Date Parser   # 灵活的日期解析
```

### 前端技术栈
```
Vue.js 3 + Composition API
├── Element Plus         # 企业级UI组件库
├── ECharts             # 专业图表库
├── Vite               # 现代构建工具
└── Responsive Design   # 移动端适配
```

### 部署架构
```
Docker + Docker Compose
├── Backend Service     # Go后端服务
├── Frontend Service    # Vue前端服务
├── Nginx              # 反向代理
└── SQLite Database    # 数据持久化
```

## 📁 项目结构

```
healthy/
├── backend/                 # Go后端服务
│   ├── main.go             # 程序入口
│   ├── models/             # 数据模型
│   │   └── thyroid.go      # 甲功指标模型
│   ├── controllers/        # 业务控制器
│   │   └── thyroid.go      # 甲功指标控制器
│   ├── routes/             # 路由配置
│   ├── database/           # 数据库配置
│   └── go.mod             # Go依赖管理
├── frontend/               # Vue前端应用
│   ├── src/
│   │   ├── views/         # 页面组件
│   │   │   ├── Home.vue   # 首页
│   │   │   ├── AddTest.vue # 添加记录
│   │   │   ├── TestList.vue # 记录列表
│   │   │   └── Charts.vue  # 趋势图表
│   │   ├── App.vue        # 根组件
│   │   └── main.js        # 应用入口
│   ├── public/            # 静态资源
│   └── package.json       # 前端依赖
├── docker-compose.yml      # 容器编排
├── Dockerfile.backend      # 后端镜像
├── Dockerfile.frontend     # 前端镜像
├── nginx.conf             # Nginx配置
├── start.sh               # 启动脚本
├── stop.sh                # 停止脚本
└── README.md              # 项目文档
```

## 🚀 快速开始

### 环境要求

- **Go**: 1.21或更高版本
- **Node.js**: 18或更高版本
- **Docker**: 可选，用于容器化部署

### 开发环境启动

1. **克隆项目**
```bash
git clone <repository-url>
cd healthy
```

2. **启动后端服务**
```bash
cd backend
go mod tidy
go run main.go
```

3. **启动前端服务**
```bash
cd frontend
npm install
npm run dev
```

4. **访问应用**
- 前端界面: http://localhost:3000
- 后端API: http://localhost:8080
- 健康检查: http://localhost:8080/health

### 生产环境部署

使用Docker Compose一键部署：

```bash
# 启动所有服务
./start.sh

# 停止所有服务
./stop.sh
```

## 📊 功能演示

### 1. 数据录入
- 支持小数点精度输入，无四舍五入
- 智能日期选择器
- 实时异常指标检测
- 可选用药记录关联

### 2. 数据管理
- 响应式表格设计，自适应屏幕尺寸
- 异常指标高亮显示
- 支持编辑、删除操作
- 分页浏览，性能优化

### 3. 趋势分析
- 多指标同屏对比
- 参考范围区间显示
- 时间轴缩放和平移
- 数据点详情提示

### 4. 移动端体验
- 触摸友好的操作界面
- 自适应图表尺寸
- 优化的表格显示
- 流畅的页面切换

## 🔧 API接口

### 甲功指标接口

| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/thyroid/tests` | 获取检查记录列表 |
| `POST` | `/api/v1/thyroid/tests` | 创建检查记录 |
| `GET` | `/api/v1/thyroid/tests/:id` | 获取单个记录 |
| `PUT` | `/api/v1/thyroid/tests/:id` | 更新记录 |
| `DELETE` | `/api/v1/thyroid/tests/:id` | 删除记录 |
| `GET` | `/api/v1/thyroid/references` | 获取参考范围 |
| `GET` | `/api/v1/thyroid/trends` | 获取趋势数据 |

### 请求示例

```bash
# 创建检查记录
curl -X POST http://localhost:8080/api/v1/thyroid/tests \
  -H "Content-Type: application/json" \
  -d '{
    "test_date": "2024-01-15",
    "tsh": 2.85,
    "ft3": 4.52,
    "ft4": 15.28,
    "tpo_ab": 12.5,
    "anti_tg": 6.8,
    "notes": "定期复查"
  }'
```

## 🎨 界面预览

### 首页概览
- 统计卡片：总记录数、异常指标数、距离上次检查天数
- 指标说明：7项甲功指标的参考范围和临床意义
- 最近记录：最新的检查结果预览

### 趋势图表
- 多指标趋势线图
- 参考范围阴影区域
- 异常数据点高亮
- 交互式图例控制

### 记录管理
- 表格形式展示历史记录
- 异常指标标签提示
- 快速编辑和删除功能
- 响应式列宽调整

## 📈 数据特性

### 精度保证
- 原始数据存储和显示
- 无精度损失的小数处理
- 支持任意精度输入

### 异常检测
- 基于桥本氏甲状腺炎参考范围
- 实时异常指标识别
- 颜色编码的视觉提示

### 趋势分析
- 时间序列数据处理
- 多指标关联分析
- 统计信息计算（最新值、平均值等）

## 🔒 安全特性

- 输入数据验证和清理
- SQL注入防护（GORM ORM）
- CORS跨域请求控制
- 安全的软删除机制

## 🚧 开发进度

- [x] **项目架构设计** - 技术选型和架构规划
- [x] **数据模型设计** - 甲功指标数据结构
- [x] **后端API开发** - RESTful接口实现
- [x] **前端界面开发** - Vue3 + Element Plus
- [x] **图表可视化** - ECharts集成
- [x] **移动端适配** - 响应式设计
- [x] **桥本氏甲状腺炎优化** - 专业指标配置
- [x] **数据精度优化** - 原始数据显示
- [x] **异常检测功能** - 智能预警系统
- [x] **容器化部署** - Docker支持

## 🤝 贡献指南

欢迎提交Issue和Pull Request来改进项目：

1. Fork本项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启Pull Request

## 📄 许可证

本项目基于MIT许可证开源 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 📞 联系方式

如有问题或建议，请通过以下方式联系：

- 提交Issue: [GitHub Issues](https://github.com/your-username/healthy/issues)
- 邮箱: your-email@example.com

## 🙏 致谢

感谢以下开源项目的支持：
- [Go](https://golang.org/) - 高效的后端开发语言
- [Gin](https://github.com/gin-gonic/gin) - 轻量级Web框架
- [Vue.js](https://vuejs.org/) - 渐进式JavaScript框架
- [Element Plus](https://element-plus.org/) - Vue3组件库
- [ECharts](https://echarts.apache.org/) - 可视化图表库

---

**⚠️ 医疗免责声明**

本工具仅用于记录和可视化甲状腺功能指标，不能替代专业医疗建议。请在医生指导下使用，如有异常请及时就医。