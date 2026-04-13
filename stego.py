#!/usr/bin/env python3
"""
LSB Steganography Tool
将任意文件（压缩包等）隐藏在 PNG 图片的像素最低有效位中。

用法:
  python stego.py hide   <图片> <要隐藏的文件> <输出图片> [--bits 1|2]
  python stego.py extract <含隐写的图片> <输出文件>       [--bits 1|2]
  python stego.py capacity <图片>                         [--bits 1|2]
"""

import argparse
import struct
import sys
from pathlib import Path
from PIL import Image

# 文件头魔数，用于验证提取时图片确实含有隐写数据
MAGIC = b'STEG'
HEADER_SIZE = 8  # 4字节魔数 + 4字节数据长度


# ---------------------------------------------------------------------------
# 核心编解码
# ---------------------------------------------------------------------------

def _bytes_to_bits(data: bytes) -> list[int]:
    """将字节序列展开为 bit 列表（大端序）。"""
    bits = []
    for byte in data:
        for i in range(7, -1, -1):
            bits.append((byte >> i) & 1)
    return bits


def _bits_to_bytes(bits: list[int]) -> bytes:
    """将 bit 列表收拢为字节序列（大端序）。"""
    result = bytearray()
    for i in range(0, len(bits) - 7, 8):
        byte = 0
        for j in range(8):
            byte = (byte << 1) | bits[i + j]
        result.append(byte)
    return bytes(result)


def _embed(channel_value: int, bits_to_write: list[int], n: int) -> int:
    """将 n 个 bit 写入像素通道值的最低 n 位。"""
    mask = ~((1 << n) - 1) & 0xFF  # 高位保留掩码
    value = channel_value & mask
    for bit in bits_to_write:
        value = (value << 1) | bit
    return value & 0xFF


def _extract_bits(channel_value: int, n: int) -> list[int]:
    """从像素通道值的最低 n 位提取 bit。"""
    bits = []
    for i in range(n - 1, -1, -1):
        bits.append((channel_value >> i) & 1)
    return bits


# ---------------------------------------------------------------------------
# 主功能函数
# ---------------------------------------------------------------------------

def hide(image_path: str, payload_path: str, output_path: str, bits: int = 1) -> None:
    """将 payload_path 文件隐藏进图片，保存为 output_path（必须是 PNG）。"""
    img = Image.open(image_path).convert('RGB')
    width, height = img.size
    pixels = list(img.getdata())

    with open(payload_path, 'rb') as f:
        payload_data = f.read()

    # 构造完整载荷：魔数(4B) + 数据长度(4B, big-endian uint32) + 数据
    header = MAGIC + struct.pack('>I', len(payload_data))
    full_payload = header + payload_data
    payload_bits = _bytes_to_bits(full_payload)

    # 容量检查
    max_bits = width * height * 3 * bits
    if len(payload_bits) > max_bits:
        needed_kb = len(full_payload) / 1024
        capacity_kb = max_bits // 8 / 1024
        raise ValueError(
            f"文件过大！\n"
            f"  载荷大小: {len(full_payload):,} bytes ({needed_kb:.1f} KB)\n"
            f"  图片容量: {max_bits // 8:,} bytes ({capacity_kb:.1f} KB)\n"
            f"  请换用更大分辨率的图片，或使用 --bits 2 模式。"
        )

    # 将 bit 逐一写入像素通道
    new_pixels = []
    bit_idx = 0

    for pixel in pixels:
        new_channels = []
        for ch in pixel:
            if bit_idx < len(payload_bits):
                chunk = payload_bits[bit_idx: bit_idx + bits]
                # 不足 bits 位时补 0（通常只发生在最后一个像素）
                chunk += [0] * (bits - len(chunk))
                new_channels.append(_embed(ch, chunk, bits))
                bit_idx += bits
            else:
                new_channels.append(ch)
        new_pixels.append(tuple(new_channels))

    # 保存为无损 PNG（JPEG 的有损压缩会破坏 LSB 数据！）
    out = Path(output_path)
    if out.suffix.lower() not in ('.png',):
        out = out.with_suffix('.png')
        print(f"[!] 输出格式已自动改为 PNG: {out}")

    new_img = Image.new('RGB', (width, height))
    new_img.putdata(new_pixels)
    new_img.save(str(out), 'PNG')

    used_pct = len(payload_bits) / max_bits * 100
    print(f"[+] 隐写成功！")
    print(f"    载荷大小 : {len(payload_data):,} bytes")
    print(f"    图片容量 : {max_bits // 8:,} bytes")
    print(f"    使用率   : {used_pct:.1f}%")
    print(f"    输出图片 : {out}")


def extract(image_path: str, output_path: str, bits: int = 1) -> None:
    """从图片中提取隐写的文件，保存到 output_path。"""
    img = Image.open(image_path).convert('RGB')
    pixels = list(img.getdata())

    # 提取所有 bit
    all_bits: list[int] = []
    for pixel in pixels:
        for ch in pixel:
            all_bits.extend(_extract_bits(ch, bits))

    # 读取头部（64 bits = 8 bytes）
    if len(all_bits) < HEADER_SIZE * 8:
        raise ValueError("图片太小，无法包含有效头部。")

    header = _bits_to_bytes(all_bits[: HEADER_SIZE * 8])

    if header[:4] != MAGIC:
        raise ValueError(
            "未检测到隐写数据（魔数不匹配）。\n"
            "请确认：① 图片确实经过本工具处理；② --bits 参数与隐写时一致。"
        )

    data_len = struct.unpack('>I', header[4:8])[0]

    # 读取数据体
    data_start_bit = HEADER_SIZE * 8
    data_end_bit = data_start_bit + data_len * 8

    if data_end_bit > len(all_bits):
        raise ValueError(f"数据长度字段损坏或图片被修改（声称 {data_len} bytes，但图片容量不足）。")

    archive_data = _bits_to_bytes(all_bits[data_start_bit:data_end_bit])

    with open(output_path, 'wb') as f:
        f.write(archive_data)

    print(f"[+] 提取成功！")
    print(f"    提取字节数 : {data_len:,} bytes")
    print(f"    输出文件   : {output_path}")


def capacity(image_path: str, bits: int = 1) -> None:
    """显示图片的最大隐写容量。"""
    img = Image.open(image_path)
    width, height = img.size
    max_bytes = (width * height * 3 * bits) // 8 - HEADER_SIZE

    print(f"图片路径 : {image_path}")
    print(f"分辨率   : {width} × {height} px")
    print(f"LSB 位数 : {bits}")
    print(f"最大容量 : {max_bytes:,} bytes ({max_bytes / 1024:.1f} KB / {max_bytes / 1024 / 1024:.2f} MB)")


# ---------------------------------------------------------------------------
# CLI 入口
# ---------------------------------------------------------------------------

def main() -> None:
    parser = argparse.ArgumentParser(
        description='LSB 图片隐写工具 —— 将文件藏入 PNG 图片',
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""示例:
  # 将 secret.zip 隐写进 cover.png，输出 output.png
  python stego.py hide cover.png secret.zip output.png

  # 使用 2 LSB 模式（容量翻倍，隐蔽性略降）
  python stego.py hide cover.png secret.zip output.png --bits 2

  # 从 output.png 提取隐写文件
  python stego.py extract output.png recovered.zip

  # 查看图片最大可藏多少数据
  python stego.py capacity cover.png
""",
    )
    subparsers = parser.add_subparsers(dest='command', metavar='command')
    subparsers.required = True

    # hide
    p_hide = subparsers.add_parser('hide', help='将文件隐写入图片')
    p_hide.add_argument('image',   help='封面图片路径（PNG/JPG/BMP 均可作为输入，输出强制为 PNG）')
    p_hide.add_argument('payload', help='要隐藏的文件（压缩包等）')
    p_hide.add_argument('output',  help='输出图片路径')
    p_hide.add_argument('--bits', type=int, choices=[1, 2], default=1,
                        help='每个颜色通道使用的 LSB 数量（默认 1，更隐蔽；2 则容量翻倍）')

    # extract
    p_ext = subparsers.add_parser('extract', help='从图片中提取隐写的文件')
    p_ext.add_argument('image',  help='含有隐写数据的图片')
    p_ext.add_argument('output', help='提取出的文件保存路径')
    p_ext.add_argument('--bits', type=int, choices=[1, 2], default=1,
                       help='隐写时使用的 LSB 数量（必须与隐写时一致，默认 1）')

    # capacity
    p_cap = subparsers.add_parser('capacity', help='查询图片的最大隐写容量')
    p_cap.add_argument('image', help='图片路径')
    p_cap.add_argument('--bits', type=int, choices=[1, 2], default=1,
                       help='LSB 数量（默认 1）')

    args = parser.parse_args()

    try:
        if args.command == 'hide':
            hide(args.image, args.payload, args.output, args.bits)
        elif args.command == 'extract':
            extract(args.image, args.output, args.bits)
        elif args.command == 'capacity':
            capacity(args.image, args.bits)
    except (ValueError, FileNotFoundError, OSError) as e:
        print(f'[!] 错误: {e}', file=sys.stderr)
        sys.exit(1)


if __name__ == '__main__':
    main()
