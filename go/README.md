# HOS-ARES Go 产品模块

阶段 0：只读 `doctor` 壳，输出符合 `contracts/cli-doctor-v1.schema.json`。默认入口仍是 Python 版本，本命令是并行 Go 迁移的最初可运行产物。

## 本地运行

在仓库根目录执行：

```bash
cd go
go test ./...
go run ./cmd/hos-ares doctor --json --corpus ../contracts/corpus
```

Windows 交叉构建（WSL/Linux）：

```bash
cd go
GOOS=windows GOARCH=amd64 go build -o ../out/hos-ares-go.exe ./cmd/hos-ares
```

然后在仓库根目录运行：

```powershell
.\out\hos-ares-go.exe doctor --json --corpus contracts/corpus
```

退出码：`0` 表示检查全绿，`1` 表示有失败项，`2` 表示命令行用法错误。JSON 字段完整对应冻结 schema；缺文件或非法 JSON 会失败关闭，不返回伪造通过。
