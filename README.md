# 学习日记 · Study Notes

> 一款基于 **Vue 3 + Vant** 与 **Go + Gin** 的移动端 H5 轻量笔记应用，灵感来源于 [Memos](https://github.com/usememos/memos)。
>
> 《移动终端程序设计》课程结课作业 · 东北大学秦皇岛分校计算机与通信工程学院。
>
> 📦 **代码仓库**：<https://github.com/SafelandingF/study-notes>

## 一、项目特色

- 📱 **移动端优先**：使用 Vant 移动端组件库，专为手机浏览器设计
- ✍️ **极简记录**：打开即写，一句话也能成为一条 memo
- 🏷️ **标签自动识别**：内容中以 `#` 开头的词自动识别为标签
- 🔍 **全文搜索 / 收藏 / 待办**：三个 Tab 一键切换，快速过滤目标 memo
- 📌 **置顶 + 收藏**：重要的 memo 可以钉在最上方或随手点星收藏
- ✅ **Markdown 待办**：`- [ ]` 自动识别，列表渲染为可视复选框
- 📷 **图片附件**：支持插入图片，图片随 memo 一起预览
- 📊 **打卡热力图**：GitHub 风格的连续打卡可视化
- ✨ **AI 周报 / 月报**：基于 memo 内容自动生成主题、进展和写作建议
- 🔐 **JWT 鉴权**：bcrypt 密码加密 + 7 天有效 Token
- 💾 **轻量部署**：单 SQLite 文件存储，整个后端约 70MB 可执行文件

## 二、功能列表

| # | 功能 | 描述 |
|---|---|---|
| 1 | 用户注册与登录 | 用户名 + 密码注册，bcrypt 加密；JWT 鉴权 |
| 2 | 发布 memo | 支持 Markdown 语法（粗体 / 斜体 / 列表 / 引用 / 代码块） |
| 3 | 标签 | `#标签` 自动解析、点击筛选、热门标签云 |
| 4 | 时间线 | 主页按时间倒序展示所有 memo，下拉刷新 + 上拉加载 |
| 5 | 编辑 / 删除 | 点击卡片右上角"…"调出操作菜单 |
| 6 | 统计 | 总记录数、今日新增、连续打卡天数 |
| 7 | 标签筛选 | 点击任意标签查看所有相关 memo |
| 8 | 个人中心 | 用户信息、累计统计、打卡热力图、所有标签 |
| 9 | **🔍 全文搜索** | 顶部搜索框按关键词模糊匹配 |
| 10 | **📌 置顶 / ⭐ 收藏** | memo 可置顶到最上方，或随手收藏；主页 Tab 一键过滤 |
| 11 | **✅ 待办识别** | Markdown `- [ ]` 自动渲染为复选框，"待办"Tab 集中查看 |
| 12 | **📷 图片附件** | 编辑器内上传图片，自动插入并随 memo 渲染（≤10MB） |
| 13 | **✨ AI 周报 / 月报** | 自动汇总主题分布、待办进度、精选语句、写作建议；缓存复用 |

## 三、技术栈

### 后端

| 类别 | 技术 | 版本 |
|---|---|---|
| 语言 | Go | 1.26 |
| Web 框架 | [Gin](https://github.com/gin-gonic/gin) | 1.10 |
| ORM | [GORM](https://gorm.io) | 1.25 |
| 数据库 | SQLite | (modernc 纯 Go 实现) |
| 鉴权 | [golang-jwt](https://github.com/golang-jwt/jwt) | v5 |
| 密码加密 | golang.org/x/crypto/bcrypt | - |
| AI 接口 | OpenAI 兼容 chat completions（可选）+ 本地启发式回退 | - |

### 前端

| 类别 | 技术 | 版本 |
|---|---|---|
| 框架 | Vue | 3.5 |
| 移动 UI 组件 | [Vant](https://vant-ui.github.io/vant/) | 4.9 |
| 路由 | Vue Router | 4 (hash 模式) |
| 状态管理 | Pinia | 2 |
| 构建 | Vite | 5 |
| HTTP | Axios | 1.7 |
| Markdown 渲染 | marked | 14 |

## 四、目录结构

```
study-notes/
├── backend/                       # Go 后端
│   ├── main.go                    # 入口，路由注册 + 静态资源
│   ├── go.mod / go.sum
│   ├── config/
│   │   └── database.go            # GORM + SQLite 初始化
│   ├── models/
│   │   ├── user.go                # User 表
│   │   └── memo.go                # Memo / Tag / Attachment / AISummary 表
│   ├── handlers/
│   │   ├── auth.go                # 注册 / 登录 / Me
│   │   ├── memo.go                # memo CRUD + 置顶 / 收藏 / 搜索
│   │   ├── upload.go              # 图片附件上传
│   │   ├── ai.go                  # AI 周报 / 月报
│   │   └── stats.go               # 统计 / 标签 / 热力图
│   ├── middleware/
│   │   └── auth.go                # JWT 鉴权中间件
│   ├── utils/
│   │   ├── jwt.go                 # JWT 生成与解析
│   │   ├── tag.go                 # 标签正则提取
│   │   └── todo.go                # 待办识别
│   └── data/
│       ├── study-notes.db         # SQLite 数据库文件（运行时生成）
│       └── uploads/               # 上传的图片附件
│
├── frontend/                      # Vue 3 前端
│   ├── package.json
│   ├── vite.config.js             # 含 /api & /uploads → :8080 代理
│   ├── index.html
│   └── src/
│       ├── main.js                # 入口，挂载 Vant
│       ├── App.vue
│       ├── style.css              # 全局 + 移动端容器宽度限制
│       ├── api/
│       │   └── index.js           # axios 实例 + 拦截器
│       ├── stores/
│       │   └── auth.js            # Pinia 用户状态
│       ├── router/
│       │   └── index.js           # 6 个路由 + 登录守卫
│       ├── views/
│       │   ├── Login.vue          # 登录 / 注册
│       │   ├── Home.vue           # 时间线 + 搜索 + Tab 过滤
│       │   ├── Editor.vue         # 写 / 编辑 memo（图片上传、Markdown 工具栏）
│       │   ├── TagFilter.vue      # 标签筛选页
│       │   ├── AISummary.vue      # AI 周报 / 月报
│       │   └── Profile.vue        # 个人中心
│       └── components/
│           ├── MemoCard.vue       # memo 卡片（置顶 / 收藏 / 待办框 / 图片）
│           └── HeatmapCalendar.vue# 打卡热力图
│
└── docs/
    ├── screenshots/               # 各页面截图
    └── 结课论文.docx
```

## 五、快速启动

### 准备

```bash
# 需要的工具
go version    # Go 1.21+
node -v       # Node 18+
pnpm -v       # 或 npm 等
```

### 1. 启动后端

```bash
cd backend
go run .
# 后端默认监听 :8080，SQLite 文件在 ./data/study-notes.db
```

如果需要启用真正的 AI 调用（替代本地启发式总结），通过环境变量注入：

```bash
export AI_API_KEY="sk-xxxx"
export AI_BASE_URL="https://api.openai.com/v1"   # 或者其他 OpenAI 兼容服务
export AI_MODEL="gpt-4o-mini"
go run .
```

未设置时，AI 总结接口会自动回退到本地启发式实现，无需联网即可演示。

### 2. 启动前端

```bash
cd frontend
pnpm install
pnpm dev
# 前端 :5173；vite 已配置 /api & /uploads → :8080 代理
```

打开 <http://localhost:5173>，使用任意账号注册即可（账号 3-32 字符，密码 ≥ 6 位）。

### 3. 移动端预览

- **方式 A · 浏览器调试**：Chrome/Safari DevTools 切换到手机视图（推荐 iPhone 12 / Pixel 7）。
- **方式 B · 局域网手机**：Vite 启动后会打印 Network 地址（例如 `http://192.168.x.x:5173`），手机连同一 WiFi 直接访问。

## 六、API 文档

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| POST | `/api/register` | ❌ | 注册：`{username, password, nickname?}` → `{token, user}` |
| POST | `/api/login` | ❌ | 登录：`{username, password}` → `{token, user}` |
| GET | `/api/me` | ✅ | 当前用户信息 |
| GET | `/api/memos?page=1&size=20&tag=&q=&favorite=&has_todo=` | ✅ | 分页列表，支持标签 / 关键词 / 收藏 / 待办过滤 |
| POST | `/api/memos` | ✅ | 发布：`{content, attachment_ids?}` |
| GET | `/api/memos/:id` | ✅ | 单条详情 |
| PUT | `/api/memos/:id` | ✅ | 更新：`{content, attachment_ids?}` |
| DELETE | `/api/memos/:id` | ✅ | 删除 |
| PATCH | `/api/memos/:id/pin` | ✅ | 切换置顶：`{value: true/false}` |
| PATCH | `/api/memos/:id/favorite` | ✅ | 切换收藏：`{value: true/false}` |
| POST | `/api/upload` | ✅ | 上传图片，multipart `file` 字段 |
| GET | `/uploads/<filename>` | ❌ | 图片静态访问 |
| GET | `/api/tags` | ✅ | 标签列表（带使用频次） |
| GET | `/api/stats` | ✅ | 统计：`{total, today, streak}` |
| GET | `/api/heatmap?days=84` | ✅ | 近 N 天打卡数据 |
| POST | `/api/ai/summary` | ✅ | 生成总结：`{period: "week"\|"month", refresh?}` |
| GET | `/api/ai/summary` | ✅ | 历史总结列表（最近 20 条） |

请求需要鉴权时，在 Header 加上：

```
Authorization: Bearer <token>
```

## 七、数据库设计

```text
users
├── id (PK)
├── username (unique, 32)
├── password_hash (bcrypt, 128)
├── nickname (32)
└── created_at

memos
├── id (PK)
├── user_id (FK → users.id, indexed)
├── content (text)
├── pinned (bool, indexed)            -- 置顶
├── favorite (bool, indexed)          -- 收藏
├── has_todo (bool, indexed)          -- 是否含 markdown 待办
├── created_at
└── updated_at

tags
├── id (PK)
├── memo_id (FK → memos.id, indexed, ON DELETE CASCADE)
└── name (32, indexed)

attachments
├── id (PK)
├── user_id (FK, indexed)
├── memo_id (FK, indexed; 0 表示尚未绑定)
├── filename / url / mime / size
└── created_at

ai_summaries
├── id (PK)
├── user_id (indexed)
├── period (week/month, indexed)
├── period_key (2026-W25 / 2026-06, indexed)   -- 同一 key 复用缓存
├── content (text, markdown)
├── model (生成时使用的模型标识)
├── memo_count
├── created_at
└── updated_at
```

## 八、效果截图

### 基础功能

| 登录 | 时间线（含置顶/收藏/图片/待办） | 编辑器 |
|---|---|---|
| ![](docs/screenshots/06-login.png) | ![](docs/screenshots/13-home-with-image.png) | ![](docs/screenshots/11-editor.png) |

### 新增能力

| 收藏过滤 | 待办过滤 | 全文搜索 |
|---|---|---|
| ![](docs/screenshots/07-favorites.png) | ![](docs/screenshots/08-todos.png) | ![](docs/screenshots/09-search.png) |

| AI 周报 / 月报 | 长按操作（置顶 / 编辑 / 删除） | 个人中心（含 AI 入口） |
|---|---|---|
| ![](docs/screenshots/10-ai-summary.png) | ![](docs/screenshots/15-actions.png) | ![](docs/screenshots/14-profile.png) |

## 九、致谢与参考

- 灵感与产品形态：[Memos](https://github.com/usememos/memos)
- 移动端 UI 组件：[Vant](https://vant-ui.github.io/vant/) by 有赞
- 后端框架：[Gin](https://github.com/gin-gonic/gin) / [GORM](https://gorm.io)

## 十、License

MIT — 课程作业项目，仅供学习交流使用。
