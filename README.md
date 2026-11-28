# Leanote Server

Leanote（蚂蚁笔记）服务端。本项目基于官方 Leanote 重构，做了两项关键改造：

- **数据库驱动**：由废弃的 `gopkg.in/mgo.v2` 迁移到官方 `go.mongodb.org/mongo-driver/v2`，支持 **MongoDB 8.0**。
- **文件存储**：笔记图片、附件、头像、自定义博客主题等用户文件全部存入 MongoDB 的 **GridFS**，不再依赖 `files/`、`public/upload/` 磁盘目录。因此**迁移只需导出一个数据库**。

> 技术栈：Go 1.25 + Revel 1.0 + MongoDB 8.0（GridFS）

## 环境要求

| 组件 | 版本 |
|---|---|
| Go | **1.25+**（驱动要求；`sh/build.sh` 会在版本不足时自动下载到 `./.gotool`） |
| MongoDB | **8.0**（需支持 GridFS） |

## 目录结构

```
.
├── app/            # Go 源码（controllers / service / info / db / lea）
├── conf/           # 配置（app.conf、routes、mime-types.conf）
├── public/         # 前端静态资源（含 libs、fonts、内置博客主题）
├── messages/       # 国际化文案
├── sh/
│   ├── build.sh    # 构建脚本
│   └── run.sh      # 启动脚本
└── mongodb_backup/ # 初始演示数据（可选）
```

## 构建

```bash
./sh/build.sh
```

产物为 `bin/leanote`（单文件静态二进制，约 25MB）。

- 脚本会自动生成路由与入口（本项目自带构建工具，无需 `revel` 命令）。
- 若本机 Go 版本低于 1.25，脚本会自动下载 Go 1.25 到 `./.gotool`，不污染系统环境。
- 国内网络可先设置：

  ```bash
  export GOPROXY=https://goproxy.cn,direct
  export GO_DOWNLOAD_MIRROR=https://golang.google.cn/dl   # 可选：Go 安装包镜像
  export https_proxy=http://127.0.0.1:1080                # 可选：代理
  ```

## 配置

编辑 `conf/app.conf`：

```ini
http.addr=0.0.0.0
http.port=9000
site.url=http://你的域名或IP:9000   # 影响博客/图片链接，务必与访问地址一致
adminUsername=clhiker              # 管理员用户名，必须与数据库中的管理员用户一致
app.secret=请改成新的随机串         # 安全项

db.host=127.0.0.1
db.port=27017
db.dbname=leanote
db.username=
db.password=
```

## 启动

```bash
./sh/run.sh            # 前台运行，默认 dev 模式
./sh/run.sh prod       # 生产模式
./sh/run.sh prod 9000  # 生产模式 + 指定端口
```

`sh/run.sh` 会在项目内构造 revel 所需的路径结构（`./.gorun`），无需手动设置 GOPATH。

## 数据迁移（只导一个库）

所有数据（笔记、用户、配置、附件、图片、主题，含 GridFS 的 `fs.files`/`fs.chunks`）都在 `leanote` 库中：

```bash
# 导出
mongodump -d leanote --out /tmp/leanote_dump
tar czf leanote_dump.tar.gz -C /tmp leanote_dump

# 目标机导入
tar xzf leanote_dump.tar.gz -C /tmp
mongorestore -d leanote /tmp/leanote_dump/leanote
```

导入后可核对文件数：`mongosh leanote --eval 'db.fs.files.countDocuments()'`。

## 生产部署（systemd 示例）

```ini
# /etc/systemd/system/leanote.service
[Unit]
Description=Leanote
After=network.target mongod.service

[Service]
WorkingDirectory=/opt/leanote
ExecStart=/opt/leanote/sh/run.sh prod 9000
Restart=always
User=leanote

[Install]
WantedBy=multi-user.target
```

配合 Nginx 反向代理与 HTTPS 更佳。

## 常见问题

| 现象 | 原因 / 解决 |
|---|---|
| CSS/JS 不生效 | 缺 `conf/mime-types.conf`；确认该文件随部署存在 |
| 博客正文一直转圈 | 缺 `public/libs`（前端库）或 `/libs` 路由；确认二者存在 |
| 首页 404 | `adminUsername` 与数据库管理员用户名不一致 |
| 笔记列表为空 | 数据中 `ParentNotebookId` 为空字符串的脏数据；用本仓库导出的库不含此问题 |
| 头像/图片丢失 | 文件在 GridFS，必须导**整个 leanote 库**（含 `fs.*`），不能只导部分集合 |
| Go 编译报 `invalid go version` | 服务器 Go 版本过低；用 `sh/build.sh`（会自动准备 Go 1.25） |

## 许可证

GPL v2（继承自 Leanote）。
