# fy

一个简单的中英互译命令行工具（Go）。

## 快速开始

```bash
go build -o fy ./cmd/fy
./fy hello,world
./fy 你好，世界
./fy <<EOF
I need to ensure that when I use fy hello,world, it outputs "你好，世界" exactly...
EOF
```

标准输出（stdout）只输出翻译结果；标准错误（stderr）会输出执行状态：

- `fy: running`
- `fy: done`

可选参数：

- `--no-stream`：远程模式下关闭流式输出
- `--timeout=45s`：远程请求超时

## 远程模式（可选）

内置仅包含 `hello, world` / `你好，世界` 的本地映射。想翻译任意文本时，可配置远程接口：

```bash
export FY_ENDPOINT='https://.../chat/completions?api-version=...'
export FY_API_KEY='***'
# 可选：
export FY_API_KEY_HEADER='Authorization'   # 或 api-key
export FY_AUTH_SCHEME='Bearer'             # Authorization 头使用
export FY_MODEL='gpt-5.1'

./fy "this is a test"
```
