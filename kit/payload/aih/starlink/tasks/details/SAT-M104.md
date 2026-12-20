为 OrderQuery 添加 countByStatus(List<Order> orders)，返回 EnumMap<OrderStatus, Integer>。所有合法状态都要有计数，无记录时为 0。保持输入不变，覆盖空集合和重复状态。
