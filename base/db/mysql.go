package db

import (
	"fmt"
	"short_url/base/config"
	"short_url/base/tool"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func initMysql() {
	// 构建 GORM 的 DSN（Data Source Name）
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.GetMysqlConfig().GetName(),
		config.GetMysqlConfig().GetPass(),
		config.GetMysqlConfig().GetIP(),
		config.GetMysqlConfig().GetPort(),
		config.GetMysqlConfig().GetDb())

	// GORM 配置
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // 默认静默模式
	}

	// 开发环境显示 SQL 日志
	if config.GetToolLogConfig().GetDevelopment() {
		gormConfig.Logger = logger.Default.LogMode(logger.Info) // 显示 SQL 语句
	}

	// 连接数据库
	var err error
	mysqlDb, err = gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		tool.GetLogger().Error("mysql connection failed", zap.Error(err))
		panic(err)
	}

	// 获取底层的 sql.DB 来设置连接池
	sqlDB, err := mysqlDb.DB()
	if err != nil {
		tool.GetLogger().Error("get sql.DB failed", zap.Error(err))
		panic(err)
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(config.GetMysqlConfig().GetMaxIdle()) // 最大空闲连接数
	sqlDB.SetMaxOpenConns(config.GetMysqlConfig().GetMaxOpen()) // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour)                         // 连接最大生存时间

	// 测试连接
	if err = sqlDB.Ping(); err != nil {
		tool.GetLogger().Error("mysql ping failed", zap.Error(err))
		panic(err)
	}

	tool.GetLogger().Debug("mysql connected", zap.String("dsn", dsn))
}

func closeMysql() {
	if mysqlDb != nil {
		sqlDB, err := mysqlDb.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	}
}
