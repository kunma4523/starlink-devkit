package demo;

import java.util.Locale;

public enum OrderStatus {
    PENDING, PAID, CLOSED;

    /** 将页面的状态参数转成领域值。未筛选时返回 null。 */
    public static OrderStatus optional(String text) {
        if (text == null || text.trim().isEmpty()) {
            return null;
        }
        return valueOf(text.trim().toUpperCase(Locale.ROOT));
    }
}
