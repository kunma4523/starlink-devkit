修改 OrderQuery.list。状态为空时保留现有查询行为，按已有 OrderStatus.optional 解析，合法状态筛选并保序，非法值报错，不修改原列表。补回归用例。
