# Game Lobby Server V1

棋牌游戏大厅 V1 后端服务

## 技术栈

| 项目 | 选择 |
|------|------|
| 语言 | Go 1.22+ |
| Web 框架 | Gin |
| ORM | GORM |
| 数据库 | SQLite（V1） |
| 认证 | JWT（HS256） |
| 配置 | Viper（YAML） |
| 日志 | Zap |

## 快速开始

```bash
# 安装依赖
go mod tidy

# 启动服务（开发模式，Mock 全开）
make run

# 编译
make build
./bin/game-lobby-server -config config/config.yaml
```

服务默认启动在 `http://localhost:8080`

## 项目结构

```
├── main.go                          # 入口，依赖装配
├── config/
│   ├── config.go                    # 配置结构体 + 加载
│   └── config.yaml                  # 默认配置（Mock 模式开启）
├── database/
│   └── database.go                  # SQLite 初始化 + AutoMigrate + Seed
├── internal/
│   ├── model/model.go               # 12 张表 GORM 模型
│   ├── pkg/
│   │   ├── response.go              # 统一响应 {code, data, msg}
│   │   ├── errcode.go               # 错误码定义 (1000-1599)
│   │   └── jwt.go                   # JWT 生成 / 解析
│   ├── middleware/
│   │   ├── auth.go                  # JWT 鉴权（必须/可选）
│   │   ├── cors.go                  # 跨域
│   │   └── logger.go                # 请求日志
│   ├── mock/mock.go                 # OTP / 游戏厂商 Mock 实现
│   ├── repository/                  # 数据访问层（GORM CRUD）
│   ├── service/                     # 业务逻辑层
│   ├── handler/                     # HTTP 处理器（参数校验 + 调用 Service）
│   └── router/router.go             # 路由注册
└── Makefile
```

## 分层架构

```
HTTP Request → Middleware (CORS / JWT / Logger)
                  ↓
              Handler    → 参数绑定、响应
                  ↓
              Service    → 业务规则、事务
                  ↓
              Repository → GORM 数据库操作
                  ↓
              Model      → 表结构定义
```

## 配置说明

`config/config.yaml`

```yaml
server:
  port: 8080
  mode: debug           # debug / release

database:
  driver: sqlite
  dsn: ./data/game-lobby.db

jwt:
  secret: your-secret   # 生产环境务必修改
  access_expire: 24h
  refresh_expire: 168h

mock:
  enabled: true          # Mock 模式总开关
  otp_any_pass: true     # true = 任意6位验证码通过

coin:
  register_bonus: 50000  # 注册赠送金币
  checkin_reward: 100000  # 每日签到金币
```

## Mock 模式

V1 阶段所有外部服务使用 Mock，通过 `mock.enabled` 控制：

| 服务 | Mock 行为 |
|------|----------|
| 短信/邮件 | 不实际发送，日志打印验证码 |
| 验证码校验 | `otp_any_pass=true` 时任意 6 位数字通过 |
| Google OAuth | 任意 `id_token` 直接通过 |
| 游戏厂商 | 返回模拟 URL `https://mock-game.example.com/play?demo=true` |

所有 Mock 通过 Go interface 实现，后期切换真实服务只需替换实现，无需改动业务代码。

## 数据库

启动时自动执行：
1. **AutoMigrate** — 创建/更新 12 张表
2. **Seed** — 填充初始数据（仅首次）

| 数据 | 数量 |
|------|------|
| 游戏厂商 | 3（JILI / PG Soft / JDB） |
| Slot 游戏 | 30 |
| 轮播图 | 3 |
| 热搜标签 | 6 |

数据文件：`./data/game-lobby.db`（SQLite），删除即可重置。

## API 接口

**Base URL:** `http://localhost:8080/api/v1`

**统一响应：**

```json
{"code": 0, "data": {...}, "msg": "success"}
```

**认证：** `Authorization: Bearer <access_token>`

### 路由总表（26 个接口）

#### Auth 认证

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| POST | `/auth/send-otp` | 🔓 | 发送验证码 |
| POST | `/auth/login` | 🔓 | 验证码登录/自动注册 |
| POST | `/auth/google` | 🔓 | Google OAuth 登录 |
| POST | `/auth/refresh` | 🔓 | 刷新 access_token |
| POST | `/auth/logout` | 🔐 | 退出登录（Token 加黑名单） |

#### Home 首页

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| GET | `/home/banners` | 🔓 | 轮播图列表 |
| GET | `/home/trending` | 🔓 | 热门游戏（?limit=10） |
| GET | `/home/recent-wins` | 🔓 | 近期大赢 |
| GET | `/home/latest-bets` | 🔓 | 最新投注 |
| GET | `/home/providers` | 🔓 | 游戏厂商列表 |
| GET | `/home/selections` | 🔓 | 精选推荐 |

#### Game 游戏

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| GET | `/games` | 🔐? | 游戏列表（?category=&provider_code=&page=&page_size=） |
| GET | `/games/search` | 🔓 | 搜索（?q=关键词，≥2字符） |
| GET | `/games/hot-tags` | 🔓 | 热门搜索标签 |
| GET | `/games/:id` | 🔐 | 游戏详情 |
| POST | `/games/:id/launch` | 🔐 | 启动游戏（返回 game_url） |

#### Checkin 签到

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| GET | `/checkin/status` | 🔐 | 本周签到状态 |
| POST | `/checkin` | 🔐 | 执行签到（+100,000 金币） |

#### User 用户

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| GET | `/user/profile` | 🔐 | 获取个人信息 |
| PUT | `/user/profile` | 🔐 | 修改昵称/头像 |
| GET | `/user/game-records` | 🔐 | 游戏记录（分页） |
| GET | `/user/coin-logs` | 🔐 | 金币流水（?type=筛选） |
| GET | `/user/favorites` | 🔐 | 收藏列表（分页） |
| POST | `/user/favorites/:gameId` | 🔐 | 切换收藏（Toggle） |

#### Notification 通知

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| GET | `/notifications` | 🔐 | 通知列表（含 unread_count） |
| POST | `/notifications/:id/read` | 🔐 | 标记已读（id=0 全部已读） |

### 错误码

| 范围 | 模块 | 示例 |
|------|------|------|
| 1000-1099 | 通用 | 1000=参数错误, 1001=未认证, 1003=服务器错误 |
| 1100-1199 | Auth | 1100=验证码错误, 1102=发送过频, 1105=Refresh过期 |
| 1200-1299 | Game | 1200=游戏不存在, 1201=游戏维护中 |
| 1300-1399 | Checkin | 1300=今日已签到 |
| 1400-1499 | User | 1400=昵称已占用 |
| 1500-1599 | Coin | 1500=余额不足 |

## 快速测试

```bash
# 启动服务
make run

# 获取首页数据
curl http://localhost:8080/api/v1/home/banners
curl http://localhost:8080/api/v1/home/providers
curl http://localhost:8080/api/v1/games

# 登录（Mock 模式，任意验证码通过）
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H 'Content-Type: application/json' \
  -d '{"target":"+91 9876543210","type":1}'

curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"target":"+91 9876543210","type":1,"code":"123456"}'
# 返回 access_token，后续请求带 Authorization: Bearer <token>

# 签到
curl -X POST http://localhost:8080/api/v1/checkin \
  -H 'Authorization: Bearer <token>'

# 启动游戏
curl -X POST http://localhost:8080/api/v1/games/1/launch \
  -H 'Authorization: Bearer <token>'
```

## 后续规划

- [ ] 游戏厂商真实对接（JILI / PG / JDB）
- [ ] 短信/邮件真实服务接入
- [ ] Google OAuth 真实接入
- [ ] Redis 缓存层
- [ ] MySQL/PG 替换 SQLite
- [ ] Docker 部署
- [ ] vA/vB 双实例部署
