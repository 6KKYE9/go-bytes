# go-bytes

零依赖的字节容量 / 进制转换工具（纯 Go 标准库）。

## 功能

- `bytes`：把带单位的容量（B/KB/MB/GB/TB，以 1024 为进制）换算成全部标准单位。
- `base`：进制转换（bin / dec / hex）。

## 用法

```bash
# 容量换算
go run . bytes 1.5MB
go run . bytes 2GB

# 进制转换
go run . base 255 dec hex
go run . base 0xFF hex dec
```

## 示例输出

```
$ go run . bytes 1MB
B   = 1.048e+06
KB  = 1024
MB  = 1
GB  = 0.0009766
TB  = 9.537e-07
```
