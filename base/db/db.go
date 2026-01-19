package db

import (
	"sync"

	"go.mongodb.org/mongo-driver/mongo"

	"github.com/go-redis/redis"
	_ "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	err     error
	mysqlDb *gorm.DB
	redisDb *redis.Client
	mgo     *mongo.Client
	m       sync.Mutex
)

func Init() {
	m.Lock()
	defer m.Unlock()
	initMysql()
	initRedis()
	initMongoDb()
}

func GetMySqlDb() *gorm.DB {
	return mysqlDb
}

func CloseMySqlDb() {
	closeMysql()
}

func GetRedisDb() *redis.Client {
	return redisDb
}

func CloseRedisDb() {
	closeRedis()
}
