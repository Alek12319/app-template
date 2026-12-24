package stream

import (
	"encoding/binary"
	"math"
	"testing"
)

// TestFrameRoundTrip 验证帧结构：magic、长度、对齐规则。
func TestFrameRoundTrip(t *testing.T) {
	samples := []float32{1.5, -2.25, 3.75}

	b := NewFrameBuilder()
	b.AddString(TagTopic, "wave")
	b.AddUint64(TagTimestamp, 1234567890)
	b.AddUint32(TagFrameIndex, 42)
	b.AddFloat32s(TagSamples, samples)
	frame := b.Build()

	// 帧头
	if frame[0] != Magic0 || frame[1] != Magic1 || frame[2] != Version {
		t.Fatalf("帧头 magic/version 错误: % x", frame[:4])
	}
	payloadLen := binary.LittleEndian.Uint32(frame[4:])
	if int(payloadLen) != len(frame)-HeaderSize {
		t.Fatalf("payloadLen=%d，实际=%d", payloadLen, len(frame)-HeaderSize)
	}

	// 遍历 TLV 条目
	type entry struct {
		tag    uint16
		flags  byte
		offset int // value 起始偏移
		length int
	}
	var entries []entry
	offset := HeaderSize
	for offset < len(frame) {
		tag := binary.LittleEndian.Uint16(frame[offset:])
		flags := frame[offset+2]
		length := int(binary.LittleEndian.Uint32(frame[offset+3:]))
		offset += EntryHeaderSize
		if flags&FlagAligned4 != 0 {
			for offset%4 != 0 {
				offset++
			}
		}
		entries = append(entries, entry{tag, flags, offset, length})
		offset += length
	}
	if offset != len(frame) {
		t.Fatalf("遍历结束偏移 %d != 帧长 %d", offset, len(frame))
	}

	// 断言各条目
	find := func(tag uint16) entry {
		for _, e := range entries {
			if e.tag == tag {
				return e
			}
		}
		t.Fatalf("缺少 tag=%d 的条目", tag)
		return entry{}
	}

	if got := string(frame[find(TagTopic).offset : find(TagTopic).offset+find(TagTopic).length]); got != "wave" {
		t.Fatalf("topic=%q", got)
	}
	if got := binary.LittleEndian.Uint32(frame[find(TagFrameIndex).offset:]); got != 42 {
		t.Fatalf("frameIndex=%d", got)
	}

	// 关键：samples 条目必须 4 字节对齐，前端才能零拷贝视图化
	samplesEntry := find(TagSamples)
	if samplesEntry.flags&FlagAligned4 == 0 {
		t.Fatal("samples 条目缺少对齐标记")
	}
	if samplesEntry.offset%4 != 0 {
		t.Fatalf("samples 起始偏移 %d 不是 4 的倍数", samplesEntry.offset)
	}
	if samplesEntry.length != len(samples)*4 {
		t.Fatalf("samples 长度=%d", samplesEntry.length)
	}
	for i, want := range samples {
		got := binary.LittleEndian.Uint32(frame[samplesEntry.offset+i*4:])
		if got != math.Float32bits(want) {
			t.Fatalf("samples[%d] 解码错误", i)
		}
	}
}
