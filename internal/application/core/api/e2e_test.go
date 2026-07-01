package api

import (
    "database/sql"
    "fmt"
    "net"
    "os/exec"
    "testing"
    "time"

    paymentpb "github.com/ruandg/microservices-proto/golang/payment"
    dbpkg "github.com/bruza/microservices/order/internal/adapters/db"
    paypkg "github.com/bruza/microservices/order/internal/adapters/payment"
    "github.com/bruza/microservices/order/internal/application/core/domain"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "google.golang.org/grpc"
)

func runCompose(cmdArgs ...string) error {
    cmd := exec.Command("docker-compose", cmdArgs...)
    return cmd.Run()
}

func waitForMySQL(dsn string, timeout time.Duration) error {
    deadline := time.Now().Add(timeout)
    for time.Now().Before(deadline) {
        db, err := sql.Open("mysql", dsn)
        if err == nil {
            err = db.Ping()
            db.Close()
            if err == nil {
                return nil
            }
        }
        time.Sleep(500 * time.Millisecond)
    }
    return fmt.Errorf("mysql not ready within %s", timeout)
}

func TestE2E_WithMySQLContainer(t *testing.T) {
    // bring up mysql
    if err := runCompose("-f", "docker-compose.test.yml", "up", "-d"); err != nil {
        t.Skipf("docker-compose up failed: %v", err)
    }
    defer runCompose("-f", "docker-compose.test.yml", "down")

    dsn := "root:rootpass@tcp(127.0.0.1:3307)/orders_test?parseTime=true"
    if err := waitForMySQL("root:rootpass@tcp(127.0.0.1:3307)/", 30*time.Second); err != nil {
        t.Fatalf("mysql not ready: %v", err)
    }

    // ensure clean DB
    gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        t.Fatalf("failed open gorm: %v", err)
    }
    // AutoMigrate will create tables
    if err := gdb.AutoMigrate(&dbpkg.Order{}, &dbpkg.OrderItem{}, &dbpkg.Stock{}); err != nil {
        t.Fatalf("migrate: %v", err)
    }
    gdb.Exec("DELETE FROM order_items")
    gdb.Exec("DELETE FROM orders")
    gdb.Exec("DELETE FROM stocks")

    // Seed "p1"
    gdb.Create(&dbpkg.Stock{ProductCode: "p1", Quantity: 100})

    // start payment server
    lis, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil { t.Fatalf("listen: %v", err) }
    srv := grpc.NewServer()
    tp := &testPaymentServer{}
    paymentpb.RegisterPaymentServer(srv, tp)
    go srv.Serve(lis)
    defer srv.Stop()

    // create real adapters
    dbAdapter, err := dbpkg.NewAdapter(dsn)
    if err != nil { t.Fatalf("db adapter: %v", err) }
    payAdapter, err := paypkg.NewAdapter(lis.Addr().String())
    if err != nil { t.Fatalf("payment adapter: %v", err) }

    app := NewApplication(dbAdapter, payAdapter, fakeShippingE2E{})

    // scenario: payment >1000 -> InvalidArgument and order canceled
    items := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 2000.0, Quantity: 1}}
    order := domain.NewOrder(1, items)
    _, err = app.PlaceOrder(order)
    if err == nil { t.Fatalf("expected error") }

    // scenario: total items >50 validation
    items2 := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 1.0, Quantity: 51}}
    order2 := domain.NewOrder(1, items2)
    _, err = app.PlaceOrder(order2)
    if err == nil { t.Fatalf("expected validation error") }

    // scenario: success
    items3 := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 10.0, Quantity: 1}}
    order3 := domain.NewOrder(1, items3)
    res, err := app.PlaceOrder(order3)
    if err != nil { t.Fatalf("unexpected: %v", err) }
    if res.Status != "Paid" { t.Fatalf("expected Paid, got %s", res.Status) }
}

type fakeShippingE2E struct{}

func (f fakeShippingE2E) CalculateShipping(order *domain.Order) (int32, error) {
	return 3, nil
}

