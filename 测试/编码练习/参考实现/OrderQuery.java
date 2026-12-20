package demo;

import java.util.ArrayList;
import java.util.List;

public final class OrderQuery {
    public List<Order> list(List<Order> orders, String status) {
        OrderStatus filter = OrderStatus.optional(status);
        if (filter == null) {
            return orders;
        }
        List<Order> matched = new ArrayList<>();
        for (Order order : orders) {
            if (order.status() == filter) {
                matched.add(order);
            }
        }
        return matched;
    }
}
