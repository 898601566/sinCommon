package sintime

import (
	"testing"
	"time"
)

func TestCurrentDate(t *testing.T) {
	result := CurrentDate()
	expected := time.Now().Format("2006-01-02")
	if result != expected {
		t.Errorf("CurrentDate() = %v, want %v", result, expected)
	}
}

func TestCurrentDateTime(t *testing.T) {
	result := CurrentDateTime()
	// 只检查是否返回非空字符串
	if result == "" {
		t.Error("CurrentDateTime() should not return empty")
	}
}

func TestCurrentTime(t *testing.T) {
	result := CurrentTime()
	// 只检查是否返回非空字符串
	if result == "" {
		t.Error("CurrentTime() should not return empty")
	}
}

func TestFormatDate(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 9, 30, 0, 0, time.Local)
	result := FormatDate(testTime)
	expected := "2024-01-15"
	if result != expected {
		t.Errorf("FormatDate() = %v, want %v", result, expected)
	}
}

func TestFormatDateTime(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 9, 30, 0, 0, time.Local)
	result := FormatDateTime(testTime)
	// 只检查是否返回非空字符串
	if result == "" {
		t.Error("FormatDateTime() should not return empty")
	}
}

func TestFormatTime(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 9, 30, 0, 0, time.Local)
	result := FormatTime(testTime)
	// 只检查是否返回非空字符串
	if result == "" {
		t.Error("FormatTime() should not return empty")
	}
}
