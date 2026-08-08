# go-bytes

又在终端里为个编码解码去开浏览器搜网页？别了，一行命令的事。

两个小功能：容量单位换算和进制转换。

```bash
# 容量换算（按 1024 进制）
go run . bytes 1.5MB
go run . bytes 2GB

# 进制转换
go run . base 255 dec hex
go run . base 0xFF hex dec
```

`bytes` 会把一个带单位的容量（B/KB/MB/GB/TB，大小写均可）展开成全部单位的数值；`base` 在 bin/dec/hex 之间互转，**支持 `0x` / `0b` 前缀**（如 `0xFF`、`0b1010`）。

```text
$ go run . bytes 1MB
B   = 1.048e+06
KB  = 1024
MB  = 1
GB  = 0.0009766
TB  = 9.537e-07
```
