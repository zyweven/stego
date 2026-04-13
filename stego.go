// stego — LSB Steganography Tool
// 将任意文件隐藏在 PNG 图片中，提取时无需任何外部库。
//
// 用法:
//   stego hide      <图片> <文件> <输出>
//   stego extract   <图片> <输出文件>
//   stego capacity  <图片>
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
)

// ---------------------------------------------------------------------------
// 常量
// ---------------------------------------------------------------------------

const (
	magic      = "STEG" // 4 字节魔数，标记数据起点
	headerSize = 8      // 魔数(4) + 数据长度(4)
)

// ---------------------------------------------------------------------------
// 位操作
// ---------------------------------------------------------------------------

func getBit(b byte, i uint) int {
	return int((b >> (7 - i)) & 1)
}

func setBits(value byte, bits []int, n int) byte {
	mask := byte(0xFF) << n
	val := value & mask
	for i := 0; i < n && i < len(bits); i++ {
		if bits[i] == 1 {
			val |= 1 << i
		} else {
			val &^= 1 << i
		}
	}
	return val
}

// ---------------------------------------------------------------------------
// 工具函数
// ---------------------------------------------------------------------------

func bytesToBits(data []byte) []int {
	bits := make([]int, 0, len(data)*8)
	for _, b := range data {
		for i := 0; i < 8; i++ {
			bits = append(bits, getBit(b, uint(i)))
		}
	}
	return bits
}

func bitsToBytes(bits []int, length int) []byte {
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		for j := 0; j < 8; j++ {
			idx := i*8 + j
			if idx < len(bits) && bits[idx] == 1 {
				result[i] |= 1 << (7 - j)
			}
		}
	}
	return result
}

// ---------------------------------------------------------------------------
// 核心功能
// ---------------------------------------------------------------------------

func capacity(filename string, nBits int) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("打开图片失败: %w", err)
	}
	defer file.Close()

	cfg, err := png.DecodeConfig(file)
	if err != nil {
		return fmt.Errorf("解析图片失败: %w", err)
	}

	totalBits := cfg.Width * cfg.Height * 3 * nBits
	maxBytes := totalBits/8 - headerSize

	fmt.Printf("图片路径 : %s\n", filename)
	fmt.Printf("分辨率   : %d × %d px\n", cfg.Width, cfg.Height)
	fmt.Printf("LSB 位数 : %d\n", nBits)
	fmt.Printf("最大容量 : %d bytes (%.1f KB / %.2f MB)\n",
		maxBytes, float64(maxBytes)/1024, float64(maxBytes)/1024/1024)
	return nil
}

func hide(coverPath, payloadPath, outputPath string, nBits int) error {
	// 1. 读取封面图片
	coverFile, err := os.Open(coverPath)
	if err != nil {
		return fmt.Errorf("打开封面图片失败: %w", err)
	}
	defer coverFile.Close()

	img, err := png.Decode(coverFile)
	if err != nil {
		return fmt.Errorf("PNG 解码失败（图片必须是 PNG 格式）: %w", err)
	}

	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	// 2. 读取载荷文件
	payloadData, err := os.ReadFile(payloadPath)
	if err != nil {
		return fmt.Errorf("读取载荷文件失败: %w", err)
	}

	// 3. 构造完整载荷
	var buf bytes.Buffer
	buf.WriteString(magic)
	binary.Write(&buf, binary.BigEndian, uint32(len(payloadData)))
	buf.Write(payloadData)
	allBits := bytesToBits(buf.Bytes())

	// 4. 容量检查
	maxBits := width * height * 3 * nBits
	if len(allBits) > maxBits {
		return fmt.Errorf("文件过大！\n  载荷: %d bytes (%.1f KB)\n  容量: %d bytes (%.1f KB)\n请换用更大分辨率的图片或使用 --bits 2",
			len(payloadData), float64(len(payloadData))/1024,
			maxBits/8, float64(maxBits)/1024/8)
	}

	// 5. 编码：写入 RGBA 像素
	encoded := image.NewRGBA(bounds)
	if rgbaSrc, ok := img.(*image.RGBA); ok && rgbaSrc.Stride == encoded.Stride && rgbaSrc.Rect == bounds {
		copy(encoded.Pix, rgbaSrc.Pix)
	} else {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				encoded.Set(x, y, img.At(x, y))
			}
		}
	}

	bitIdx := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			idx := encoded.PixOffset(x, y)
			// R
			if bitIdx < len(allBits) {
				chunk := take(allBits, bitIdx, nBits)
				encoded.Pix[idx] = setBits(encoded.Pix[idx], chunk, nBits)
				bitIdx += nBits
			}
			// G
			if bitIdx < len(allBits) {
				chunk := take(allBits, bitIdx, nBits)
				encoded.Pix[idx+1] = setBits(encoded.Pix[idx+1], chunk, nBits)
				bitIdx += nBits
			}
			// B
			if bitIdx < len(allBits) {
				chunk := take(allBits, bitIdx, nBits)
				encoded.Pix[idx+2] = setBits(encoded.Pix[idx+2], chunk, nBits)
				bitIdx += nBits
			}
		}
	}

	// 6. 保存 PNG
	outPath := outputPath
	if !strings.HasSuffix(strings.ToLower(outPath), ".png") {
		outPath = outPath + ".png"
		fmt.Printf("[!] 输出格式已自动改为 PNG: %s\n", outPath)
	}

	outFile, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	if err := png.Encode(outFile, encoded); err != nil {
		return fmt.Errorf("PNG 编码失败: %w", err)
	}

	fmt.Printf("[+] 隐写成功！\n")
	fmt.Printf("    载荷大小 : %d bytes\n", len(payloadData))
	fmt.Printf("    图片容量 : %d bytes\n", maxBits/8)
	fmt.Printf("    使用率   : %.1f%%\n", float64(len(allBits))/float64(maxBits)*100)
	fmt.Printf("    输出图片 : %s\n", outPath)
	return nil
}

func extract(coverPath, outputPath string) error {
	coverFile, err := os.Open(coverPath)
	if err != nil {
		return fmt.Errorf("打开图片失败: %w", err)
	}
	defer coverFile.Close()

	img, err := png.Decode(coverFile)
	if err != nil {
		return fmt.Errorf("PNG 解码失败: %w", err)
	}

	bounds := img.Bounds()

	// 提取 bits（1 LSB）
	allBits := make([]int, 0, bounds.Dx()*bounds.Dy()*3)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			allBits = append(allBits, getBit(byte(r>>8), 7))
			allBits = append(allBits, getBit(byte(g>>8), 7))
			allBits = append(allBits, getBit(byte(b>>8), 7))
		}
	}

	if len(allBits) < headerSize*8 {
		return errors.New("图片太小，无法包含有效头部")
	}

	headerBytes := bitsToBytes(allBits[:headerSize*8], headerSize)
	if string(headerBytes[:4]) != magic {
		return errors.New("未检测到隐写数据（魔数不匹配）\n请确认图片确实经过本工具处理。")
	}

	dataLen := binary.BigEndian.Uint32(headerBytes[4:8])
	dataStart := headerSize * 8
	dataEnd := dataStart + int(dataLen)*8
	if dataEnd > len(allBits) {
		return fmt.Errorf("数据长度字段损坏（声称 %d bytes，但图片容量不足）", dataLen)
	}

	payloadBytes := bitsToBytes(allBits[dataStart:dataEnd], int(dataLen))

	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	if _, err := outFile.Write(payloadBytes); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	fmt.Printf("[+] 提取成功！\n")
	fmt.Printf("    提取字节数 : %d bytes\n", dataLen)
	fmt.Printf("    输出文件   : %s\n", outputPath)
	return nil
}

func take(allBits []int, start, n int) []int {
	if start >= len(allBits) {
		return nil
	}
	end := start + n
	if end > len(allBits) {
		end = len(allBits)
	}
	return allBits[start:end]
}

// ---------------------------------------------------------------------------
// CLI
// ---------------------------------------------------------------------------

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: stego <hide|extract|capacity> [参数]")
		fmt.Println("运行 'stego --help' 查看详细说明")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "hide":
		args := parseHide()
		if args.err != nil {
			fmt.Fprintf(os.Stderr, "[!] %v\n", args.err)
			os.Exit(1)
		}
		if err := hide(args.cover, args.payload, args.output, args.bits); err != nil {
			fmt.Fprintf(os.Stderr, "[!] %v\n", err)
			os.Exit(1)
		}
	case "extract":
		args := parseExtract()
		if args.err != nil {
			fmt.Fprintf(os.Stderr, "[!] %v\n", args.err)
			os.Exit(1)
		}
		if err := extract(args.cover, args.output); err != nil {
			fmt.Fprintf(os.Stderr, "[!] %v\n", err)
			os.Exit(1)
		}
	case "capacity":
		args := parseCapacity()
		if args.err != nil {
			fmt.Fprintf(os.Stderr, "[!] %v\n", args.err)
			os.Exit(1)
		}
		if err := capacity(args.cover, args.bits); err != nil {
			fmt.Fprintf(os.Stderr, "[!] %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", os.Args[1])
		os.Exit(1)
	}
}

type hideArgs struct {
	cover, payload, output string
	bits                   int
	err                    error
}

func parseHide() hideArgs {
	fs := flag.NewFlagSet("hide", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Println("用法: stego hide <图片> <文件> <输出> [--bits 1|2]")
		fmt.Println("示例: stego hide cover.png secrets.zip output.png")
	}
	bitsPtr := fs.Int("bits", 1, "每个颜色通道使用的 LSB 位数")
	fs.Parse(os.Args[2:])
	if fs.NArg() < 3 {
		fs.Usage()
		return hideArgs{err: errors.New("参数不足：需要 <图片> <文件> <输出>")}
	}
	return hideArgs{
		cover:   fs.Arg(0),
		payload: fs.Arg(1),
		output:  fs.Arg(2),
		bits:    *bitsPtr,
	}
}

type extractArgs struct {
	cover, output string
	err           error
}

func parseExtract() extractArgs {
	fs := flag.NewFlagSet("extract", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Println("用法: stego extract <图片> <输出文件>")
		fmt.Println("示例: stego extract output.png recovered.zip")
	}
	fs.Parse(os.Args[2:])
	if fs.NArg() < 2 {
		fs.Usage()
		return extractArgs{err: errors.New("参数不足：需要 <图片> <输出文件>")}
	}
	return extractArgs{cover: fs.Arg(0), output: fs.Arg(1)}
}

type capacityArgs struct {
	cover string
	bits  int
	err   error
}

func parseCapacity() capacityArgs {
	fs := flag.NewFlagSet("capacity", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Println("用法: stego capacity <图片> [--bits 1|2]")
		fmt.Println("示例: stego capacity cover.png")
	}
	bitsPtr := fs.Int("bits", 1, "LSB 位数")
	fs.Parse(os.Args[2:])
	if fs.NArg() < 1 {
		fs.Usage()
		return capacityArgs{err: errors.New("参数不足：需要 <图片>")}
	}
	return capacityArgs{cover: fs.Arg(0), bits: *bitsPtr}
}
