# Memos 项目架构与模块说明文档

> 版本: 0.26.2 | 语言: Go + React/TypeScript | 协议: Connect RPC + gRPC-Gateway

---

## 一、项目总览

Memos 是一个开源的自托管笔记/备忘录应用，采用前后端分离架构，后端使用 Go 语言，前端使用 React + TypeScript。支持 SQLite / MySQL / PostgreSQL 三种数据库，提供 REST API、Connect RPC、RSS、MCP（AI 集成）等多种访问方式。

---

## 二、目录结构

```
memos-main/
├── cmd/memos/main.go          # 应用入口，CLI 配置与启动
├── internal/                   # 内部工具包
│   ├── profile/               #   服务配置（端口、数据目录、驱动等）
│   ├── version/               #   版本管理与比较
│   ├── base/                  #   资源名称校验（UID 正则）
│   └── util/                  #   通用工具函数
├── server/                     # HTTP 服务层
│   ├── server.go              #   Echo 服务器初始化与路由注册
│   ├── auth/                  #   认证模块（JWT / PAT / Refresh Token）
│   ├── router/
│   │   ├── api/v1/            #   核心 API 服务实现（gRPC-Gateway + Connect）
│   │   ├── fileserver/        #   文件服务（附件下载、头像、缩略图）
│   │   ├── frontend/          #   前端静态资源服务
│   │   ├── rss/               #   RSS 订阅源生成
│   │   └── mcp/               #   MCP 协议服务（AI 工具集成）
│   └── runner/                #   后台任务
│       ├── s3presign/         #     S3 预签名 URL 刷新
│       └── memopayload/       #     Memo 载荷重建
├── store/                      # 数据存储层
│   ├── store.go               #   Store 封装（含缓存）
│   ├── driver.go              #   Driver 接口定义
│   ├── migrator.go            #   数据库迁移引擎
│   ├── cache/                 #   TTL 内存缓存
│   ├── db/                    #   数据库驱动实现
│   │   ├── sqlite/            #     SQLite 驱动
│   │   ├── mysql/             #     MySQL 驱动
│   │   └── postgres/          #     PostgreSQL 驱动
│   ├── migration/             #   SQL 迁移脚本
│   └── *.go                   #   各实体的 CRUD 操作
├── plugin/                     # 插件系统
│   ├── filter/                #   CEL 表达式过滤引擎
│   ├── markdown/              #   Markdown 解析与渲染
│   ├── email/                 #   邮件发送
│   ├── webhook/               #   Webhook 分发（含 SSRF 防护）
│   ├── storage/s3/            #   S3 对象存储
│   ├── idp/                   #   身份提供者（OAuth2）
│   ├── httpgetter/            #   HTTP 内容抓取
│   ├── scheduler/             #   任务调度器
│   └── cron/                  #   Cron 表达式解析
├── proto/                      # Protobuf 定义与生成代码
│   ├── api/v1/*.proto         #   公开 API 服务定义
│   ├── store/*.proto          #   内部存储模型定义
│   └── gen/                   #   生成的 Go / TS 代码
└── web/                        # React 前端应用
    └── src/
        ├── pages/             #   页面组件
        ├── components/        #   UI 组件
        ├── contexts/          #   React Context
        ├── hooks/             #   自定义 Hooks
        └── locales/           #   国际化
```

---

## 三、分层架构

```
┌──────────────────────────────────────────────────────────┐
│                    Frontend (React/TS)                    │
│  Pages · Components · Hooks · Contexts · i18n            │
└────────────────────────┬─────────────────────────────────┘
                         │ Connect RPC (HTTP/2)
┌────────────────────────▼─────────────────────────────────┐
│                  HTTP Server (Echo)                       │
│  ┌─────────┐ ┌──────────┐ ┌─────┐ ┌─────┐ ┌──────────┐ │
│  │ Connect  │ │gRPC-Gate │ │File │ │ RSS │ │   MCP    │ │
│  │   RPC    │ │  way     │ │Serv.│ │     │ │(AI集成)  │ │
│  └────┬─────┘ └────┬─────┘ └──┬──┘ └──┬──┘ └────┬─────┘ │
│       └─────┬──────┘          │       │          │       │
│  ┌──────────▼──────────────┐  │       │          │       │
│  │  Interceptor Chain      │  │       │          │       │
│  │  Metadata → Log →       │  │       │          │       │
│  │  Recovery → Auth        │  │       │          │       │
│  └──────────┬──────────────┘  │       │          │       │
└─────────────┼─────────────────┼───────┼──────────┼───────┘
              │                 │       │          │
┌─────────────▼─────────────────▼───────▼──────────▼───────┐
│              API Services (v1 Package)                    │
│  Auth · User · Memo · Attachment · Activity · Instance   │
│  Shortcut · IDP · Reaction · MemoRelation                │
└────────────────────────┬─────────────────────────────────┘
                         │
┌────────────────────────▼─────────────────────────────────┐
│              Plugin Layer                                 │
│  Filter(CEL) · Markdown · Webhook · Email · S3 · IDP    │
└────────────────────────┬─────────────────────────────────┘
                         │
┌────────────────────────▼─────────────────────────────────┐
│              Store Layer (数据库抽象)                      │
│  ┌──────────┐  ┌──────────────┐  ┌───────────────────┐   │
│  │  Cache   │  │   Driver     │  │   Migrator        │   │
│  │ (TTL Map)│  │  Interface   │  │ (版本迁移引擎)     │   │
│  └──────────┘  └──────┬───────┘  └───────────────────┘   │
└────────────────────────┼─────────────────────────────────┘
                         │
         ┌───────────────┼───────────────┐
         ▼               ▼               ▼
    ┌─────────┐    ┌──────────┐    ┌──────────┐
    │ SQLite  │    │  MySQL   │    │PostgreSQL│
    └─────────┘    └──────────┘    └──────────┘
```

---

## 四、核心模块详解

### 4.1 入口模块 (`cmd/memos/`)

使用 Cobra + Viper 构建 CLI，支持以下配置（均可通过 `MEMOS_` 前缀环境变量覆盖）：

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `--port` | 8081 | 监听端口 |
| `--addr` | (空) | 绑定地址 |
| `--data` | 平台相关 | 数据目录 |
| `--driver` | sqlite | 数据库驱动 |
| `--dsn` | (自动) | 数据库连接串 |
| `--demo` | false | 演示模式 |
| `--instance-url` | (空) | 外部访问 URL |
| `--unix-sock` | (空) | Unix Socket 路径 |

启动流程：解析配置 → 创建 DB Driver → 初始化 Store → 执行迁移 → 创建 Server → 注册路由 → 启动后台任务 → 监听信号优雅关闭。

### 4.2 认证模块 (`server/auth/`)

三种认证方式并存：

```
请求进入
  │
  ├─ Authorization: Bearer {access_token}
  │   → JWT 签名验证（无需查库，15 分钟有效）
  │
  ├─ Cookie: memos_refresh={refresh_token}
  │   → JWT 解析 + 数据库校验（30 天有效）
  │
  └─ Authorization: Bearer memos_pat_{random}
      → SHA-256 哈希后查库匹配（长期有效）
```

- Access Token: HS256 签名，包含 userID / username / role，15 分钟过期
- Refresh Token: 存储在 HttpOnly Cookie，30 天过期，支持撤销
- PAT: 格式 `memos_pat_{32位随机字符}`，哈希存储，异步更新最后使用时间

公开端点（无需认证）：SignIn、RefreshToken、GetInstanceProfile、GetUser、GetMemo（受可见性过滤）、ListMemos（受可见性过滤）等。

### 4.3 API 服务层 (`server/router/api/v1/`)

双协议支持：gRPC-Gateway（REST JSON）+ Connect RPC（浏览器原生），共享同一套服务实现。

拦截器链：`Metadata → Logging → Recovery → Auth`

#### 核心服务一览

| 服务 | 主要操作 | 说明 |
|------|----------|------|
| AuthService | SignIn, SignOut, RefreshToken, GetCurrentUser | 登录/登出/令牌刷新 |
| UserService | CRUD + Stats + PAT + Webhook + Notification | 用户管理与个人设置 |
| MemoService | CRUD + Attachments + Relations + Comments + Reactions | 核心笔记功能 |
| AttachmentService | Create + List + Get + Update + Delete | 文件上传/管理（含 EXIF 剥离）|
| InstanceService | GetProfile + Get/UpdateSetting | 系统级配置管理 |
| ActivityService | List + Get | 活动日志 |
| ShortcutService | CRUD | 用户快捷过滤器 |
| IDPService | CRUD | OAuth2 身份提供者管理 |

#### Memo 可见性模型

```
PUBLIC     → 所有人可见（含未登录用户）
PROTECTED  → 仅登录用户可见
PRIVATE    → 仅创建者可见
```

#### Memo 关系模型

```
Memo A ──REFERENCE──→ Memo B    （引用关系）
Memo A ──COMMENT────→ Memo B    （评论关系，A 是 B 的评论）
```

### 4.4 文件服务 (`server/router/fileserver/`)

- `GET /file/attachments/:uid/:filename` — 附件下载，支持 Range 请求（Safari 兼容）
- `GET /file/users/:identifier/avatar` — 用户头像
- 缩略图生成使用信号量限制（最多 3 并发）
- MIME 类型清洗防止 XSS
- 流式传输避免内存溢出

### 4.5 RSS 服务 (`server/router/rss/`)

- `GET /explore/rss.xml` — 全站公开 Memo RSS
- `GET /u/:username/rss.xml` — 用户 RSS
- ETag 缓存支持
- Markdown → HTML 转换

### 4.6 MCP 服务 (`server/router/mcp/`)

Model Context Protocol 集成，允许 AI 工具（如 Claude）通过 PAT 认证直接操作 Memo。

- `POST /mcp` — MCP 协议端点
- 注册 Memo 相关工具供 AI 调用

---

## 五、数据存储层

### 5.1 Store 架构

```go
type Store struct {
    profile              *profile.Profile
    driver               Driver              // 数据库驱动接口
    instanceSettingCache *cache.Cache         // 实例设置缓存
    userCache            *cache.Cache         // 用户缓存
    userSettingCache     *cache.Cache         // 用户设置缓存
}
```

缓存配置：TTL 10 分钟，清理间隔 5 分钟，最大 1000 条目，LRU 淘汰。

### 5.2 Driver 接口

所有数据库驱动必须实现的统一接口：

```
Activity:        CreateActivity, ListActivities
Attachment:      CreateAttachment, ListAttachments, UpdateAttachment, DeleteAttachment
Memo:            CreateMemo, ListMemos, UpdateMemo, DeleteMemo
MemoRelation:    UpsertMemoRelation, ListMemoRelations, DeleteMemoRelation
InstanceSetting: UpsertInstanceSetting, ListInstanceSettings, DeleteInstanceSetting
User:            CreateUser, UpdateUser, ListUsers, DeleteUser
UserSetting:     UpsertUserSetting, ListUserSettings, GetUserByPATHash
IDP:             CreateIdentityProvider, ListIdentityProviders, UpdateIdentityProvider, DeleteIdentityProvider
Inbox:           CreateInbox, ListInboxes, UpdateInbox, DeleteInbox
Reaction:        UpsertReaction, ListReactions, GetReaction, DeleteReaction
```

### 5.3 数据模型

#### User
| 字段 | 类型 | 说明 |
|------|------|------|
| ID | int32 | 主键（0 = 系统机器人）|
| Username | string | 用户名 |
| Role | enum | ADMIN / USER |
| Email | string | 邮箱 |
| Nickname | string | 昵称 |
| PasswordHash | string | bcrypt 哈希 |
| AvatarURL | string | 头像地址 |
| RowStatus | enum | NORMAL / ARCHIVED |

#### Memo
| 字段 | 类型 | 说明 |
|------|------|------|
| ID | int32 | 主键 |
| UID | string | 短 UUID |
| CreatorID | int32 | 创建者 |
| Content | string | Markdown 内容 |
| Visibility | enum | PUBLIC / PROTECTED / PRIVATE |
| Pinned | bool | 是否置顶 |
| Payload | protobuf | 扩展载荷（标签、属性、位置）|
| ParentUID | *string | 父 Memo UID（评论场景）|

Memo Payload 包含：
- `tags` — 从内容中提取的 #标签
- `property` — has_link, has_task_list, has_code, has_incomplete_tasks
- `location` — 经纬度与地名

#### Attachment
| 字段 | 类型 | 说明 |
|------|------|------|
| ID | int32 | 主键 |
| UID | string | 短 UUID |
| Filename | string | 文件名 |
| Type | string | MIME 类型 |
| Size | int64 | 文件大小 |
| StorageType | enum | LOCAL / S3 |
| MemoID | *int32 | 关联 Memo |

#### 其他实体

- **MemoRelation**: MemoID + RelatedMemoID + Type(REFERENCE/COMMENT)
- **Reaction**: CreatorID + ContentID + ReactionType(emoji 字符串)
- **Activity**: CreatorID + Type(MEMO_COMMENT) + Level(INFO) + Payload
- **Inbox**: SenderID + ReceiverID + Status(UNREAD/ARCHIVED) + Message
- **IdentityProvider**: Name + Type(OAUTH2) + Config(JSON)
- **UserSetting**: UserID + Key + Value(JSON)，Key 包括 SHORTCUTS / GENERAL / REFRESH_TOKENS / PERSONAL_ACCESS_TOKENS / WEBHOOKS
- **InstanceSetting**: Name + Value(JSON)，Name 包括 BASIC / GENERAL / STORAGE / MEMO_RELATED

### 5.4 迁移系统

```
首次安装 → 执行 LATEST.sql（完整建表）
升级安装 → 检查最低版本(v0.22.0) → 按版本号顺序执行增量 SQL
演示模式 → 额外执行 seed 数据
```

迁移脚本位于 `store/migration/{sqlite|mysql|postgres}/{version}/NN__description.sql`，所有迁移在单个事务中执行。

---

## 六、插件系统

### 6.1 Filter 插件（CEL 表达式引擎）

基于 Google CEL（Common Expression Language），将用户过滤表达式编译为 SQL WHERE 子句。

```
用户输入: visibility == "PUBLIC" && tag == "work"
    ↓ CEL 编译
中间表示 (IR)
    ↓ SQL 渲染（按数据库方言）
WHERE visibility = 'PUBLIC' AND ... (tag matching SQL)
```

支持操作符：`=`, `!=`, `<`, `<=`, `>`, `>=`, `:`, `in`

### 6.2 Markdown 插件

基于 goldmark 解析器：
- 标签提取（`#tag` 语法）
- 属性检测（链接、代码块、任务列表）
- HTML / Markdown 渲染
- 内容摘要生成
- 标签重命名

### 6.3 Webhook 插件

- SSRF 防护：阻止私有/保留 IP 地址，防止 DNS 重绑定攻击
- 30 秒超时
- JSON 载荷：url, activityType, creator, memo

### 6.4 其他插件

| 插件 | 功能 |
|------|------|
| storage/s3 | AWS S3 对象存储集成 |
| idp | OAuth2 身份提供者 |
| email | SMTP 邮件发送 |
| httpgetter | HTTP 内容抓取与 HTML 元数据提取 |
| scheduler | 定时任务调度 |
| cron | Cron 表达式解析 |

---

## 七、数据流转

### 7.1 创建 Memo 完整流程

```
用户在编辑器输入内容并点击发送
         │
         ▼
Frontend: Connect RPC → POST /api/v1/memos
         │
         ▼
Interceptor Chain: 提取 Header → 记录日志 → 异常恢复 → 认证校验
         │
         ▼
MemoService.CreateMemo():
  ├─ 验证用户权限
  ├─ 解析 Markdown → 提取标签、属性、位置
  ├─ 生成 UID（如未指定）
  ├─ store.CreateMemo() → Driver.CreateMemo() → INSERT SQL
  ├─ 处理附件关联 → store.UpdateAttachment()
  ├─ 处理 Memo 关系 → store.UpsertMemoRelation()
  ├─ 如果是评论 → 创建 Activity + Inbox 通知
  └─ 触发 Webhook（异步）
         │
         ▼
返回创建的 Memo 对象 → Frontend 更新 UI
```

### 7.2 用户认证流程

```
┌─ 密码登录 ─────────────────────────────────────────────┐
│  POST SignIn(username, password)                        │
│    → bcrypt 验证密码                                    │
│    → 生成 Access Token (15min) + Refresh Token (30d)   │
│    → Set-Cookie: memos_refresh=...                     │
│    → 返回 Access Token                                 │
└─────────────────────────────────────────────────────────┘

┌─ OAuth2/SSO 登录 ──────────────────────────────────────┐
│  POST SignIn(idp_id, code, redirect_uri)               │
│    → 用 code 换取 OAuth2 Token                         │
│    → 获取用户信息                                       │
│    → 匹配或创建本地用户                                  │
│    → 生成 Token 对（同上）                               │
└─────────────────────────────────────────────────────────┘

┌─ Token 刷新 ───────────────────────────────────────────┐
│  POST RefreshToken()                                    │
│    → 从 Cookie 读取 Refresh Token                      │
│    → 数据库校验有效性                                    │
│    → 签发新 Access Token                                │
└─────────────────────────────────────────────────────────┘

┌─ PAT 认证（API/脚本） ─────────────────────────────────┐
│  Authorization: Bearer memos_pat_xxxxx                  │
│    → SHA-256(token) → 数据库查询匹配                    │
│    → 异步更新 last_used_at                              │
└─────────────────────────────────────────────────────────┘
```

### 7.3 附件上传流程

```
用户选择文件
  │
  ▼
Frontend: multipart/form-data → CreateAttachment
  │
  ▼
AttachmentService:
  ├─ 检查文件大小限制（InstanceStorageSetting）
  ├─ EXIF 信息剥离（隐私保护）
  ├─ 根据 StorageType 分流：
  │   ├─ LOCAL → 写入 {data}/attachments/{uid}/{filename}
  │   └─ S3   → 上传至 S3 Bucket → 生成预签名 URL
  ├─ store.CreateAttachment() → 写入数据库记录
  └─ 返回 Attachment 元数据
```

### 7.4 文件下载流程

```
GET /file/attachments/:uid/:filename
  │
  ▼
FileServer:
  ├─ store.GetAttachment(uid)
  ├─ 根据 StorageType：
  │   ├─ LOCAL → 从本地文件系统读取
  │   └─ S3   → 使用预签名 URL 重定向
  ├─ MIME 类型清洗（防 XSS）
  ├─ 支持 Range 请求（流媒体/大文件）
  └─ 流式响应（避免内存溢出）
```

---

## 八、前端架构

### 8.1 技术栈

- React + TypeScript
- Connect RPC 客户端（替代传统 REST fetch）
- React Context 状态管理
- goldmark 风格 Markdown 渲染
- i18n 国际化

### 8.2 页面结构

| 页面 | 路径 | 功能 |
|------|------|------|
| Home | `/` | 主页，Memo 时间线 |
| MemoDetail | `/m/:uid` | Memo 详情与评论 |
| Explore | `/explore` | 公开 Memo 浏览 |
| Attachments | `/attachments` | 附件管理 |
| Inboxes | `/inboxes` | 通知收件箱 |
| Setting | `/setting` | 个人/系统设置 |
| SignIn / SignUp | `/auth` | 登录/注册 |
| UserProfile | `/u/:username` | 用户主页 |
| Archived | `/archived` | 已归档 Memo |

### 8.3 核心组件

- **MemoEditor** — 编辑器（工具栏、快捷键、附件上传、状态管理）
- **MemoView** — Memo 展示卡片
- **MemoContent** — Markdown 内容渲染
- **MemoRelationForceGraph** — Memo 关系力导向图可视化
- **ActivityCalendar** — 活动日历热力图
- **MasonryView** — 瀑布流布局
- **PagedMemoList** — 分页列表

---

## 九、后台任务

| Runner | 功能 | 触发方式 |
|--------|------|----------|
| S3PresignRunner | 刷新即将过期的 S3 预签名 URL | 持续运行，定期检查 |
| MemoPayloadRunner | 重建 Memo 载荷（标签提取、属性检测）| Memo 创建/更新时 |

---

## 十、关键设计决策

1. **多数据库抽象** — Driver 接口 + 工厂模式，新增数据库只需实现接口
2. **双协议 API** — gRPC-Gateway（REST 兼容）+ Connect RPC（现代浏览器），共享服务实现
3. **无状态 Access Token** — 15 分钟短期 JWT，验证只需签名校验，无需查库
4. **CEL 过滤引擎** — 安全的表达式语言替代原始 SQL，防注入
5. **Protobuf 载荷** — 实体扩展字段使用 protobuf JSON 存储，兼顾灵活性与类型安全
6. **SSRF 防护** — Webhook 插件阻止私有 IP 和 DNS 重绑定
7. **EXIF 剥离** — 上传图片自动移除 EXIF 元数据，保护用户隐私
8. **流式文件服务** — 大文件流式传输 + Range 请求支持，避免内存溢出
9. **信号量并发控制** — 缩略图生成等资源密集操作限制并发数（3）
10. **MCP 集成** — 原生支持 AI 工具协议，允许 LLM 直接操作笔记
