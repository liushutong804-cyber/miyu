# 觅鱼（Miyu）微信小程序发布操作手册

> 本手册基于觅鱼后端项目现状编写，覆盖从小程序注册到上线运维的全流程。
> 后端技术栈：Go 1.22 + Gin + GORM + PostgreSQL/PostGIS + Redis + Docker

---

## 目录

1. [前置准备](#1-前置准备)
2. [开发环境搭建](#2-开发环境搭建)
3. [小程序前端开发要点](#3-小程序前端开发要点)
4. [后端适配](#4-后端适配)
5. [服务器部署](#5-服务器部署)
6. [提审与发布](#6-提审与发布)
7. [上线后运维](#7-上线后运维)

---

## 1. 前置准备

### 1.1 注册微信公众平台账号

1. 打开 [微信公众平台](https://mp.weixin.qq.com/)，点击「立即注册」
2. 选择账号类型：**小程序**
3. 填写邮箱（未注册过公众平台的邮箱）、密码，完成邮箱验证
4. 主体类型选择：
   - **个人**：无需资质，但不支持微信支付、不能使用部分高级接口
   - **企业/个体工商户**：需要营业执照，支持全部能力（推荐）

### 1.2 资质材料准备

| 主体类型 | 所需材料 |
|---------|---------|
| 个人 | 身份证正反面照片、手持身份证照片 |
| 企业 | 营业执照扫描件、法人身份证、对公账户信息（用于验证） |
| 个体工商户 | 营业执照扫描件、经营者身份证 |

### 1.3 完善小程序信息

注册完成后进入管理后台：

1. **设置 → 基本设置**：填写小程序名称（`觅鱼`）、图标、简介
2. **设置 → 基本设置 → 服务类目**：选择合适类目（如「工具 → 信息查询」或「生活服务」）
   - ⚠️ 如涉及地图/LBS 功能，可能需要「生活服务 → 生活信息服务」类目
   - ⚠️ 类目决定了你能使用的小程序接口和审核标准
3. **开发管理 → 开发设置**：获取 **AppID** 和 **AppSecret**

### 1.4 获取并配置 AppID

1. 进入「开发管理 → 开发设置」，复制 **AppID** 和 **AppSecret**
2. 更新后端 `.env` 文件：

```env
WECHAT_APP_ID=wx1234567890abcdef
WECHAT_APP_SECRET=your-actual-app-secret
```

### 1.5 配置开发者与体验成员

- **开发管理 → 成员管理**：添加项目开发者（上限 30 人）
- 添加体验成员（上限 100 人），用于体验版测试

---

## 2. 开发环境搭建

### 2.1 安装微信开发者工具

1. 下载 [微信开发者工具](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)（支持 Windows/macOS/Linux）
2. 安装后使用微信扫码登录
3. 新建项目时填入 AppID，选择项目目录

### 2.2 前端技术选型建议

| 方案 | 优势 | 劣势 | 推荐场景 |
|------|------|------|---------|
| **原生小程序** | 性能最好、文档完善、无额外依赖 | 不能跨端复用 | 只做微信小程序 |
| **uni-app** | 一套代码多端（微信/H5/App）、Vue 生态 | 性能略低、部分原生能力需插件 | 多端发布需求 |
| **Taro** | React 生态、跨端支持 | 社区较 uni-app 小 | React 团队 |

**推荐：uni-app**（Vue3 + Vite），兼顾开发效率和未来多端扩展。

### 2.3 初始化前端项目（以 uni-app 为例）

```bash
# 安装 HBuilderX（uni-app 官方 IDE）或使用 CLI
npx degit dcloudio/uni-preset-vue#vite-ts miyu-miniapp
cd miyu-miniapp
npm install

# 开发运行到微信小程序
npm run dev:mp-weixin

# 在微信开发者工具中导入 dist/dev/mp-weixin 目录
```

---

## 3. 小程序前端开发要点

### 3.1 页面规划

基于觅鱼后端 API，建议以下页面结构：

```
pages/
├── index/              # 首页（附近钓点地图 + 推荐）
├── spot/
│   ├── detail          # 钓点详情（攻略、评价）
│   ├── search          # 钓点搜索
│   └── review          # 发表评价
├── catch/
│   ├── list            # 我的钓获记录
│   └── create          # 记录钓获
├── user/
│   ├── profile         # 个人中心
│   ├── favorites       # 我的收藏
│   └── settings        # 设置
└── login/              # 登录页（通常为弹窗）
```

**tabBar 建议**：首页（地图）、钓获记录、我的

### 3.2 微信登录流程

觅鱼后端当前微信登录接口为 `POST /api/v1/auth/wechat-login`，接收 `code` 参数。

> ⚠️ 注意：当前 `auth_handler.go` 中微信登录为 **mock 实现**（`mock_openid_`），上线前必须接入真实微信 API。

**前端登录流程：**

```javascript
// 1. 调用微信登录获取 code
wx.login({
  success: (res) => {
    if (res.code) {
      // 2. 将 code 发送到后端
      wx.request({
        url: 'https://your-domain.com/api/v1/auth/wechat-login',
        method: 'POST',
        data: { code: res.code },
        success: (response) => {
          const { token, user, is_new_user } = response.data.data
          // 3. 存储 token
          wx.setStorageSync('token', token)
          wx.setStorageSync('userInfo', user)
        }
      })
    }
  }
})
```

**后端需要完成的改造**（`auth_handler.go`）：

```go
// 将 mock 逻辑替换为真实微信 API 调用
// 1. 用 code 换取 session_key + openid
// GET https://api.weixin.qq.com/sns/jscode2session
//   ?appid=APPID&secret=SECRET&js_code=CODE&grant_type=authorization_code

type WxSessionResponse struct {
    OpenID     string `json:"openid"`
    SessionKey string `json:"session_key"`
    UnionID    string `json:"unionid,omitempty"`
    ErrCode    int    `json:"errcode"`
    ErrMsg     string `json:"errmsg"`
}

func getWxSession(appID, appSecret, code string) (*WxSessionResponse, error) {
    url := fmt.Sprintf(
        "https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
        appID, appSecret, code,
    )
    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result WxSessionResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    if result.ErrCode != 0 {
        return nil, fmt.Errorf("wx error: %d %s", result.ErrCode, result.ErrMsg)
    }
    return &result, nil
}
```

### 3.3 API 请求封装

```javascript
// utils/request.js
const BASE_URL = 'https://your-domain.com/api/v1'

function request(options) {
  return new Promise((resolve, reject) => {
    wx.request({
      url: BASE_URL + options.url,
      method: options.method || 'GET',
      data: options.data,
      header: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer ' + wx.getStorageSync('token')
      },
      success: (res) => {
        if (res.data.code === 0) {
          resolve(res.data.data)
        } else if (res.statusCode === 401) {
          // token 过期，重新登录
          wx.removeStorageSync('token')
          wx.navigateTo({ url: '/pages/login/index' })
          reject(res.data)
        } else {
          reject(res.data)
        }
      },
      fail: reject
    })
  })
}

// 使用示例
// 获取附近钓点
request({ url: '/spots/nearby?lat=30.5578&lng=114.3778&radius=5' })
```

### 3.4 地图与 LBS 功能

觅鱼核心功能依赖地理位置，小程序端需要：

1. **在 `app.json` 中声明权限：**

```json
{
  "permission": {
    "scope.userLocation": {
      "desc": "用于查找附近钓点"
    }
  },
  "requiredPrivateInfos": ["getLocation", "chooseLocation"]
}
```

2. **使用微信地图组件：**

```xml
<!-- 钓点地图页面 -->
<map
  longitude="{{longitude}}"
  latitude="{{latitude}}"
  markers="{{markers}}"
  scale="14"
  show-location
  bindmarkertap="onMarkerTap"
  style="width: 100%; height: 100vh;"
/>
```

3. **获取用户位置后调用附近钓点 API：**

```javascript
wx.getLocation({
  type: 'gcj02',
  success: (res) => {
    request({
      url: `/spots/nearby?lat=${res.latitude}&lng=${res.longitude}&radius=5`
    }).then(spots => {
      // 渲染地图标记点
    })
  }
})
```

> ⚠️ 注意：使用 `wx.getLocation` 需要在微信公众平台「开发管理 → 接口设置」中申请地理位置接口权限，并说明使用场景。

### 3.5 图片上传

钓获记录需要上传鱼获照片：

```javascript
wx.chooseMedia({
  count: 9,
  mediaType: ['image'],
  success: (res) => {
    res.tempFiles.forEach(file => {
      wx.uploadFile({
        url: BASE_URL + '/upload',
        filePath: file.tempFilePath,
        name: 'file',
        header: { 'Authorization': 'Bearer ' + wx.getStorageSync('token') },
        success: (uploadRes) => {
          // 获取图片 URL
        }
      })
    })
  }
})
```

> 后端需实现文件上传接口，建议对接 OSS（阿里云/腾讯云）。当前 `.env.example` 中 OSS 配置为 mock 状态，上线前需替换为真实配置。

---

## 4. 后端适配

### 4.1 完成微信登录真实对接

将 `auth_handler.go` 中的 mock 逻辑替换为真实微信 `jscode2session` 调用（参见 3.2 节代码）。

### 4.2 HTTPS 要求

微信小程序**强制要求**所有网络请求使用 HTTPS。后端需要：

- 注册域名并完成 ICP 备案
- 申请 SSL 证书（免费方案：Let's Encrypt）
- 通过 Nginx 反向代理提供 HTTPS 服务

### 4.3 域名白名单配置

在微信公众平台配置服务器域名：

1. 进入「开发管理 → 开发设置 → 服务器域名」
2. 配置以下域名：

| 类型 | 域名 |
|------|------|
| request 合法域名 | `https://api.miyu-fishing.com` |
| uploadFile 合法域名 | `https://api.miyu-fishing.com`（如使用 OSS 则填 OSS 域名） |
| downloadFile 合法域名 | OSS 域名（图片下载） |
| socket 合法域名 | 如有 WebSocket 需求 |

> ⚠️ 域名必须已备案、有 SSL 证书、不能使用 IP 地址或 localhost。

### 4.4 安全加固

上线前务必完成：

```env
# .env 生产环境配置
GIN_MODE=release
JWT_SECRET=<使用 openssl rand -hex 32 生成的随机密钥>
DB_PASSWORD=<强密码>
DB_SSL_MODE=require
```

**额外安全措施：**

1. **Rate Limiting**：对登录等敏感接口添加请求频率限制
2. **输入验证**：确保所有 API 输入经过严格校验（已有 Gin binding）
3. **CORS 配置**：生产环境限制允许的 Origin（`internal/middleware/cors.go`）
4. **关闭调试端口**：确保 RabbitMQ 管理界面（15672）不对外暴露
5. **数据库端口**：PostgreSQL（5432）和 Redis（6379）不对外暴露

修改 `docker-compose.yml` 生产版本，移除不必要的端口映射：

```yaml
# 生产环境：移除数据库和消息队列端口的外部映射
postgres:
  # ports:        # 注释掉或删除
  #   - "5432:5432"
redis:
  # ports:
  #   - "6379:6379"
rabbitmq:
  ports:
    - "5672:5672"  # 仅保留内部通信
    # - "15672:15672"  # 移除管理界面外部访问
```

---

## 5. 服务器部署

### 5.1 域名备案

1. 在域名注册商处购买域名（如 `miyu-fishing.com`）
2. 在云服务商（阿里云/腾讯云）提交 ICP 备案申请
3. 备案审核通常需要 **7-20 个工作日**
4. 备案通过后才能在微信小程序中使用该域名

> 💡 建议提前办理备案，不要等开发完成后再申请。

### 5.2 SSL 证书

**方案一：Let's Encrypt 免费证书**

```bash
# 安装 certbot
sudo apt install certbot python3-certbot-nginx

# 申请证书（自动配置 Nginx）
sudo certbot --nginx -d api.miyu-fishing.com

# 自动续期（certbot 默认配置 cron 任务）
sudo certbot renew --dry-run
```

**方案二：云服务商免费证书**

阿里云/腾讯云提供免费 DV 证书，在控制台申请后下载 Nginx 格式证书文件。

### 5.3 Nginx 反向代理配置

```nginx
# /etc/nginx/conf.d/miyu-api.conf

upstream miyu_backend {
    server 127.0.0.1:8080;
}

server {
    listen 80;
    server_name api.miyu-fishing.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name api.miyu-fishing.com;

    # SSL 证书
    ssl_certificate     /etc/letsencrypt/live/api.miyu-fishing.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.miyu-fishing.com/privkey.pem;

    # SSL 安全配置
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # 安全头
    add_header X-Frame-Options DENY;
    add_header X-Content-Type-Options nosniff;
    add_header X-XSS-Protection "1; mode=block";
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;

    # 文件上传大小限制
    client_max_body_size 20m;

    # 反向代理到 Docker 中的应用
    location / {
        proxy_pass http://miyu_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # WebSocket 支持（如需要）
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }

    # 健康检查（可选，供监控使用）
    location /health {
        proxy_pass http://miyu_backend/api/v1/health;
        access_log off;
    }
}
```

```bash
# 测试配置并重载
sudo nginx -t
sudo nginx -s reload
```

### 5.4 结合 Docker 的完整部署流程

```bash
# 1. 在服务器上克隆项目
git clone <repo-url> /opt/miyu
cd /opt/miyu

# 2. 配置生产环境变量
cp .env.example .env
vim .env  # 修改为生产配置

# 3. 创建生产用 docker-compose.prod.yml（可选，覆盖端口映射等）
# 或直接修改 docker-compose.yml

# 4. 一键部署
chmod +x deploy.sh
./deploy.sh

# 5. 验证
curl https://api.miyu-fishing.com/api/v1/health
```

### 5.5 推荐服务器配置

| 配置项 | 最低要求 | 推荐配置 |
|-------|---------|---------|
| CPU | 2 核 | 4 核 |
| 内存 | 4 GB | 8 GB |
| 硬盘 | 50 GB SSD | 100 GB SSD |
| 带宽 | 3 Mbps | 5 Mbps |
| 系统 | Ubuntu 22.04 / CentOS 8 | Ubuntu 22.04 LTS |

---

## 6. 提审与发布

### 6.1 代码上传

1. 在微信开发者工具中打开项目
2. 点击右上角「上传」按钮
3. 填写版本号（如 `1.0.0`）和版本描述
4. 上传成功后，代码会出现在微信公众平台的「版本管理」中

### 6.2 设置体验版

1. 进入微信公众平台「管理 → 版本管理」
2. 在「开发版本」中点击「设为体验版」
3. 生成体验版二维码，分发给体验成员测试
4. **至少测试以下功能：**
   - 微信登录/授权流程
   - 地图定位和附近钓点展示
   - 钓获记录的创建和查看
   - 钓点搜索和详情页
   - 收藏功能
   - 图片上传

### 6.3 提交审核

1. 体验版测试通过后，点击「提交审核」
2. **审核注意事项：**

| 常见驳回原因 | 解决方法 |
|-------------|---------|
| 功能不完整/页面空白 | 确保所有页面有内容，即使是空状态也要有引导提示 |
| 缺少隐私协议 | 添加隐私政策页面，说明数据收集和使用 |
| 地理位置接口无说明 | 在申请定位权限时清楚说明用途（"用于查找附近钓点"） |
| 类目不匹配 | 确保小程序功能与所选服务类目一致 |
| 含有测试数据 | 清理 mock 数据、测试账号等 |
| 强制授权登录 | 允许用户在未登录状态下浏览基本内容 |
| 内容合规问题 | 确保 UGC 内容（评价、钓获记录）有审核机制 |

3. **提审前检查清单：**
   - [ ] 隐私协议页面已添加
   - [ ] 用户可在未登录状态下浏览钓点
   - [ ] 所有页面有空状态提示
   - [ ] 地理位置权限有明确说明
   - [ ] 无测试数据和 mock 内容
   - [ ] 后端 API 正常运行（HTTPS）
   - [ ] 小程序信息（名称、图标、简介）完善

4. 审核通常需要 **1-7 天**（首次可能较慢）

### 6.4 正式发布

1. 审核通过后，进入「版本管理」
2. 点击「发布」→ 选择「全量发布」或「分阶段发布」
   - **分阶段发布**：先向部分用户推送（如 10%→50%→100%），观察稳定性
3. 发布成功后，用户可通过搜索「觅鱼」找到小程序

---

## 7. 上线后运维

### 7.1 监控

**应用层监控：**

```bash
# 查看容器状态
docker-compose ps

# 查看应用日志
docker-compose logs -f app --tail=100

# 查看资源使用
docker stats
```

**外部监控建议：**

- 使用 UptimeRobot（免费）监控 `https://api.miyu-fishing.com/api/v1/health`
- 配置告警通知（邮件/企业微信/钉钉）

**微信小程序自带监控：**

- 「统计 → 实时统计」：实时用户数据
- 「统计 → 访问分析」：PV/UV、页面路径
- 「开发管理 → 运维中心 → 错误日志」：小程序前端错误

### 7.2 版本更新

```bash
# 1. 后端更新
cd /opt/miyu
git pull
docker-compose up -d --build app  # 仅重建应用容器

# 2. 前端更新
# 在开发者工具中修改版本号后上传 → 提交审核 → 审核通过后发布
```

**小程序热更新提示：**

```javascript
// app.js - 检测新版本
App({
  onLaunch() {
    const updateManager = wx.getUpdateManager()
    updateManager.onUpdateReady(() => {
      wx.showModal({
        title: '更新提示',
        content: '新版本已准备好，是否重启应用？',
        success: (res) => {
          if (res.confirm) updateManager.applyUpdate()
        }
      })
    })
  }
})
```

### 7.3 用户反馈

1. **小程序内反馈**：添加「意见反馈」页面，收集用户建议
2. **微信客服**：在公众平台开启客服消息功能
3. **使用微信自带的客服按钮：**

```xml
<button open-type="contact">联系客服</button>
```

### 7.4 数据库备份

```bash
# 定时备份 PostgreSQL
docker-compose exec -T postgres pg_dump -U postgres miyu > backup_$(date +%Y%m%d).sql

# 建议配置 crontab 每日自动备份
# 0 3 * * * cd /opt/miyu && docker-compose exec -T postgres pg_dump -U postgres miyu | gzip > /backup/miyu_$(date +\%Y\%m\%d).sql.gz
```

### 7.5 常见问题排查

| 问题 | 排查方向 |
|------|---------|
| 小程序接口报错 | 检查域名白名单、SSL 证书是否过期、后端日志 |
| 登录失败 | 检查 AppID/AppSecret 配置、微信 API 调用日志 |
| 地图不显示 | 检查地理位置权限申请、用户是否授权 |
| 图片加载失败 | 检查 downloadFile 域名白名单、OSS 配置 |
| 接口响应慢 | 检查数据库查询（PostGIS 空间查询需要索引）、Redis 缓存命中率 |

---

## 附录：关键配置速查

### 微信公众平台需配置项

- [ ] 小程序基本信息（名称、图标、简介、类目）
- [ ] 开发设置 → AppID / AppSecret
- [ ] 开发设置 → 服务器域名（request / upload / download）
- [ ] 开发设置 → 接口设置 → 地理位置
- [ ] 成员管理 → 开发者 / 体验成员
- [ ] 隐私协议配置

### 后端 `.env` 生产必改项

```env
GIN_MODE=release
JWT_SECRET=<随机强密钥>
DB_PASSWORD=<强密码>
DB_SSL_MODE=require
WECHAT_APP_ID=<真实 AppID>
WECHAT_APP_SECRET=<真实 AppSecret>
DEEPSEEK_API_KEY=<真实 API Key>
LOG_LEVEL=info
```
