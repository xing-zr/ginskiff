package dbmysql

import (
	"fmt"
	"log"
	"time"

	"github.com/xing-zr/ginskiff/internal/db/dbconfig"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// CommonConnect 通用数据库连接
func CommonConnect(dbDsn string, dbPrefix string) *gorm.DB {
	// 创建数据库连接
	db, err := gorm.Open(mysqlNew(dbDsn), dbconfig.GormConfig(dbPrefix))
	if err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	// 连接池配置
	dbconfig.DbpoolConfig(db)

	return db
}

// Dsn 取得数据库DSN。timeout、readTimeout、writeTimeout 使用 time.Duration 的字符串，驱动按这个格式解析。
func Dsn(dbUsername, dbPassword, dbHost, dbName string, connectTimeout, readTimeout, writeTimeout time.Duration) string {
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=%s&readTimeout=%s&writeTimeout=%s",
		dbUsername, dbPassword, dbHost, dbName, connectTimeout, readTimeout, writeTimeout)
}

// MysqlNew 返回mysql连接
func mysqlNew(dbDsn string) gorm.Dialector {
	return mysql.New(mysql.Config{
		DSN:                       dbDsn, // DSN data source name
		DefaultStringSize:         256,   // string 类型字段的默认长度
		DisableDatetimePrecision:  true,  // 禁用 datetime 精度
		DontSupportRenameIndex:    true,  // 重命名索引时采用删除并新建的方式
		DontSupportRenameColumn:   true,  // 用 `change` 重命名列
		SkipInitializeWithVersion: false, // 根据当前 MySQL 版本自动配置
	})
}
