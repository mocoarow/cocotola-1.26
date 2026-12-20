//go:build medium

package gateway_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync/atomic"
	"testing"

	"gorm.io/gorm"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/postgrestest"
)

var testDB *gorm.DB

type readCounterKey struct{}

// withReadCounter returns a context whose reads (gorm Query and Row callbacks) are counted.
func withReadCounter(ctx context.Context) (context.Context, *atomic.Int32) {
	counter := new(atomic.Int32)
	return context.WithValue(ctx, readCounterKey{}, counter), counter
}

func countRead(db *gorm.DB) {
	if counter, ok := db.Statement.Context.Value(readCounterKey{}).(*atomic.Int32); ok {
		counter.Add(1)
	}
}

func registerReadCounter(db *gorm.DB) error {
	if err := db.Callback().Query().Before("gorm:query").Register("test:count_query", countRead); err != nil {
		return fmt.Errorf("register query counter: %w", err)
	}
	if err := db.Callback().Row().Before("gorm:row").Register("test:count_row", countRead); err != nil {
		return fmt.Errorf("register row counter: %w", err)
	}
	return nil
}

func TestMain(m *testing.M) {
	cfg, err := postgrestest.ConfigFromEnv(os.Getenv)
	if err != nil {
		log.Fatalf("load test postgres config: %v", err)
	}
	db, err := postgrestest.Open(cfg, "gateway_test")
	if err != nil {
		log.Fatalf("open postgres: %v", err)
	}
	if err := registerReadCounter(db); err != nil {
		log.Fatalf("%v", err)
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
