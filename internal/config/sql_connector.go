package config

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

// DB 全局数据库连接
var DB *sqlx.DB

// InitGlobalDatabaseConnection 根据全局配置初始化数据库连接并校验
func InitGlobalDatabaseConnection() error {
	mysqlCfg := GetMySQL()
	if mysqlCfg.URL == "" {
		return fmt.Errorf("mysql.url 未配置，请在配置文件中设置 mysql.url")
	}

	db, err := sqlx.Open(mysqlCfg.Driver, mysqlCfg.URL)
	if err != nil {
		return fmt.Errorf("打开数据库连接失败: %w", err)
	}

	// 连接池参数来自配置
	maxLifeTime := time.Duration(mysqlCfg.MaxLifeTimeMin) * time.Minute
	if maxLifeTime <= 0 {
		maxLifeTime = time.Minute * 3
	}
	db.SetConnMaxLifetime(maxLifeTime)

	maxOpen := mysqlCfg.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 10
	}
	db.SetMaxOpenConns(maxOpen)

	maxIdle := mysqlCfg.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 10
	}
	db.SetMaxIdleConns(maxIdle)

	// 校验连接是否可用
	if err = db.Ping(); err != nil {
		_ = db.Close()
		return fmt.Errorf("数据库 Ping 失败: %w", err)
	}

	DB = db
	fmt.Println("数据库连接已就绪, stats:", db.Stats())
	return nil
}

// CloseDB 关闭全局数据库连接，程序退出时调用
func CloseDB() {
	if DB != nil {
		_ = DB.Close()
		DB = nil
	}
}
