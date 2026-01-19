# Xorm 迁移到 GORM 完整指南

> **迁移目标**：将项目从 Xorm 迁移到 GORM  
> **迁移原因**：Xorm 已停止维护，GORM 是当前 Go 社区主流 ORM  
> **预计工作量**：2-4 小时  
> **风险等级**：🟡 中等（需要全面测试）

---

## 📋 目录

- [一、迁移前准备](#一迁移前准备)
- [二、需要修改的文件清单](#二需要修改的文件清单)
- [三、详细迁移步骤](#三详细迁移步骤)
- [四、代码对比示例](#四代码对比示例)
- [五、迁移后测试](#五迁移后测试)
- [六、回滚方案](#六回滚方案)

---

## 一、迁移前准备

### 1.1 安装 GORM 依赖

```bash
# 安装 GORM 核心包
go get -u gorm.io/gorm

# 安装 MySQL 驱动
go get -u gorm.io/driver/mysql

# 如果需要日志
go get -u gorm.io/gorm/logger
```

### 1.2 备份当前代码

```bash
# 创建备份分支（Git）
git checkout -b backup-before-gorm-migration
git commit -am "Backup before GORM migration"

# 切回主分支
git checkout main
```

### 1.3 检查当前 Xorm 使用情况

**涉及文件：**
- ✅ `base/db/mysql.go` - MySQL 连接初始化
- ✅ `base/db/db.go` - 数据库获取接口
- ✅ `model/short_url/short_url.go` - service 结构体
- ✅ `model/sequence/sequence.go` - service 结构体
- ✅ `model/short_url/links.go` - 所有数据库操作

**使用的 Xorm API：**
- `xorm.NewEngine()` - 创建引擎
- `engine.Where().Get()` - 查询单条
- `engine.InsertOne()` - 插入单条
- `engine.SetMaxOpenConns()` - 设置连接池
- `engine.SetMaxIdleConns()` - 设置空闲连接
- `engine.ShowSQL()` - 显示 SQL
- `engine.ShowExecTime()` - 显示执行时间

---

## 二、需要修改的文件清单

### 2.1 必须修改的文件

| 文件路径 | 修改内容 | 优先级 |
|---------|---------|--------|
| `base/db/mysql.go` | 连接初始化代码 | ⭐⭐⭐⭐⭐ |
| `base/db/db.go` | 返回类型和导入 | ⭐⭐⭐⭐⭐ |
| `model/short_url/short_url.go` | service 结构体类型 | ⭐⭐⭐⭐⭐ |
| `model/sequence/sequence.go` | service 结构体类型 | ⭐⭐⭐⭐⭐ |
| `model/short_url/links.go` | 所有数据库操作代码 | ⭐⭐⭐⭐⭐ |

### 2.2 可选优化文件

| 文件路径 | 优化内容 | 优先级 |
|---------|---------|--------|
| `model/short_url/links.go` | Links 结构体标签（GORM 标签） | ⭐⭐⭐⭐ |
| `base/db/mysql.go` | 添加自动迁移功能 | ⭐⭐⭐ |

---

## 三、详细迁移步骤

### 步骤1：修改数据库连接（base/db/mysql.go）

#### 当前代码（Xorm）：
```go
package db

import (
    "fmt"
    "short_url/base/config"
    "short_url/base/tool"
    "github.com/go-xorm/xorm"
)

func initMysql() {
    url := fmt.Sprintf("%s:%s@(%s:%s)/%s?charset=utf8",
        config.GetMysqlConfig().GetName(),
        config.GetMysqlConfig().GetPass(),
        config.GetMysqlConfig().GetIP(),
        config.GetMysqlConfig().GetPort(),
        config.GetMysqlConfig().GetDb())
    
    if mysqlDb, err = xorm.NewEngine("mysql", url); err != nil {
        panic(err)
    }
    
    mysqlDb.SetMaxOpenConns(config.GetMysqlConfig().GetMaxIdle())
    mysqlDb.SetMaxIdleConns(config.GetMysqlConfig().GetMaxOpen())
    _ = mysqlDb.Ping()
    
    if config.GetToolLogConfig().GetDevelopment() {
        mysqlDb.ShowSQL(true)
        mysqlDb.ShowExecTime(true)
    }
    
    tool.GetLogger().Debug("mysql : " + url)
}

func closeMysql() {
    if mysqlDb != nil {
        _ = mysqlDb.Close()
    }
}
```

#### 修改后（GORM）：
```go
package db

import (
    "fmt"
    "short_url/base/config"
    "short_url/base/tool"
    "time"
    
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    "go.uber.org/zap"
)

func initMysql() {
    // 构建 DSN（GORM 需要 DSN 格式）
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        config.GetMysqlConfig().GetName(),
        config.GetMysqlConfig().GetPass(),
        config.GetMysqlConfig().GetIP(),
        config.GetMysqlConfig().GetPort(),
        config.GetMysqlConfig().GetDb())
    
    // GORM 配置
    gormConfig := &gorm.Config{
        // 日志配置
        Logger: logger.Default.LogMode(logger.Silent), // 默认静默
    }
    
    // 开发环境显示 SQL
    if config.GetToolLogConfig().GetDevelopment() {
        gormConfig.Logger = logger.Default.LogMode(logger.Info)
    }
    
    // 连接数据库
    var err error
    mysqlDb, err = gorm.Open(mysql.Open(dsn), gormConfig)
    if err != nil {
        panic(err)
    }
    
    // 获取底层的 sql.DB 设置连接池
    sqlDB, err := mysqlDb.DB()
    if err != nil {
        panic(err)
    }
    
    // 设置连接池（注意：参数名可能和 Xorm 相反）
    sqlDB.SetMaxIdleConns(config.GetMysqlConfig().GetMaxIdle())  // 最大空闲连接
    sqlDB.SetMaxOpenConns(config.GetMysqlConfig().GetMaxOpen())  // 最大打开连接
    sqlDB.SetConnMaxLifetime(time.Hour)  // 连接最大生存时间
    
    // 测试连接
    if err = sqlDB.Ping(); err != nil {
        panic(err)
    }
    
    tool.GetLogger().Debug("mysql connected: " + dsn)
}

func closeMysql() {
    if mysqlDb != nil {
        sqlDB, err := mysqlDb.DB()
        if err == nil {
            _ = sqlDB.Close()
        }
    }
}
```

**关键变化：**
- ✅ `xorm.NewEngine()` → `gorm.Open(mysql.Open(dsn), config)`
- ✅ 连接字符串格式变化（`@()` → `@tcp()`，添加 `parseTime=True&loc=Local`）
- ✅ 连接池设置方式变化（需要先获取 `sql.DB`）
- ✅ 日志配置方式变化（使用 GORM 的 logger）

---

### 步骤2：修改数据库接口（base/db/db.go）

#### 当前代码（Xorm）：
```go
package db

import (
    "github.com/go-xorm/xorm"
)

var (
    mysqlDb *xorm.Engine
)

func GetMySqlDb() *xorm.Engine {
    return mysqlDb
}
```

#### 修改后（GORM）：
```go
package db

import (
    "gorm.io/gorm"
)

var (
    mysqlDb *gorm.DB
)

func GetMySqlDb() *gorm.DB {
    return mysqlDb
}
```

**关键变化：**
- ✅ `*xorm.Engine` → `*gorm.DB`
- ✅ 导入包：`github.com/go-xorm/xorm` → `gorm.io/gorm`

---

### 步骤3：修改 Service 结构体类型

#### 文件1：model/short_url/short_url.go

#### 当前代码（Xorm）：
```go
package short_url

import (
    "github.com/go-xorm/xorm"
)

type service struct {
    m        *xorm.Engine
    r        *redis.Client
    sequence sequence.Service
}
```

#### 修改后（GORM）：
```go
package short_url

import (
    "gorm.io/gorm"
)

type service struct {
    m        *gorm.DB  // 改为 GORM
    r        *redis.Client
    sequence sequence.Service
}
```

#### 文件2：model/sequence/sequence.go

#### 当前代码（Xorm）：
```go
package sequence

import (
    "github.com/go-xorm/xorm"
)

type service struct {
    m *xorm.Engine
    r *redis.Client
}
```

#### 修改后（GORM）：
```go
package sequence

import (
    "gorm.io/gorm"
)

type service struct {
    m *gorm.DB  // 改为 GORM
    r *redis.Client
}
```

---

### 步骤4：修改数据库操作代码（model/short_url/links.go）

这是最关键的步骤，需要修改所有的数据库操作。

#### 4.1 修改 Links 结构体（添加 GORM 标签）

#### 当前代码（Xorm）：
```go
type Links struct {
    Id         int    `json:"id"`
    Url        string `json:"url"`
    Keyword    string `json:"keyword"`
    Status     int    `json:"status"`
    CreateTime int64  `json:"create_time"`
    UpdateTime int64  `json:"update_time"`
}
```

#### 修改后（GORM）：
```go
type Links struct {
    Id         uint   `gorm:"primaryKey;autoIncrement" json:"id"`
    Url        string `gorm:"type:varchar(200);uniqueIndex:idx_url;not null" json:"url"`
    Keyword    string `gorm:"type:varchar(50);uniqueIndex:idx_keyword;not null" json:"keyword"`
    Status     int    `gorm:"type:tinyint;not null;comment:'1=系统分配 2=自定义'" json:"status"`
    CreateTime int64  `gorm:"column:create_time" json:"create_time"`
    UpdateTime int64  `gorm:"column:update_time" json:"update_time"`
}

// TableName 指定表名（可选，GORM 会自动推断）
func (Links) TableName() string {
    return "links"
}
```

**关键变化：**
- ✅ 添加 GORM 标签：`gorm:"primaryKey"`
- ✅ 唯一索引：`uniqueIndex:idx_url`
- ✅ 字段类型和约束：`type:varchar(200)`
- ✅ 表名映射：`TableName()` 方法

---

#### 4.2 修改 GetLinksByUrl() 方法

#### 当前代码（Xorm）：
```go
func (s *service) GetLinksByUrl(url string) (*Links, error) {
    var (
        err   error
        has   bool
        links = &Links{}
    )
    has, err = s.m.Where("url = ?", url).Get(links)
    if err != nil {
        tool.GetLogger().Error("[GetLinksByUrl] Where", zap.Error(err))
        return nil, err
    }
    if !has {
        return nil, nil
    }
    return links, nil
}
```

#### 修改后（GORM）：
```go
func (s *service) GetLinksByUrl(url string) (*Links, error) {
    var links Links
    err := s.m.Where("url = ?", url).First(&links).Error
    
    if err == gorm.ErrRecordNotFound {
        // 没找到，返回 nil
        return nil, nil
    }
    if err != nil {
        // 其他错误
        tool.GetLogger().Error("[GetLinksByUrl] query failed", zap.Error(err))
        return nil, err
    }
    
    return &links, nil
}
```

**关键变化：**
- ✅ `Get()` → `First()`
- ✅ 不再需要 `has` 变量，通过 `gorm.ErrRecordNotFound` 判断
- ✅ 错误处理方式变化（GORM 返回 error，不是 `(has, err)`）

---

#### 4.3 修改 GetLinksByKeyword() 方法

#### 当前代码（Xorm）：
```go
func (s *service) GetLinksByKeyword(keyword string) (*Links, error) {
    var (
        err   error
        has   bool
        links = &Links{}
    )
    has, err = s.m.Where("keyword = ?", keyword).Get(links)
    if err != nil {
        tool.GetLogger().Error("[GetLinksByKeyword] Where", zap.Error(err))
        return nil, err
    }
    if !has {
        return nil, nil
    }
    return links, nil
}
```

#### 修改后（GORM）：
```go
func (s *service) GetLinksByKeyword(keyword string) (*Links, error) {
    var links Links
    err := s.m.Where("keyword = ?", keyword).First(&links).Error
    
    if err == gorm.ErrRecordNotFound {
        // 没找到
        return nil, nil
    }
    if err != nil {
        // 其他错误
        tool.GetLogger().Error("[GetLinksByKeyword] query failed", zap.Error(err))
        return nil, err
    }
    
    return &links, nil
}
```

**关键变化：**
- ✅ 与 `GetLinksByUrl()` 相同的变化

---

#### 4.4 修改 CreateLinks() 方法中的插入操作

#### 当前代码（Xorm）：
```go
links = new(Links)
links.Status = status
links.Keyword = keyword
links.CreateTime = tool.GetTime()
links.UpdateTime = tool.GetTime()
links.Url = url

if _, err = s.m.InsertOne(links); err != nil {
    tool.GetLogger().Warn("[CreateLinks] InsertOne failed", zap.Error(err))
    return keyword, err
}
```

#### 修改后（GORM）：
```go
links = &Links{
    Status:     status,
    Keyword:    keyword,
    CreateTime: tool.GetTime(),
    UpdateTime: tool.GetTime(),
    Url:        url,
}

if err = s.m.Create(links).Error; err != nil {
    tool.GetLogger().Error("[CreateLinks] insert failed", zap.Error(err))
    return keyword, err
}
```

**关键变化：**
- ✅ `InsertOne()` → `Create()`
- ✅ GORM 的 `Create()` 会自动填充主键（如果有自增ID）
- ✅ 错误处理简化（不需要返回值）

---

## 四、代码对比示例

### 4.1 查询操作对比

| 操作 | Xorm | GORM |
|------|------|------|
| **查询单条** | `has, err := db.Where("id = ?", 1).Get(&user)` | `err := db.Where("id = ?", 1).First(&user).Error` |
| **判断是否找到** | `if !has { ... }` | `if err == gorm.ErrRecordNotFound { ... }` |
| **查询多条** | `err := db.Find(&users)` | `err := db.Find(&users).Error` |

### 4.2 插入操作对比

| 操作 | Xorm | GORM |
|------|------|------|
| **插入单条** | `affected, err := db.InsertOne(&user)` | `err := db.Create(&user).Error` |
| **插入多条** | `affected, err := db.Insert(&users)` | `err := db.CreateInBatches(&users, 100).Error` |

### 4.3 更新操作对比

| 操作 | Xorm | GORM |
|------|------|------|
| **更新** | `affected, err := db.ID(1).Update(&user)` | `err := db.Model(&user).Where("id = ?", 1).Updates(&user).Error` |

---

## 五、迁移后测试

### 5.1 功能测试清单

- [ ] **创建短链接（系统分配）**
  ```bash
  POST /v1/create_url
  url=https://www.google.com
  status=1
  ```
  预期：返回短链接，数据库中新增记录

- [ ] **创建短链接（自定义短码）**
  ```bash
  POST /v1/create_url
  url=https://www.baidu.com
  status=2
  keyword=baidu
  ```
  预期：返回自定义短链接，数据库中新增记录

- [ ] **重复创建同一长链接**
  ```bash
  POST /v1/create_url
  url=https://www.google.com
  status=1
  ```
  预期：返回之前创建的短链接（幂等性）

- [ ] **访问短链接**
  ```bash
  GET /abc123
  ```
  预期：301 重定向到对应长链接

- [ ] **访问不存在的短链接**
  ```bash
  GET /notexist
  ```
  预期：404 错误

### 5.2 性能测试

```bash
# 使用 ab (Apache Bench) 测试
ab -n 1000 -c 10 http://127.0.0.1:8099/v1/create_url

# 或使用 wrk
wrk -t12 -c400 -d30s http://127.0.0.1:8099/v1/create_url
```

**预期结果：**
- 响应时间：< 50ms（P99）
- 错误率：0%
- QPS：> 500

### 5.3 数据库验证

```sql
-- 检查数据是否正确插入
SELECT * FROM links ORDER BY id DESC LIMIT 10;

-- 检查索引是否正确
SHOW INDEX FROM links;

-- 检查连接池配置
SHOW VARIABLES LIKE 'max_connections';
```

---

## 六、回滚方案

### 6.1 如果迁移失败

```bash
# 1. 切换回备份分支
git checkout backup-before-gorm-migration

# 2. 恢复依赖
go mod tidy

# 3. 重新运行
go run main.go
```

### 6.2 部分回滚（只回滚某个文件）

```bash
# 恢复单个文件
git checkout backup-before-gorm-migration -- model/short_url/links.go
```

---

## 七、迁移检查清单

### 迁移前 ✅

- [ ] 代码已备份（Git 分支）
- [ ] 已安装 GORM 依赖
- [ ] 已了解 GORM API 差异

### 迁移中 ✅

- [ ] `base/db/mysql.go` - 连接初始化
- [ ] `base/db/db.go` - 返回类型
- [ ] `model/short_url/short_url.go` - service 类型
- [ ] `model/sequence/sequence.go` - service 类型
- [ ] `model/short_url/links.go` - Links 结构体标签
- [ ] `model/short_url/links.go` - GetLinksByUrl()
- [ ] `model/short_url/links.go` - GetLinksByKeyword()
- [ ] `model/short_url/links.go` - CreateLinks()

### 迁移后 ✅

- [ ] 删除 Xorm 依赖：`go mod tidy`
- [ ] 编译通过：`go build`
- [ ] 功能测试通过
- [ ] 性能测试通过
- [ ] 代码审查完成

---

## 八、常见问题与解决方案

### Q1: GORM 返回的错误如何处理？

**A:** GORM 使用 `gorm.ErrRecordNotFound` 表示记录不存在：
```go
if err == gorm.ErrRecordNotFound {
    // 记录不存在
} else if err != nil {
    // 其他错误
}
```

### Q2: 如何保持与现有数据库兼容？

**A:** 使用 `TableName()` 方法指定表名，使用 `gorm:"column:xxx"` 指定字段名：
```go
func (Links) TableName() string {
    return "links"  // 保持原有表名
}
```

### Q3: 连接池设置有什么区别？

**A:** GORM 需要通过 `db.DB()` 获取底层 `sql.DB` 来设置连接池：
```go
sqlDB, _ := gormDb.DB()
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)
```

---

## 九、迁移时间估算

| 任务 | 时间 | 难度 |
|------|------|------|
| 安装依赖 | 5分钟 | 🟢 简单 |
| 修改连接代码 | 15分钟 | 🟡 中等 |
| 修改结构体类型 | 10分钟 | 🟢 简单 |
| 修改数据库操作 | 30-60分钟 | 🔴 困难 |
| 测试验证 | 30分钟 | 🟡 中等 |
| **总计** | **1.5-2小时** | - |

---

## 十、参考资料

- [GORM 官方文档](https://gorm.io/docs/)
- [GORM MySQL 驱动](https://gorm.io/docs/connecting_to_the_database.html#MySQL)
- [Xorm vs GORM 对比](https://gorm.io/docs/)

---

**迁移完成后，记得更新 `go.mod` 删除 Xorm 依赖！**

```bash
go mod tidy
```

---

**文档版本：** v1.0  
**创建日期：** 2025-01  
**适用项目：** short_url

