package core

import (
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// DSN 예시: user:pass@tcp(127.0.0.1:3306)/repoit_mvp?parseTime=true&loc=UTC&charset=utf8mb4
func OpenGorm(dsn string) *gorm.DB {
	gLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Info, // 개발: Info / 운영: Warn
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gLogger,
		// 단수/복수 자동 복수화 끄고, 우리가 TableName()으로 명시 매핑
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
		// DB의 현재시각을 UTC로 맞추고 싶다면:
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		panic(err)
	}
	return db
}
