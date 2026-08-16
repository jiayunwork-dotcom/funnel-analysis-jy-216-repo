# funnel-analysis 示例

分析电商用户行为事件，构建「有序转化漏斗」+ 可选的「次日留存」视图。
输入是 CSV，列为 `user_id, step[, day]`（可有表头 `user_id,step,day`）。

本目录 `events.csv` 含 7 个用户在 2 天内的行为。

## 漏斗分析

```bash
go run . -in example/events.csv -steps visit,add_cart,checkout,pay
```

预期（节选）：

```
STEP            USERS      %PREV     %FIRST
visit               7    100.0%    100.0%
add_cart            6     85.7%     85.7%
checkout            3     50.0%     42.9%
pay                 3    100.0%     42.9%
```

## 加次日留存

```bash
go run . -in example/events.csv -steps visit,add_cart,checkout,pay -retention
```

> 缺 `-in` / `-steps` 或文件不存在 → 受控报错（exit 1），不 panic。
> 漏斗按 `-steps` 给定顺序输出；数据中缺失的步骤计 0 人。
> 留存按 day 列的字典序取「下一个不同日期」作为次日，计算当日活跃用户在次日的返回比例。
