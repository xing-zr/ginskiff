package dbconfig

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/xing-zr/ginskiff/config"
	loggerlib "github.com/xing-zr/ginskiff/internal/logger"
	"github.com/xing-zr/ginskiff/internal/trace"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// DbpoolConfig 连接池配置
func DbpoolConfig(db *gorm.DB) {
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	sqlDB.SetMaxIdleConns(config.Conf.DB.MaxIdleConns)
	sqlDB.SetMaxOpenConns(config.Conf.DB.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(config.Conf.DB.ConnMaxLifetime)
}

// GormConfig 返回数据库扩展配置
func GormConfig(dbPrefix string) *gorm.Config {
	return &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   dbPrefix, // 设置表前缀
			SingularTable: true,     // 禁用表名后拼s
		},
		Logger:                                   newDBLogger(),
		DisableForeignKeyConstraintWhenMigrating: true, // 禁用自动创建外键约束
	}
}

/*** 日志处理 ***/

// SlowThreshold 慢日志配置
const SlowThreshold = time.Second * 2

type dblogger struct {
	LogLevel logger.LogLevel
}

func newDBLogger() dblogger {
	level := logger.Warn
	if config.Conf.AppDebug {
		level = logger.Info
	}
	return dblogger{LogLevel: level}
}

func (l dblogger) zapLogger() *zap.Logger {
	return loggerlib.Logger.WithOptions(zap.AddCallerSkip(-1))
}

// LogMode log mode
func (l dblogger) LogMode(level logger.LogLevel) logger.Interface {
	l.LogLevel = level
	return l
}

// Info print info
func (l dblogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Info {
		l.zapLogger().Info(fmt.Sprintf(msg, data...), zap.String("trace_id", trace.ID(ctx)))
	}
}

// Warn print warn messages
func (l dblogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Warn {
		l.zapLogger().Warn(fmt.Sprintf(msg, data...), zap.String("trace_id", trace.ID(ctx)))
	}
}

// Error print error messages
func (l dblogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= logger.Error {
		l.zapLogger().Error(fmt.Sprintf(msg, data...), zap.String("trace_id", trace.ID(ctx)))
	}
}

// Trace print sql message
func (l dblogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.LogLevel <= logger.Silent {
		return
	}

	elapsed := time.Since(begin)
	elapsedMS := float64(elapsed.Nanoseconds()) / 1e6
	switch {
	case err != nil && l.LogLevel >= logger.Error && !errors.Is(err, logger.ErrRecordNotFound):
		sql, rows := fc()
		l.zapLogger().Error("sql",
			zap.String("trace_id", trace.ID(ctx)),
			zap.Error(err),
			zap.Float64("elapsed_ms", elapsedMS),
			zap.Int64("rows", rows),
			zap.String("sql", sql),
		)
	case elapsed > SlowThreshold && l.LogLevel >= logger.Warn:
		sql, rows := fc()
		l.zapLogger().Warn("sql_slow",
			zap.String("trace_id", trace.ID(ctx)),
			zap.Float64("elapsed_ms", elapsedMS),
			zap.Int64("rows", rows),
			zap.String("sql", sql),
		)
	case l.LogLevel >= logger.Info:
		sql, rows := fc()
		l.zapLogger().Info("sql",
			zap.String("trace_id", trace.ID(ctx)),
			zap.Float64("elapsed_ms", elapsedMS),
			zap.Int64("rows", rows),
			zap.String("sql", sql),
		)
	}
}
