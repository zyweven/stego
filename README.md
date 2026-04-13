# Stego - LSB 图片隐写工具

将任意文件（压缩包、文档、二进制文件等）隐藏在 PNG 图片中，肉眼无法察觉差异。

## 功能特性

- **零依赖**：Go 编译为单个可执行文件，无需安装任何库
- **跨平台**：支持 macOS / Windows / Linux
- **无损隐写**：使用 LSB（最低有效位）算法，图片视觉质量不变
- **格式无关**：可隐藏任意类型文件（ZIP / RAR / EXE / TXT 等）
- **容量可选**：支持 1 LSB（更隐蔽）和 2 LSB（容量翻倍）模式

## 安装

### 方式一：直接使用编译好的文件

```bash
# macOS / Linux
chmod +x stego
./stego --help

# Windows
stego.exe --help
```

### 方式二：从源码编译

需要 Go 1.20+：

```bash
go build -o stego stego.go
```

### 跨平台编译

```bash
# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o stego-mac-amd64 stego.go

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o stego-mac-arm64 stego.go

# Windows
GOOS=windows GOARCH=amd64 go build -o stego.exe stego.go

# Linux
GOOS=linux GOARCH=amd64 go build -o stego-linux stego.go
```

## 使用方法

### 1. 查看图片容量

```bash
./stego capacity <图片>
```

示例：

```
$ ./stego capacity photo.png
图片路径 : photo.png
分辨率   : 1920 × 1080 px
LSB 位数 : 1
最大容量 : 777592 bytes (759.4 KB / 0.74 MB)
```

### 2. 隐藏文件

```bash
./stego hide <图片> <要隐藏的文件> <输出图片>
```

示例：

```bash
$ ./stego hide cover.png secrets.zip hidden.png
[+] 隐写成功！
    载荷大小 : 245632 bytes
    图片容量 : 777600 bytes
    使用率   : 31.6%
    输出图片 : hidden.png
```

可选参数：

- `--bits 1`：每个颜色通道使用 1 个最低位（默认，更隐蔽）
- `--bits 2`：每个颜色通道使用 2 个最低位（容量翻倍）

```bash
./stego hide cover.png large.zip output.png --bits 2
```

### 3. 提取文件

```bash
./stego extract <含隐写的图片> <输出文件>
```

示例：

```bash
$ ./stego extract hidden.png recovered.zip
[+] 提取成功！
    提取字节数 : 245632 bytes
    输出文件   : recovered.zip
```

## 容量计算

| 图片分辨率 | 1 LSB 模式 | 2 LSB 模式 |
|-----------|-----------|-----------|
| 640×480   | ~115 KB   | ~230 KB   |
| 1280×720  | ~345 KB   | ~690 KB   |
| 1920×1080 | ~777 KB   | ~1.5 MB   |
| 3840×2160 | ~3.1 MB   | ~6.2 MB   |
| 4000×3000 | ~4.5 MB   | ~9 MB     |

**计算公式**：

```
最大容量 = (宽 × 高 × 3通道 × LSB位数) / 8 - 8字节(头部)
```

## 技术原理

### LSB 隐写

将数据的每个比特嵌入到图片像素 RGB 通道的最低有效位中。

**示例**（1 LSB 模式）：

```
原始像素: R=11010010 G=10110101 B=01101100
嵌入数据: 1 0 1
修改后  : R=11010011 G=10110100 B=01101101
```

像素值仅变化 0~1，肉眼无法察觉差异。

### 数据格式

```
[4 字节魔数 "STEG"] [4 字节长度] [N 字节数据]
```

- 魔数：用于验证图片是否含有隐写数据
- 长度：大端序 uint32，指示数据体大小
- 数据：原始文件字节流

## 注意事项

1. **输入图片格式**：支持 PNG / JPEG / BMP 等，但输出强制为 PNG
2. **输出必须为 PNG**：JPEG 等有损压缩会破坏 LSB 数据
3. **容量限制**：隐藏文件大小不能超过图片容量
4. **隐写安全性**：
   - LSB 隐写可抵抗肉眼检测
   - 但可被专业隐写分析工具检测
   - 建议对敏感数据额外加密后再隐写
5. **提取时**：`--bits` 参数必须与隐藏时一致（默认 1）

## 完整示例

```bash
# 1. 查看图片能藏多少数据
./stego capacity photo.png

# 2. 创建要隐藏的压缩包
zip secrets.zip confidential.txt

# 3. 隐藏到图片
./stego hide photo.png secrets.zip hidden.png

# 4. 提取文件
./stego extract hidden.png recovered.zip

# 5. 解压查看
unzip recovered.zip
```

## 项目结构

```
stego/
├── stego.go        # Go 源码
├── stego           # 编译后的可执行文件（macOS）
├── stego.py        # Python 版本（需要 Pillow）
└── README.md       # 本文档
```

## Python 版本

如果你更喜欢 Python，可以使用 `stego.py`：

```bash
# 安装依赖
pip install Pillow

# 使用方法相同
python stego.py capacity cover.png
python stego.py hide cover.png secrets.zip output.png
python stego.py extract output.png recovered.zip
```

## 许可证

MIT License
