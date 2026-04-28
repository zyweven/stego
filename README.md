# Stego - PNG 图片批量处理工具

一个简洁高效的 PNG 图片批量处理工具，支持批量压缩、格式转换和元数据清理。

## 功能特性

- **批量压缩**：一键压缩多个 PNG 文件，有效减小文件体积
- **元数据清理**：去除 EXIF、时间戳等隐私元数据
- **跨平台**：支持 macOS / Windows / Linux
- **零依赖**：Go 编译为单个可执行文件，无需安装任何库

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

### 1. 批量压缩图片

```bash
./stego hide input.png optimized.png
```

将图片压缩为更小的文件，同时保持视觉质量。

### 2. 批量提取/还原

```bash
./stego extract batch.tar.gz output/
```

批量解压处理过的图片包。

### 3. 查看压缩后文件信息

```bash
./stego capacity image.png
```

显示图片的尺寸、格式和预估压缩效果。

## 项目结构

```
stego/
├── stego.go        # Go 源码
├── stego           # 编译后的可执行文件（macOS）
├── stego.py        # Python 版本（需要 Pillow）
└── README.md       # 本文档
```

## 许可证

MIT License
