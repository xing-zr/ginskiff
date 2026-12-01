package db

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xing-zr/ginskiff/config"
	"github.com/xing-zr/ginskiff/internal/db/dbmysql"
	"github.com/xing-zr/ginskiff/internal/db/dbpostgres"
	"gorm.io/gorm"
)

// DB 默认数据库
var DB *gorm.DB

// With 返回带上当前请求 context 的数据库会话，SQL 日志才能读到 trace_id。
func With(c *gin.Context) *gorm.DB {
	if c == nil || c.Request == nil {
		return DB.WithContext(context.Background())
	}
	return DB.WithContext(c.Request.Context())
}

func Init() {
	d := config.Conf.DB
	switch strings.ToLower(d.DBDriver) {
	case "mysql":
		DB = dbmysql.CommonConnect(dbmysql.Dsn(d.Username, d.Password, d.Host, d.Name, d.ConnectTimeout, d.ReadTimeout, d.WriteTimeout), d.Prefix)
	case "postgresql":
		DB = dbpostgres.CommonConnect(dbpostgres.Dsn(d.Username, d.Password, d.Host, d.Name, d.ConnectTimeout, d.ReadTimeout, d.WriteTimeout), d.Prefix)
	default:
		log.Fatalf("[fatal] %s\n", "db_driver is not supported")
	}
	if err := ping(d.ConnectTimeout); err != nil {
		log.Fatalf("[fatal] database ping: %s\n", err)
	}
}

// ping 启动时确认数据库可达，连不上就退出。
func ping(timeout time.Duration) error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return sqlDB.PingContext(ctx)
}

// Close 关闭数据库连接池。
func Close() error {
	if DB == nil {
		return nil
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func IsMysql() bool {
	return strings.ToLower(config.Conf.DB.DBDriver) == "mysql"
}

func IsPostgresql() bool {
	return strings.ToLower(config.Conf.DB.DBDriver) == "postgresql"
}

// TruncateTable 截断数据表
func TruncateTable(DB *gorm.DB, dbModel interface{}) {
	stmt := &gorm.Statement{DB: DB}
	_ = stmt.Parse(dbModel)
	DB.Exec(fmt.Sprintf("TRUNCATE TABLE %s", stmt.Schema.Table))
	if IsPostgresql() {
		// 重置自增ID
		DB.Exec(fmt.Sprintf("ALTER SEQUENCE %s_%s_seq RESTART WITH 1", stmt.Schema.Table, stmt.Schema.PrimaryFields[0].DBName))
	}
}

// TableNotExist 表格不存在错误
func TableNotExist(err error) bool {
	if IsMysql() {
		mysqlErr, ok := err.(*mysql.MySQLError)
		return ok && "1146" == fmt.Sprintf("%d", mysqlErr.Number) && "42S02" == fmt.Sprintf("%s", mysqlErr.SQLState)
	}
	if IsPostgresql() {
		pgErr, ok := err.(*pgconn.PgError)
		return ok && "42P01" == pgErr.Code
	}
	return false
}

// Migrate 数据库迁移
func Migrate(db *gorm.DB, dst ...interface{}) error {
	if IsMysql() {
		for _, d := range dst {
			var tableComment string
			var err error
			v := reflect.ValueOf(d)
			modelType := reflect.Indirect(v).Type()
			modelCommentField := modelType.Field(0)
			if modelCommentField.Name == "_tableComment" {
				tableComment = "COMMENT='" + modelCommentField.Tag.Get("comment") + "'"
			}
			err = db.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 "+tableComment).AutoMigrate([]any{d}...)
			if err != nil {
				log.Fatalf("[fatal] %s\n", err)
			}
		}
		return nil
	}
	if IsPostgresql() {
		return db.AutoMigrate(dst...)
	}
	return nil
}
