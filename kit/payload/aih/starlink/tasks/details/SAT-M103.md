在 OrderQuery 中新增 findById(List<Order> orders, int id)，按输入顺序返回第一个匹配订单，未匹配返回 Optional.empty()。兼容 Java 8，补空列表、重复编号和未命中测试。
