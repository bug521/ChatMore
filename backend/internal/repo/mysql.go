package repo

import (
	"fmt"
	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql"
)

var (
	db *sqlx.DB
)

func NewMySQL(dsn string) (*sqlx.DB, error) {
	var err error
	db, err = sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("数据库ping失败: %w", err)
	}

	// 初始化迁移
	if err := InitMigrations(); err != nil {
		return nil, fmt.Errorf("初始化迁移失败: %w", err)
	}

	return db, nil
}

func GetDB() *sqlx.DB {
	return db
}

func Exec(query string, args ...interface{}) error {
	_, err := db.Exec(query, args...)
	return err
}

func Query(query string, args ...interface{}) (*sqlx.Rows, error) {
	return db.Queryx(query, args...)
}

func Get(dest interface{}, query string, args ...interface{}) error {
	return db.Get(dest, query, args...)
}

func Select(dest interface{}, query string, args ...interface{}) error {
	return db.Select(dest, query, args...)
}
