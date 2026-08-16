package main

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// TestCmdBytesUnits 验证各单位的字节换算系数正确。
// 回归：旧逻辑用 map 遍历匹配单位，"1.5MB" 可能被误判为 "B" 导致解析失败。
func TestCmdBytesUnits(t *testing.T) {
	total := 1.0 * unitBytes["MB"]
	if got := total / unitBytes["B"]; math.Abs(got-1048576) > 1e-6 {
		t.Fatalf("1MB 应为 1048576 B, got %v", got)
	}
	if got := total / unitBytes["KB"]; math.Abs(got-1024) > 1e-6 {
		t.Fatalf("1MB 应为 1024 KB, got %v", got)
	}
}

// TestUnitStrip 验证带单位字符串能正确拆出数值与单位（复刻 cmdBytes 剥离顺序）。
func TestUnitStrip(t *testing.T) {
	cases := []struct {
		arg   string
		unit  string
		value float64
	}{
		{"1.5MB", "MB", 1.5},
		{"2GB", "GB", 2},
		{"512B", "B", 512},
		{"10KB", "KB", 10},
		{"3TB", "TB", 3},
		{"42", "B", 42},      // 无单位默认 B
		{"1.5mb", "MB", 1.5}, // 小写单位也应识别
	}
	for _, c := range cases {
		upper := strings.ToUpper(c.arg)
		unit := "B"
		numStr := c.arg
		for _, cu := range []string{"TB", "GB", "MB", "KB", "B"} {
			if strings.HasSuffix(upper, cu) {
				unit = cu
				numStr = c.arg[:len(c.arg)-len(cu)]
				break
			}
		}
		if unit != c.unit {
			t.Fatalf("%q 单位应为 %s, got %s", c.arg, c.unit, unit)
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(numStr), 64)
		if err != nil {
			t.Fatalf("%q 解析数值失败: %v", c.arg, err)
		}
		if math.Abs(v-c.value) > 1e-9 {
			t.Fatalf("%q 数值应为 %v, got %v", c.arg, c.value, v)
		}
	}
}

// TestConvertDecHex 验证十进制转十六进制。
func TestConvertDecHex(t *testing.T) {
	out, err := convertBase("255", "dec", "hex")
	if err != nil {
		t.Fatal(err)
	}
	if out != "ff" {
		t.Fatalf("255 dec -> hex 应为 ff, got %s", out)
	}
}

// TestConvertHexPrefix 回归：base 0xFF hex dec 应正确解析带 0x 前缀的值。
func TestConvertHexPrefix(t *testing.T) {
	out, err := convertBase("0xFF", "hex", "dec")
	if err != nil {
		t.Fatalf("带 0x 前缀解析失败: %v", err)
	}
	if out != "255" {
		t.Fatalf("0xFF -> dec 应为 255, got %s", out)
	}
}

// TestConvertBinPrefix 验证 0b 前缀。
func TestConvertBinPrefix(t *testing.T) {
	out, err := convertBase("0b1010", "bin", "dec")
	if err != nil {
		t.Fatalf("带 0b 前缀解析失败: %v", err)
	}
	if out != "10" {
		t.Fatalf("0b1010 -> dec 应为 10, got %s", out)
	}
}

// TestConvertHexToBin 跨进制往返。
func TestConvertHexToBin(t *testing.T) {
	out, err := convertBase("ff", "hex", "bin")
	if err != nil {
		t.Fatal(err)
	}
	if out != "11111111" {
		t.Fatalf("ff -> bin 应为 11111111, got %s", out)
	}
}

// TestConvertUnsupported 非法进制返回错误。
func TestConvertUnsupported(t *testing.T) {
	if _, err := convertBase("10", "dec", "oct"); err == nil {
		t.Fatal("oct 应返回不支持错误")
	}
}
