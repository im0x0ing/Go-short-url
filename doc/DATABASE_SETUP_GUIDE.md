# 数据库连接配置指南

本指南将帮助你完成MySQL和Redis的连接配置，以便短链接服务能够正常运行。

---

## 📋 前置准备

在开始之前，你需要：
- ✅ MySQL服务器（版本 5.7+ 或 8.0+）
- ✅ Redis服务器（版本 3.0+）
- ✅ 数据库管理工具（可选，如MySQL Workbench、phpMyAdmin、Navicat等）

---

## 1️⃣ MySQL配置

### 步骤1.1：安装MySQL（如果还没有安装）

**Windows：**
1. 访问 [MySQL官网](https://dev.mysql.com/downloads/mysql/) 下载MySQL安装程序
2. 运行安装程序，按提示完成安装
3. 记住你设置的root密码（或使用默认配置）

**Linux（Ubuntu/Debian）：**
```bash
sudo apt update
sudo apt install mysql-server
sudo mysql_secure_installation
```

**macOS：**
```bash
brew install mysql
brew services start mysql
```

---

### 步骤1.2：启动MySQL服务

**Windows：**
- 打开"服务"应用（Win+R → `services.msc`）
- 找到"MySQL"服务，确保状态为"正在运行"
- 或使用命令：`net start MySQL`

**Linux：**
```bash
sudo systemctl start mysql
sudo systemctl enable mysql  # 开机自启
```

**macOS：**
```bash
brew services start mysql
```

---

### 步骤1.3：创建数据库和表

#### 方法1：使用MySQL命令行（推荐）

1. **登录MySQL**
   ```bash
   mysql -u root -p
   # 输入root密码
   ```

2. **创建数据库**
   ```sql
   CREATE DATABASE seqsrv DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
   ```

3. **使用数据库**
   ```sql
   USE seqsrv;
   ```

4. **创建表（复制并执行 `model/sql.sql` 的内容）**
   ```sql
   CREATE TABLE `links` (
     `id` int(11) NOT NULL AUTO_INCREMENT,
     `url` varchar(200) COLLATE utf8mb4_bin NOT NULL COMMENT '长连接',
     `keyword` varchar(50) COLLATE utf8mb4_bin NOT NULL COMMENT '短链接码',
     `status` tinyint(1) NOT NULL COMMENT '1系统分配 2用户自定义',
     `create_time` bigint(20) NOT NULL,
     `update_time` bigint(20) NOT NULL,
     PRIMARY KEY (`id`),
     UNIQUE KEY `links_UN` (`url`),
     UNIQUE KEY `links_keyword` (`keyword`)
   ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
   ```

5. **验证表创建成功**
   ```sql
   SHOW TABLES;
   DESC links;
   ```

6. **退出MySQL**
   ```sql
   EXIT;
   ```

#### 方法2：使用SQL文件（更简单）

1. **确认SQL文件位置**
   ```bash
   # 在项目根目录
   cat model/sql.sql
   ```

2. **导入SQL文件**
   ```bash
   mysql -u root -p seqsrv < model/sql.sql
   # 如果数据库不存在，先创建：
   mysql -u root -p -e "CREATE DATABASE seqsrv DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;"
   mysql -u root -p seqsrv < model/sql.sql
   ```

---

### 步骤1.4：创建专用用户（可选，推荐用于生产环境）

**如果你想让应用使用独立的用户（而不是root），可以创建一个新用户：**

```sql
-- 登录MySQL
mysql -u root -p

-- 创建用户
CREATE USER 'shorturl_user'@'localhost' IDENTIFIED BY 'your_password_here';

-- 授予权限（仅限seqsrv数据库）
GRANT ALL PRIVILEGES ON seqsrv.* TO 'shorturl_user'@'localhost';

-- 刷新权限
FLUSH PRIVILEGES;

-- 验证用户创建
SELECT User, Host FROM mysql.user WHERE User = 'shorturl_user';

-- 退出
EXIT;
```

**然后在`conf/db.ini`中使用这个用户：**
```ini
[mysql]
name = shorturl_user
pass = your_password_here
```

---

### 步骤1.5：配置db.ini文件

编辑 `conf/db.ini` 文件：

```ini
[mysql]
ip = 127.0.0.1        # MySQL服务器地址（本地用127.0.0.1）
port = 3306           # MySQL端口（默认3306）
name = root           # 数据库用户名（或你创建的用户名）
pass = 1234qwer       # 数据库密码（修改为你的实际密码）
db = seqsrv           # 数据库名称
max_idle = 10         # 最大空闲连接数
max_open = 100        # 最大打开连接数
```

**重要提示：**
- ⚠️ 将 `pass = 1234qwer` 改为你的实际MySQL root密码
- ⚠️ 如果使用专用用户，将 `name` 和 `pass` 改为对应的用户名和密码

---

### 步骤1.6：测试MySQL连接

**方法1：使用命令行**
```bash
mysql -u root -p -h 127.0.0.1 -P 3306 seqsrv
# 如果能登录，说明连接正常
```

**方法2：运行Go程序测试**
```bash
go run main.go
# 查看日志，如果看到 "mysql connected" 说明连接成功
```

---

## 2️⃣ Redis配置

### 步骤2.1：安装Redis（如果还没有安装）

**Windows：**
1. 下载Redis for Windows：
   - 方式1：使用WSL（Windows Subsystem for Linux）
   - 方式2：下载 [Memurai](https://www.memurai.com/)（Redis兼容）
   - 方式3：使用Docker运行Redis

2. **推荐使用WSL安装Redis：**
   ```bash
   # 在WSL中
   sudo apt update
   sudo apt install redis-server
   ```

**Linux（Ubuntu/Debian）：**
```bash
sudo apt update
sudo apt install redis-server
sudo systemctl start redis-server
sudo systemctl enable redis-server
```

**macOS：**
```bash
brew install redis
brew services start redis
```

**Docker（跨平台）：**
```bash
docker run -d -p 6379:6379 --name redis redis:latest
```

---

### 步骤2.2：启动Redis服务

**Linux/macOS：**
```bash
sudo systemctl start redis-server  # Linux
brew services start redis           # macOS
```

**Docker：**
```bash
docker start redis
```

**验证Redis运行：**
```bash
redis-cli ping
# 应该返回：PONG
```

---

### 步骤2.3：配置Redis密码（可选，推荐用于生产环境）

**方法1：修改Redis配置文件**

1. **找到配置文件**
   ```bash
   # Linux
   sudo nano /etc/redis/redis.conf
   
   # macOS（Homebrew安装）
   nano /usr/local/etc/redis.conf
   ```

2. **取消注释并设置密码**
   ```conf
   requirepass your_redis_password_here
   ```

3. **重启Redis**
   ```bash
   sudo systemctl restart redis-server  # Linux
   brew services restart redis           # macOS
   ```

**方法2：使用命令行设置（临时）**
```bash
redis-cli
CONFIG SET requirepass your_redis_password_here
EXIT
```

---

### 步骤2.4：配置db.ini文件

编辑 `conf/db.ini` 文件，找到 `[redis]` 部分：

```ini
[redis]
ip = 127.0.0.1        # Redis服务器地址（本地用127.0.0.1）
port = 6379           # Redis端口（默认6379）
pass =                # Redis密码（如果没有设置密码，留空）
max_open = 100        # 最大连接数
```

**重要提示：**
- ⚠️ 如果设置了Redis密码，将 `pass =` 改为 `pass = your_redis_password`
- ⚠️ 如果Redis在远程服务器，修改 `ip` 为实际IP地址

---

### 步骤2.5：测试Redis连接

**方法1：使用redis-cli**
```bash
redis-cli
# 如果没有密码，直接连接
# 如果有密码：
AUTH your_redis_password

# 测试命令
PING
# 应该返回：PONG

SET test_key "test_value"
GET test_key
# 应该返回："test_value"

EXIT
```

**方法2：运行Go程序测试**
```bash
go run main.go
# 查看日志，如果看到 "redis connected" 说明连接成功
```

---

## 3️⃣ 完整配置检查清单

在运行服务之前，请确认：

### MySQL ✅
- [ ] MySQL服务正在运行
- [ ] 数据库 `seqsrv` 已创建
- [ ] 表 `links` 已创建
- [ ] `conf/db.ini` 中的用户名和密码正确
- [ ] 可以使用命令行登录MySQL

### Redis ✅
- [ ] Redis服务正在运行
- [ ] `conf/db.ini` 中的密码配置正确（如果没有密码，留空）
- [ ] `redis-cli ping` 返回 PONG

### 配置文件 ✅
- [ ] `conf/db.ini` 已正确填写
- [ ] `conf/tool.ini` 已存在（日志配置）

---

## 4️⃣ 启动服务测试

### 步骤1：启动服务
```bash
go run main.go
```

### 步骤2：查看日志

**成功启动的标志：**
```
[INFO] mysql connected
[INFO] redis connected
[INFO] server start success : 127.0.0.1:8099
```

**如果出现错误：**
- ❌ `mysql connection failed` → 检查MySQL配置和连接
- ❌ `redis connection failed` → 检查Redis配置和连接
- ❌ `panic: [short_url] no init` → 检查数据库初始化

---

## 5️⃣ 常见问题排查

### MySQL连接问题

**错误：`Access denied for user 'root'@'localhost'`**
- ✅ 检查用户名和密码是否正确
- ✅ 确认用户有访问数据库的权限

**错误：`Unknown database 'seqsrv'`**
- ✅ 执行步骤1.3创建数据库

**错误：`Table 'seqsrv.links' doesn't exist`**
- ✅ 执行步骤1.3创建表（执行`model/sql.sql`）

---

### Redis连接问题

**错误：`dial tcp 127.0.0.1:6379: connect: connection refused`**
- ✅ 检查Redis服务是否运行：`redis-cli ping`
- ✅ 检查端口是否正确（默认6379）

**错误：`NOAUTH Authentication required`**
- ✅ 检查`conf/db.ini`中的Redis密码是否正确
- ✅ 如果没有密码但提示需要认证，检查Redis配置

---

## 6️⃣ 快速配置示例

### 最简单的配置（开发环境）

**前提：**
- MySQL root密码：`123456`
- Redis没有密码

**`conf/db.ini`：**
```ini
[mysql]
ip = 127.0.0.1
port = 3306
name = root
pass = 123456
db = seqsrv
max_idle = 10
max_open = 100

[redis]
ip = 127.0.0.1
port = 6379
pass =
max_open = 100

[mongodb]
url = mongodb://192.168.2.28:27017
name =
pass =
```

---

## 7️⃣ 下一步

配置完成后，你可以：
1. ✅ 启动服务：`go run main.go`
2. ✅ 测试创建短链接（参考`TEST_VERIFICATION.md`）
3. ✅ 验证功能正常

---

## 📚 参考资源

- [MySQL官方文档](https://dev.mysql.com/doc/)
- [Redis官方文档](https://redis.io/documentation)
- [GORM文档](https://gorm.io/docs/)

---

**配置完成后，如果还有问题，请告诉我！** 🚀

