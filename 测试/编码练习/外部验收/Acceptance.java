package check;

import demo.Order;
import demo.OrderQuery;
import demo.OrderStatus;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;

public final class Acceptance {
    private static int failures;
    private static final OrderQuery QUERY = new OrderQuery();

    private static List<Order> seed() {
        return new ArrayList<>(Arrays.asList(new Order(8, OrderStatus.CLOSED),
                new Order(7, OrderStatus.PAID), new Order(1, OrderStatus.PENDING),
                new Order(3, OrderStatus.PAID)));
    }

    private static void ids(List<Order> result, int... expected) {
        if (result.size() != expected.length) throw new AssertionError();
        for (int i = 0; i < expected.length; i++) {
            if (result.get(i).id() != expected[i]) throw new AssertionError();
        }
    }

    private static void run(String name, Runnable test) {
        try {
            test.run();
            System.out.println("OK " + name);
        } catch (AssertionError | RuntimeException ex) {
            failures++;
            System.out.println("FAIL " + name);
        }
    }

    public static void main(String[] args) {
        run("absent", () -> ids(QUERY.list(seed(), null), 8, 7, 1, 3));
        run("blank", () -> {
            ids(QUERY.list(seed(), ""), 8, 7, 1, 3);
            ids(QUERY.list(seed(), "   "), 8, 7, 1, 3);
        });
        run("order", () -> ids(QUERY.list(seed(), "PAID"), 7, 3));
        run("normalize", () -> ids(QUERY.list(seed(), "  pAiD  "), 7, 3));
        run("other", () -> {
            ids(QUERY.list(seed(), "CLOSED"), 8);
            ids(QUERY.list(seed(), "pending"), 1);
        });
        run("empty", () -> {
            ids(QUERY.list(Collections.singletonList(seed().get(0)), "PENDING"));
            ids(QUERY.list(Collections.emptyList(), "CLOSED"));
        });
        run("invalid", () -> {
            try {
                QUERY.list(seed(), "wrong");
                throw new AssertionError();
            } catch (IllegalArgumentException expected) {
                // 非法值须显式失败。
            }
        });
        run("repeat", () -> {
            List<Order> input = seed();
            ids(QUERY.list(input, "CLOSED"), 8);
            ids(QUERY.list(input, "PENDING"), 1);
            ids(input, 8, 7, 1, 3);
        });
        if (failures > 0) System.exit(1);
    }
}
