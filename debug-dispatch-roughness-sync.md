# Debug Session: dispatch-roughness-sync
- **Status**: [OPEN]
- **Issue**: 检查生产加工单中的粗糙度字段是否从工艺流程成功导入。
- **Debug Server**: N/A
- **Log File**: N/A

## Reproduction Steps
1. 打开生产加工单或派工单相关页面。
2. 查看粗糙度字段是否有值。
3. 对照同工艺编码在工艺流程中的 `roughness` 数据，确认是否一致。

## Hypotheses & Verification
| ID | Hypothesis | Likelihood | Effort | Evidence |
|----|------------|------------|--------|----------|
| A | 工艺流程 `roughness` 已保存到 `process_parameters`，但生产加工单生成时未查询到 | High | Low | Rejected |
| B | 生产加工单生成时查询到了工艺参数，但步骤名或参数键不匹配，导致 `roughness` 映射失败 | High | Low | Rejected |
| C | 后端 DTO 已返回 `roughness`，但前端展示层没有正确读取 | Medium | Low | Rejected |
| D | 当前生产加工单是历史数据，生成时对应工艺流程尚未保存 `roughness` | Medium | Low | Confirmed |

## Log Evidence
- 最近 10 条派工单对应工艺编码查询结果中，`process_parameters` 的 `roughness` 均为空。
- 工艺编码 `GBFS85100`、`CS999` 的 `process_parameters` 明细中不存在 `param_name = roughness` 的有效值。
- 工艺编码 `CS999` 的 `process_param_values` 中存在 `param_field = roughness` 记录，但 `param_value` 全为空字符串。
- 后端 `DispatchOrderDTO` 与前端打印页均已支持 `roughness` 字段读取，说明展示链路不是根因。

## Verification Conclusion
- 最近生产加工单未能导入粗糙度，根因在源工艺数据本身没有有效 `roughness` 值，而不是派工单读取或前端展示链路丢失。
