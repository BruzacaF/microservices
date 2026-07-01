package api

import (
    "context"
    "net"
    "testing"

    paymentpb "github.com/ruandg/microservices-proto/golang/payment"
    "github.com/bruza/microservices/order/internal/adapters/payment"
    "github.com/bruza/microservices/order/internal/application/core/domain"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// testPaymentServer implements a minimal payment server for integration tests
type testPaymentServer struct {
    paymentpb.UnimplementedPaymentServer
    callCount int
}

func (s *testPaymentServer) Create(ctx context.Context, req *paymentpb.CreatePaymentRequest) (*paymentpb.CreatePaymentResponse, error) {
    s.callCount++
    if req.TotalPrice > 1000 {
        return nil, status.Errorf(codes.InvalidArgument, "Payment over 1000 is not allowed.")
    }
    return &paymentpb.CreatePaymentResponse{PaymentId: 1}, nil
}

// simple in-memory DB fake for integration tests
type fakeDBInt struct{
    store map[int64]domain.Order
    nextID int64
    saveCall int
}

func newFakeDBInt() *fakeDBInt {
    return &fakeDBInt{store: make(map[int64]domain.Order), nextID: 1}
}

func (f *fakeDBInt) Get(id string) (domain.Order, error) { return domain.Order{}, nil }

func (f *fakeDBInt) Save(order *domain.Order) error {
    f.saveCall++
    if order.ID == 0 {
        order.ID = f.nextID
        f.nextID++
    }
    f.store[order.ID] = *order
    return nil
}

func (f *fakeDBInt) CheckStock(productCode string) (bool, error) {
    if productCode == "p1" {
        return true, nil
    }
    return false, nil
}

type fakeShippingInt struct{}

func (f fakeShippingInt) CalculateShipping(order *domain.Order) (int32, error) {
    return 3, nil
}

func (f *fakeDBInt) GetStored(id int64) (domain.Order, bool) {
    o, ok := f.store[id]
    return o, ok
}

func TestIntegration_PaymentServer_InvalidArgumentAndCanceled(t *testing.T) {
    // start test payment server
    lis, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil { t.Fatalf("listen: %v", err) }
    srv := grpc.NewServer()
    tp := &testPaymentServer{}
    paymentpb.RegisterPaymentServer(srv, tp)
    go srv.Serve(lis)
    defer srv.Stop()

    // create real adapter to test server
    addr := lis.Addr().String()
    payAdapter, err := payment.NewAdapter(addr)
    if err != nil { t.Fatalf("failed to create payment adapter: %v", err) }

    db := newFakeDBInt()
    app := NewApplication(db, payAdapter, fakeShippingInt{})

    items := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 2000.0, Quantity: 1}}
    order := domain.NewOrder(1, items)

    _, err = app.PlaceOrder(order)
    if err == nil { t.Fatalf("expected error from payment server") }
    st, _ := status.FromError(err)
    if st.Code() != codes.InvalidArgument { t.Fatalf("expected InvalidArgument, got %v", st.Code()) }

    // payment server should have been called once
    if tp.callCount != 1 { t.Fatalf("expected payment server called once, got %d", tp.callCount) }

    stored, ok := db.GetStored(1)
    if !ok { t.Fatalf("expected order saved") }
    if stored.Status != "Canceled" { t.Fatalf("expected Canceled, got %s", stored.Status) }
}

func TestIntegration_TotalItemsValidation_PreventPaymentCall(t *testing.T) {
    // start test payment server
    lis, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil { t.Fatalf("listen: %v", err) }
    srv := grpc.NewServer()
    tp := &testPaymentServer{}
    paymentpb.RegisterPaymentServer(srv, tp)
    go srv.Serve(lis)
    defer srv.Stop()

    addr := lis.Addr().String()
    payAdapter, err := payment.NewAdapter(addr)
    if err != nil { t.Fatalf("failed to create payment adapter: %v", err) }

    db := newFakeDBInt()
    app := NewApplication(db, payAdapter, fakeShippingInt{})

    items := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 1.0, Quantity: 51}}
    order := domain.NewOrder(1, items)

    _, err = app.PlaceOrder(order)
    if err == nil { t.Fatalf("expected validation error") }
    st, _ := status.FromError(err)
    if st.Code() != codes.InvalidArgument { t.Fatalf("expected InvalidArgument, got %v", st.Code()) }

    if tp.callCount != 0 { t.Fatalf("expected payment server not called, got %d", tp.callCount) }
}

func TestIntegration_PaymentSuccess_Paid(t *testing.T) {
    lis, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil { t.Fatalf("listen: %v", err) }
    srv := grpc.NewServer()
    tp := &testPaymentServer{}
    paymentpb.RegisterPaymentServer(srv, tp)
    go srv.Serve(lis)
    defer srv.Stop()

    addr := lis.Addr().String()
    payAdapter, err := payment.NewAdapter(addr)
    if err != nil { t.Fatalf("failed to create payment adapter: %v", err) }

    db := newFakeDBInt()
    app := NewApplication(db, payAdapter, fakeShippingInt{})

    items := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 10.0, Quantity: 1}}
    order := domain.NewOrder(1, items)

    res, err := app.PlaceOrder(order)
    if err != nil { t.Fatalf("unexpected error: %v", err) }
    if res.Status != "Paid" { t.Fatalf("expected Paid status, got %s", res.Status) }
    stored, ok := db.GetStored(res.ID)
    if !ok { t.Fatalf("expected order stored") }
    if stored.Status != "Paid" { t.Fatalf("expected stored Paid, got %s", stored.Status) }
    if tp.callCount != 1 { t.Fatalf("expected payment called once, got %d", tp.callCount) }
}
