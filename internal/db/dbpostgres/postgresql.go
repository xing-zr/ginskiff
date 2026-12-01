package dbpostgres

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/xing-zr/ginskiff/internal/db/dbconfig"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// CommonConnect 通用数据库连接
func CommonConnect(dbDsn string, dbPrefix string) *gorm.DB {
	// 创建数据库连接
	db, err := gorm.Open(postgresqlNew(dbDsn), dbconfig.GormConfig(dbPrefix))
	if err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	// 连接池配置
	dbconfig.DbpoolConfig(db)

	return db
}

// Dsn 取得数据库DSN。
// connect_timeout 只能是整数秒。statement_timeout 单位是毫秒，同时限制读写语句；驱动没有单独的写超时。
func Dsn(dbUsername, dbPassword, dbHost, dbName string, connectTimeout, readTimeout, writeTimeout time.Duration) string {
	hostInfo := strings.Split(dbHost, ":")
	connectSec := int64((connectTimeout + time.Second - 1) / time.Second)
	if connectSec < 1 {
		connectSec = 1
	}
	statement := readTimeout
	if writeTimeout > statement {
		statement = writeTimeout
	}
	statementMS := statement.Milliseconds()
	if statementMS < 1 {
		statementMS = 1
	}
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai connect_timeout=%d statement_timeout=%d",
		hostInfo[0], dbUsername, dbPassword, dbName, hostInfo[1], connectSec, statementMS)
}

// postgresqlNew 返回postgresql连接
func postgresqlNew(dbDsn string) gorm.Dialector {
	return postgres.New(postgres.Config{
		DSN: dbDsn,
		// PreferSimpleProtocol: true, // disables implicit prepared statement usage
		// WithoutReturning: false,
	})
}
