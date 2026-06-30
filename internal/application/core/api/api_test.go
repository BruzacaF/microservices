package api

import (
    "errors"
    "sync"
    "testing"

    "github.com/bruza/microservices/order/internal/application/core/domain"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// fakeDB implements ports.DBPort for tests
type fakeDB struct {
    mu       sync.Mutex
    store    map[int64]domain.Order
    nextID   int64
    saveCall int
}

func newFakeDB() *fakeDB {
    return &fakeDB{store: make(map[int64]domain.Order), nextID: 1}
}

func (f *fakeDB) Get(id string) (domain.Order, error) {
    // not used in tests
    return domain.Order{}, errors.New("not implemented")
}

func (f *fakeDB) Save(order *domain.Order) error {
    f.mu.Lock()
    defer f.mu.Unlock()
    f.saveCall++
    if order.ID == 0 {
        order.ID = f.nextID
        f.nextID++
    }
    f.store[order.ID] = *order
    return nil
}

func (f *fakeDB) GetStored(id int64) (domain.Order, bool) {
    f.mu.Lock()
    defer f.mu.Unlock()
    o, ok := f.store[id]
    return o, ok
}

// fakePayment implements ports.PaymentPort
type fakePayment struct {
    returnErr error
}

func (f *fakePayment) Charge(order *domain.Order) error {
    return f.returnErr
}

func TestPlaceOrder_TotalItemsValidation(t *testing.T) {
    db := newFakeDB()
    app := NewApplication(db, &fakePayment{returnErr: nil})

    // construct order with total quantity 51
    items := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 1.0, Quantity: 51}}
    order := domain.NewOrder(1, items)

    _, err := app.PlaceOrder(order)
    if err == nil {
        t.Fatalf("expected validation error for total items > 50")
    }
    st, _ := status.FromError(err)
    if st.Code() != codes.InvalidArgument {
        t.Fatalf("expected InvalidArgument, got %v", st.Code())
    }
    if db.saveCall != 0 {
        t.Fatalf("expected no db save on validation failure, got %d", db.saveCall)
    }
}

func TestPlaceOrder_PaymentInvalidArgument_PropagatedAndCanceled(t *testing.T) {
    db := newFakeDB()
    payErr := status.Errorf(codes.InvalidArgument, "payment over limit")
    app := NewApplication(db, &fakePayment{returnErr: payErr})

    items := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 10.0, Quantity: 1}}
    order := domain.NewOrder(1, items)

    _, err := app.PlaceOrder(order)
    if err == nil {
        t.Fatalf("expected payment error")
    }
    st, _ := status.FromError(err)
    if st.Code() != codes.InvalidArgument {
        t.Fatalf("expected InvalidArgument, got %v", st.Code())
    }
    // check stored order status is Canceled
    // first saved order will have ID 1
    stored, ok := db.GetStored(1)
    if !ok {
        t.Fatalf("expected order saved in db")
    }
    if stored.Status != "Canceled" {
        t.Fatalf("expected order status Canceled, got %s", stored.Status)
    }
}

func TestPlaceOrder_PaymentInternal_ReturnsInternalAndCanceled(t *testing.T) {
    db := newFakeDB()
    app := NewApplication(db, &fakePayment{returnErr: errors.New("network")})

    items := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 10.0, Quantity: 1}}
    order := domain.NewOrder(1, items)

    _, err := app.PlaceOrder(order)
    if err == nil {
        t.Fatalf("expected payment internal error")
    }
    st, _ := status.FromError(err)
    if st.Code() != codes.Internal {
        t.Fatalf("expected Internal, got %v", st.Code())
    }
    stored, ok := db.GetStored(1)
    if !ok {
        t.Fatalf("expected order saved in db")
    }
    if stored.Status != "Canceled" {
        t.Fatalf("expected order status Canceled, got %s", stored.Status)
    }
}

func TestPlaceOrder_PaymentSuccess_Paid(t *testing.T) {
    db := newFakeDB()
    app := NewApplication(db, &fakePayment{returnErr: nil})

    items := []domain.OrderItem{{ProductCode: "p1", UnitPrice: 10.0, Quantity: 1}}
    order := domain.NewOrder(1, items)

    res, err := app.PlaceOrder(order)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if res.Status != "Paid" {
        t.Fatalf("expected Paid status, got %s", res.Status)
    }
    stored, ok := db.GetStored(res.ID)
    if !ok {
        t.Fatalf("expected order stored in db")
    }
    if stored.Status != "Paid" {
        t.Fatalf("expected stored order status Paid, got %s", stored.Status)
    }
}
