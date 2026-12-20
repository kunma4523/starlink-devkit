package demo;

import java.util.Arrays;
import java.util.List;

public final class OrderQueryTest {
    private static void expectIds(List<Order> actual, int... ids) {
        if (actual.size() != ids.length) {
            throw new AssertionError("size " + actual.size() + ", expected " + ids.length);
        }
        for (int i = 0; i < ids.length; i++) {
            if (actual.get(i).id() != ids[i]) {
                throw new AssertionError("unexpected id at index " + i);
            }
        }
    }

    public static void main(String[] args) {
        OrderQuery query = new OrderQuery();
        List<Order> data = Arrays.asList(new Order(9, OrderStatus.PAID),
                new Order(2, OrderStatus.PENDING), new Order(6, OrderStatus.PAID));
        expectIds(query.list(data, null), 9, 2, 6);
    }
}
