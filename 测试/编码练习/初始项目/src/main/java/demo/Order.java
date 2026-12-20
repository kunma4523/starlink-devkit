package demo;

public final class Order {
    private final int id;
    private final OrderStatus status;

    public Order(int id, OrderStatus status) {
        this.id = id;
        this.status = status;
    }

    public int id() { return id; }
    public OrderStatus status() { return status; }
}
