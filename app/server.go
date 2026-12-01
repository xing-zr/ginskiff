package app

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/middlewares"
	"github.com/xing-zr/ginskiff/app/router"
	"github.com/xing-zr/ginskiff/config"
	"github.com/xing-zr/ginskiff/internal/db"
	"github.com/xing-zr/ginskiff/internal/logger"
	"github.com/xing-zr/ginskiff/internal/redis"
	"go.uber.org/zap"
)

type Server struct {
}

func Init(configPath string) {
	// 配置初始化
	config.Init(configPath)
	// 日志初始化
	logger.Init()
	// 数据库初始化
	db.Init()
	// redis初始化
	redis.Init()
}

func (h *Server) Run() {
	// 禁用控制台颜色
	gin.DisableConsoleColor()

	// 是否启用调试模式
	if config.Conf.AppDebug == false {
		gin.SetMode(gin.ReleaseMode)
	}

	// 初始化gin
	engine := gin.New()
	engine.Use(middlewares.Trace())
	engine.Use(middlewares.Cors())
	engine.Use(middlewares.AccessLog())
	engine.Use(middlewares.Recovery())

	// 加载路由
	router.ApiRoute(engine)

	// 初始化HTTP服务
	srv := &http.Server{
		Addr:         ":" + config.Conf.HttpPort,
		Handler:      engine,
		ReadTimeout:  config.Conf.HTTPReadTimeout,
		WriteTimeout: config.Conf.HTTPWriteTimeout,
		IdleTimeout:  config.Conf.HTTPIdleTimeout,
	}

	go func() {
		// 启动服务
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Logger.Fatal("http server listen", zap.Error(err))
		}
	}()

	// 定义接收信号channel
	quit := make(chan os.Signal, 1)
	// 监听中断信号
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	// 监听到中断信号
	<-quit

	logger.Logger.Info("shutdown server")
	// 创建一个超时10秒的context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// 延迟释放超时context
	defer cancel()
	// 关闭服务，处理超时时间内的所有请求
	if err := srv.Shutdown(ctx); err != nil {
		logger.Logger.Error("http server shutdown", zap.Error(err))
	}
	if err := redis.Close(); err != nil {
		logger.Logger.Error("redis close", zap.Error(err))
	}
	if err := db.Close(); err != nil {
		logger.Logger.Error("db close", zap.Error(err))
	}
	logger.Logger.Info("server exiting")
	_ = logger.Logger.Sync()
}
