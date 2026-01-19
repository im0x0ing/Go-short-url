# 🚀 短链接服务运行指南

本指南将帮助你从零开始运行整个短链接项目，包括 Docker 服务启动和应用启动。

---

## 📋 目录

- [一、前置准备](#一前置准备)
- [二、启动 Docker 服务](#二启动-docker-服务)
- [三、启动应用](#三启动应用)
- [四、测试验证](#四测试验证)
- [五、常用操作](#五常用操作)
- [六、问题排查](#六问题排查)
- [七、停止服务](#七停止服务)

---

## 一、前置准备

### 1.1 检查系统要求

**必需：**
- ✅ Go 1.23+ （运行应用）
- ✅ Docker 和 Docker Compose（运行 MySQL 和 Redis）
- ✅ Git（可选，用于克隆项目）

**检查 Go 版本：**
```bash
go version
# 应该显示：go version go1.23.x ...
```

**检查 Docker：**
```bash
docker --version
docker-compose --version
```

### 1.2 检查项目文件

确保项目根目录包含以下关键文件：
```
short_url/
├── main.go                    # 应用入口
├── docker-compose.yml         # Docker 服务配置
├── go.mod                     # Go 依赖管理
├── conf/
│   ├── db.ini                 # 数据库配置
│   └── tool.ini               # 日志配置
└── docker/
    └── mysql/
        └── init/
            └── 01-init-database.sql  # 数据库初始化脚本
```

### 1.3 安装 Go 依赖

```bash
cd /home/dengjingyi/short_url
go mod download
```

---

## 二、启动 Docker 服务

### 2.1 检查端口占用

在启动 Docker 服务前，确保端口 3306（MySQL）和 6379（Redis）未被占用：

```bash
# 检查端口占用
ss -tuln | grep -E ":(3306|6379)"

# 如果没有输出，说明端口空闲，可以继续
# 如果有输出，需要停止占用端口的服务（见下文）
```

**如果端口被占用：**

```bash
# 停止本地 MySQL（如果需要）
sudo systemctl stop mysql
# 或
sudo systemctl stop mysqld

# 停止本地 Redis（如果需要）
sudo systemctl stop redis-server
# 或
sudo systemctl stop redis
```

### 2.2 启动 Docker 服务

在项目根目录执行：

```bash
# 启动 MySQL 和 Redis 服务（后台运行）
docker-compose up -d
```

**这个命令会：**
- 下载 MySQL 8.0 和 Redis alpine 镜像（首次运行）
- 创建 Docker 网络和数据卷
- 启动 MySQL 容器并自动初始化数据库 `seqsrv`
- 自动执行初始化脚本创建 `links` 表
- 启动 Redis 容器
- 所有服务在后台运行

### 2.3 验证 Docker 服务

**查看服务状态：**
```bash
docker-compose ps
```

**预期输出：**
```
NAME                COMMAND                  SERVICE             STATUS
short_url_mysql     "docker-entrypoint.s…"   mysql               running
short_url_redis     "docker-entrypoint.s…"   redis               running
```

**查看服务日志（可选）：**
```bash
# 查看所有服务日志
docker-compose logs -f

# 只看 MySQL 日志
docker-compose logs -f mysql

# 只看 Redis 日志
docker-compose logs -f redis
```

**测试 MySQL 连接：**
```bash
# 测试 MySQL 是否正常
docker exec -it short_url_mysql mysql -uroot -p123456 -e "USE seqsrv; SHOW TABLES;"
```

**预期输出：**
```
+------------------+
| Tables_in_seqsrv |
+------------------+
| links            |
+------------------+
```

**测试 Redis 连接：**
```bash
# 测试 Redis 是否正常
docker exec -it short_url_redis redis-cli ping
```

**预期输出：**
```
PONG
```

### 2.4 确认配置文件

检查 `conf/db.ini` 配置是否正确：

```ini
[mysql]
ip = 127.0.0.1
port = 3306
name = root
pass = 123456          # 必须与 docker-compose.yml 中的 MYSQL_ROOT_PASSWORD 一致
db = seqsrv
max_idle = 10
max_open = 100

[redis]
ip = 127.0.0.1
port = 6379
pass =                 # Redis 没有密码，留空
max_open = 100
```

---

## 三、启动应用

### 3.1 开发模式运行（推荐用于开发调试）

**直接在终端运行：**
```bash
go run main.go
```

**使用自定义配置和地址：**
```bash
# 指定配置文件路径和服务器地址
go run main.go -p ./conf/ -s 127.0.0.1:8099
```

**预期输出：**
```
[INFO] [initLogger] zap plugin initializing completed
[INFO] mysql connected dsn=...
[INFO] redis connected
[INFO] server start success : 127.0.0.1:8099
```

### 3.2 生产模式运行（编译后运行）

**编译应用：**
```bash
# 编译为可执行文件
go build -o short_url main.go

# Linux 下编译（如果需要）
GOOS=linux GOARCH=amd64 go build -o short_url main.go
```

**运行编译后的程序：**
```bash
# 前台运行
./short_url

# 后台运行（Linux）
nohup ./short_url > /dev/null 2>&1 &

# 后台运行并保存日志
nohup ./short_url > app.log 2>&1 &
```

**使用 systemd 管理（生产环境推荐）：**

创建服务文件 `/etc/systemd/system/short-url.service`：
```ini
[Unit]
Description=Short URL Service
After=network.target

[Service]
Type=simple
User=your-user
WorkingDirectory=/home/dengjingyi/short_url
ExecStart=/home/dengjingyi/short_url/short_url
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动服务：
```bash
sudo systemctl daemon-reload
sudo systemctl start short-url
sudo systemctl enable short-url  # 开机自启
sudo systemctl status short-url  # 查看状态
```

---

## 四、测试验证

### 4.1 测试 API 接口

**⚠️ 注意：测试时请在另一个终端窗口执行命令！**

**当前终端1：运行服务**
```bash
go run main.go
# 保持运行，不要关闭
```

**新开终端2：执行测试命令**

**创建短链接（系统自动分配）：**
```bash
curl -X POST http://127.0.0.1:8099/v1/create_url \
  -F "url=https://www.google.com" \
  -F "status=1" \
  -F "keyword="
```

**预期响应：**
```json
{
  "code": 200,
  "data": "http://127.0.0.1:8099/8kBWU",
  "msg": "success"
}
```

**创建短链接（用户自定义短码）：**
```bash
curl -X POST http://127.0.0.1:8099/v1/create_url \
  -F "url=https://www.baidu.com" \
  -F "status=2" \
  -F "keyword=baidu"
```

**预期响应：**
```json
{
  "code": 200,
  "data": "http://127.0.0.1:8099/baidu",
  "msg": "success"
}
```

### 4.2 测试短链接跳转

在浏览器中访问刚才生成的短链接：
```
http://127.0.0.1:8099/8kBWU
```

应该会自动跳转到原始的长链接。

**或使用 curl 测试：**
```bash
curl -I http://127.0.0.1:8099/8kBWU
```

**预期输出：**
```
HTTP/1.1 301 Moved Permanently
Location: https://www.google.com
```

### 4.3 验证数据库

**查看数据库中的数据：**
```bash
docker exec -it short_url_mysql mysql -uroot -p123456 -e "USE seqsrv; SELECT * FROM links;"
```

---

## 五、常用操作

### 5.1 查看应用日志

**应用日志文件位置：**
```
logs/
├── short_url-debug.log    # 调试日志（包含 GORM SQL）
├── short_url-info.log     # 信息日志
├── short_url-warn.log     # 警告日志
└── short_url-error.log    # 错误日志
```

**查看日志：**
```bash
# 查看实时日志
tail -f logs/short_url-info.log

# 查看错误日志
tail -f logs/short_url-error.log

# 查看最后 100 行
tail -n 100 logs/short_url-info.log
```

### 5.2 重启 Docker 服务

```bash
# 重启所有服务
docker-compose restart

# 重启单个服务
docker-compose restart mysql
docker-compose restart redis
```

### 5.3 查看 Docker 服务状态

```bash
# 查看运行状态
docker-compose ps

# 查看资源使用情况
docker stats short_url_mysql short_url_redis
```

### 5.4 备份数据库

```bash
# 备份数据库
docker exec short_url_mysql mysqldump -uroot -p123456 seqsrv > backup_$(date +%Y%m%d_%H%M%S).sql

# 恢复数据库
docker exec -i short_url_mysql mysql -uroot -p123456 seqsrv < backup_20240119_120000.sql
```

---

## 六、问题排查

### 6.1 Docker 服务无法启动

**问题：端口已被占用**
```
ERROR: bind: address already in use
```

**解决：**
```bash
# 检查并停止占用端口的服务
sudo systemctl stop mysql
sudo systemctl stop redis-server

# 或修改 docker-compose.yml 使用其他端口
```

**问题：权限不足**
```
PermissionError: Permission denied
```

**解决：**
```bash
# 使用 sudo 启动
sudo docker-compose up -d

# 或配置 Docker 权限（永久方案）
sudo usermod -aG docker $USER
# 然后退出并重新打开终端
```

### 6.2 应用无法连接数据库

**问题：MySQL 连接失败**
```
Error: mysql connection failed
```

**检查清单：**
1. ✅ Docker 服务是否运行：`docker-compose ps`
2. ✅ MySQL 容器是否健康：`docker-compose logs mysql`
3. ✅ 配置文件密码是否正确：`conf/db.ini` 中的 `pass = 123456`
4. ✅ 数据库是否已初始化：`docker exec -it short_url_mysql mysql -uroot -p123456 -e "SHOW DATABASES;"`

**问题：Redis 连接失败**
```
Error: redis connection failed
```

**检查清单：**
1. ✅ Redis 容器是否运行：`docker-compose ps`
2. ✅ Redis 是否正常：`docker exec -it short_url_redis redis-cli ping`
3. ✅ 配置文件地址是否正确：`conf/db.ini` 中的 `ip = 127.0.0.1`

### 6.3 应用启动失败

**问题：配置文件不存在**
```
panic: open ./conf/db.ini: no such file or directory
```

**解决：**
确保在项目根目录运行应用，且 `conf/` 目录存在。

**问题：表不存在**
```
Table 'seqsrv.links' doesn't exist
```

**解决：**
```bash
# 重新初始化数据库
docker-compose down -v  # 删除数据卷（⚠️ 会删除数据）
docker-compose up -d    # 重新创建
```

### 6.4 API 请求失败

**问题：404 Not Found**
- 检查服务是否启动：`curl http://127.0.0.1:8099/v1/create_url`
- 检查路由是否正确：应该是 `POST /v1/create_url`

**问题：500 Internal Server Error**
- 查看应用错误日志：`tail -f logs/short_url-error.log`
- 查看 Docker 日志：`docker-compose logs -f`

---

## 七、停止服务

### 7.1 停止应用

**如果是前台运行：**
- 按 `Ctrl + C` 停止

**如果是后台运行：**
```bash
# 查找进程
ps aux | grep short_url

# 停止进程
kill <PID>

# 或使用 pkill
pkill -f short_url
```

### 7.2 停止 Docker 服务

```bash
# 停止服务（保留容器和数据）
docker-compose stop

# 停止并删除容器（保留数据卷）
docker-compose down

# 停止并删除容器和数据卷（⚠️ 会删除所有数据）
docker-compose down -v
```

### 7.3 完全清理

如果需要完全清理环境：

```bash
# 1. 停止应用
pkill -f short_url

# 2. 停止并删除 Docker 容器和数据卷
docker-compose down -v

# 3. 删除 Docker 镜像（可选）
docker rmi mysql:8.0 redis:alpine

# 4. 清理应用日志（可选）
rm -rf logs/*.log
```

---

## 📝 附录

### A. 快速启动脚本

创建 `start.sh`：
```bash
#!/bin/bash
echo "🚀 启动短链接服务..."

# 检查 Docker 服务
if ! docker-compose ps | grep -q "running"; then
    echo "📦 启动 Docker 服务..."
    docker-compose up -d
    echo "⏳ 等待 MySQL 初始化（10秒）..."
    sleep 10
fi

# 启动应用
echo "🎯 启动应用..."
go run main.go
```

使用：
```bash
chmod +x start.sh
./start.sh
```

### B. 环境变量配置

可以通过环境变量覆盖配置：

```bash
# 设置服务器地址
export SERVER_ADDR=0.0.0.0:8099

# 设置配置文件路径
export CONFIG_PATH=./conf/

# 运行
go run main.go -s $SERVER_ADDR -p $CONFIG_PATH
```

### C. 性能优化建议

1. **数据库连接池**：根据实际负载调整 `conf/db.ini` 中的 `max_open` 和 `max_idle`
2. **Redis 持久化**：生产环境建议配置 Redis 持久化策略
3. **日志级别**：生产环境将 `conf/tool.ini` 中的 `development = false`
4. **GORM SQL 日志**：生产环境建议关闭或只记录慢查询

---

## ✅ 验证清单

在项目运行前，请确认：

- [ ] Go 1.23+ 已安装
- [ ] Docker 和 Docker Compose 已安装
- [ ] 端口 3306 和 6379 未被占用
- [ ] `conf/db.ini` 配置正确
- [ ] Docker 服务已启动并正常运行
- [ ] 应用已成功启动（看到 "server start success"）
- [ ] API 测试通过（curl 命令返回正确响应）

---

**🎉 恭喜！如果你完成了以上所有步骤，短链接服务应该已经成功运行了！**

如有问题，请查看日志文件或参考 [问题排查](#六问题排查) 章节。

