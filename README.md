# Parking Subscription Backend

停车场包月与临停管理后端，用于支持车辆入场、计费规则、月租车识别、临停缴费和车场运营统计。

## 项目定位

该项目服务于商场、写字楼和社区停车场，后续将支持：

- 月租车辆档案与续费管理
- 临停入场、出场、欠费与补缴处理
- 夜间优惠、阶梯收费、车牌识别对接
- 对接收费岗亭、物业后台和移动端

## 当前初始化范围

- 使用 Go 构建基础后端服务
- 建立 `cmd/server`、`internal/parking`、`internal/httpapi` 工程结构
- 实现停车费用预览的最小调用链
- 为后续接入停车记录、车道设备与支付模块做准备

## 当前调用关系

- `cmd/server/main.go` 启动服务
- `internal/httpapi/router.go` 暴露健康检查与费用预览接口
- `internal/parking/service.go` 根据计费规则计算应收金额

## 已初始化接口

- `GET /health`
- `POST /api/v1/parking/fee-preview`

## 下一阶段计划

- 增加车辆入场记录、出场放行、欠费补单
- 增加月租续费、发票、车牌白名单和黑名单管理
- 接入配置管理、数据库与自动化测试

## 本地启动

```bash
go run ./cmd/server
go test ./...
```
