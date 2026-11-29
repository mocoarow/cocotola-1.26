//go:build medium

package initialize_test

import (
	"log"
	"os"
	"testing"

	"gorm.io/gorm"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/postgrestest"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	cfg, err := postgrestest.ConfigFromEnv(os.Getenv)
	if err != nil {
		log.Fatalf("load test postgres config: %v", err)
	}
	db, err := postgrestest.Open(cfg, "initialize_test")
	if err != nil {
		log.Fatalf("open postgres: %v", err)
	}
	testDB = db

	exitCode := m.Run()

	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("get sql.DB: %v", err)
	} else {
		if err := sqlDB.Close(); err != nil {
			log.Printf("close sql.DB: %v", err)
		}
	}

	os.Exit(exitCode)
}
