// Package stream 提供 WebSocket 推流与 TLV 二进制帧编解码。
//
// 帧格式（小端字节序，详见 doc/stream.md）：
//
//	帧头 8B：  magic(2B "TL") + version(1B) + flags(1B) + payloadLen(4B)
//	TLV 条目： tag(2B) + flags(1B) + len(4B) + [padding] + value(len B)
//
// 对齐规则：flags 第 0 位为 1 表示 value 起始已按 4 字节对齐（相对帧首），
// 前端可直接用 Float32Array / Uint32Array 零拷贝视图化；未对齐条目保持紧凑，
// 由 DataView 按偏移读取。tag 0 固定保留给主题名（UTF-8 字符串）。
package stream

import (
	"encoding/binary"
	"math"
)

// 协议常量
const (
	Magic0   byte = 0x54 // 'T'
	Magic1   byte = 0x4C // 'L'
	Version  byte = 1
	FlagNone byte = 0

	// FlagAligned4 表示 value 起始按 4 字节对齐
	FlagAligned4 byte = 0x01

	// HeaderSize 帧头长度
	HeaderSize = 8
	// EntryHeaderSize TLV 条目头长度（tag 2B + flags 1B + len 4B）
	EntryHeaderSize = 7

	// TagTopic 保留 tag：主题名（UTF-8 字符串），用于一连接多主题分发
	TagTopic uint16 = 0
)

// 演示推流使用的业务 tag（前端 useTlvStream.ts 中有对应常量，需保持一致）
const (
	TagTimestamp  uint16 = 1 // uint64，纳秒时间戳
	TagFrameIndex uint16 = 2 // uint32，帧序号
	TagSamples    uint16 = 3 // float32[]，波形采样（4 字节对齐，零拷贝）
)

var le = binary.LittleEndian

// FrameBuilder 按顺序追加 TLV 条目，Build 时补写帧头。
type FrameBuilder struct {
	buf []byte
}

// NewFrameBuilder 创建构建器，预留帧头空间使条目偏移与最终帧内偏移一致。
func NewFrameBuilder() *FrameBuilder {
	return &FrameBuilder{buf: make([]byte, HeaderSize)}
}

// add 写入一个条目；align 为对齐字节数（0 表示紧凑不填充）。
func (b *FrameBuilder) add(tag uint16, flags byte, value []byte, align int) {
	offset := len(b.buf)
	var pad int
	if align > 0 {
		pad = (align - (offset+EntryHeaderSize)%align) % align
		flags |= FlagAligned4
	}

	hdr := make([]byte, EntryHeaderSize)
	le.PutUint16(hdr[0:], tag)
	hdr[2] = flags
	le.PutUint32(hdr[3:], uint32(len(value)))

	b.buf = append(b.buf, hdr...)
	b.buf = append(b.buf, make([]byte, pad)...)
	b.buf = append(b.buf, value...)
}

// Add 追加紧凑条目（不对齐）。
func (b *FrameBuilder) Add(tag uint16, value []byte) {
	b.add(tag, FlagNone, value, 0)
}

// AddAligned 追加 4 字节对齐条目，适合大块同类型数组，便于前端零拷贝视图化。
func (b *FrameBuilder) AddAligned(tag uint16, value []byte) {
	b.add(tag, FlagNone, value, 4)
}

// AddString 追加 UTF-8 字符串条目。
func (b *FrameBuilder) AddString(tag uint16, s string) {
	b.Add(tag, []byte(s))
}

// AddUint32 追加 uint32 条目。
func (b *FrameBuilder) AddUint32(tag uint16, v uint32) {
	var tmp [4]byte
	le.PutUint32(tmp[:], v)
	b.Add(tag, tmp[:])
}

// AddUint64 追加 uint64 条目。
func (b *FrameBuilder) AddUint64(tag uint16, v uint64) {
	var tmp [8]byte
	le.PutUint64(tmp[:], v)
	b.Add(tag, tmp[:])
}

// AddFloat32s 追加 float32 数组条目（4 字节对齐，前端可零拷贝读取）。
func (b *FrameBuilder) AddFloat32s(tag uint16, values []float32) {
	raw := make([]byte, len(values)*4)
	for i, v := range values {
		le.PutUint32(raw[i*4:], math.Float32bits(v))
	}
	b.AddAligned(tag, raw)
}

// Build 补写帧头并返回完整帧。
func (b *FrameBuilder) Build() []byte {
	b.buf[0] = Magic0
	b.buf[1] = Magic1
	b.buf[2] = Version
	b.buf[3] = FlagNone
	le.PutUint32(b.buf[4:], uint32(len(b.buf)-HeaderSize))
	return b.buf
}
