# Debug Session: production-schedule-quantity

Status: [OPEN]

## Bug
生产排程计划中，具体计划数量录入后会自己乱跳，保存后数字发生变化。

## Hypotheses
1. 输入框 `v-model` 绑定的行/列 key 不稳定，表格重渲染后值写到了错误日期或班次。
2. 数字输入组件触发了格式化/默认值逻辑，把空值、小数或字符串转换成了其他数字。
3. 保存前组装 payload 时按日期/班次索引错位，导致提交数字与界面数字不一致。
4. 保存接口返回后前端重新拉取/合并数据时覆盖了用户刚录入的数量。
5. 多行共用了同一个对象引用，修改一个具体计划数量时影响了其他单元格。

## Evidence
Pending.

## Changes
Pending instrumentation.
