## 1. 格式化与注册表

- [x] 1.1 `backend/utils/serial.go`：`BuildSerialNo(prefix, at, seq)` 唯一格式化实现
- [x] 1.2 `backend/services/serial.go`：`Entity` 常量、`RegisterSerial`（重复类型/重复前缀 panic）、`RegisteredEntities`
- [x] 1.3 `backend/services/serial.go`：`DayRange` 半开区间、`Next` 事务内算号、`NextOrRetry` 冲突重试一次、`isDuplicateKey`

## 2. 测试

- [x] 2.1 `serial_test.go`：格式与递增（0001→0002→0003）
- [x] 2.2 `serial_test.go`：跨日重置与 `DayRange` 24h 半开区间
- [x] 2.3 `serial_test.go`：未登记类型报错、`tx=nil` 报错
- [x] 2.4 `serial_test.go`：唯一索引冲突后重试拿到下一号
- [x] 2.5 `serial_test.go`：20 并发事务内取号不重号且号段连续

## 3. 验收

- [x] 3.1 `cd backend && go test ./services/ -run "Next|DayRange|DayBoundary" -count=1` 通过
- [x] 3.2 `make test` 全绿
- [x] 3.3 `make lint`（go vet）通过
