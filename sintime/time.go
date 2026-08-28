package sintime

import (
	"fmt"
	"time"
)

// ==================== 日期时间工具函数 ====================

// CurrentDate 获取当前日期字符串
//
// 返回值:
//   - string: 当前日期，格式为 "2006-01-02"
//
// 说明:
//   - 使用 time.DateOnly 常量（Go 1.20+）格式化日期
//   - 返回本地时区的当前日期
//   - 常用于日志记录、文件命名、日期分组等场景
//
// 使用场景:
//   - 日志文件按日期命名: log-2024-01-15.txt
//   - 数据按日期分组存储: diary["2024-01-15"]
//   - 日期作为缓存键: cache["2024-01-15"]
//
// 示例:
//
//	date := common.CurrentDate()  // 返回如 "2024-01-15"
func CurrentDate() string {
	return time.Now().Format(time.DateOnly)
}

// CurrentDateTime 获取当前日期时间字符串
//
// 返回值:
//   - string: 当前日期时间，格式为 "2006-01-02 15:04:05"
//
// 说明:
//   - 使用 time.DateTime 常量（Go 1.20+）格式化日期时间
//   - 返回本地时区的当前日期时间
//   - 常用于日志记录、消息标题等需要完整时间的场景
//
// 使用场景:
//   - 日志时间戳: [2024-01-15 09:30:00]
//   - 邮件标题: 分析报告 2024-01-15 09:30:00
//   - 数据记录时间: 创建时间、更新时间
//
// 示例:
//
//	datetime := common.CurrentDateTime()  // 返回如 "2024-01-15 09:30:00"
func CurrentDateTime() string {
	return time.Now().Format(time.DateTime)
}

// CurrentTime 获取当前时间字符串
//
// 返回值:
//   - string: 当前时间，格式为 "15:04:05"
//
// 说明:
//   - 只返回时分秒，不包含日期
//   - 返回本地时区的当前时间
//   - 常用于只需要时间的场景
//
// 使用场景:
//   - 日志时间戳: [09:30:00]
//   - 定时任务显示: 下次执行时间 09:30:00
//   - 时间间隔显示: 09:30:00 - 10:00:00
//
// 示例:
//
//	t := common.CurrentTime()  // 返回如 "09:30:00"
func CurrentTime() string {
	return time.Now().Format(time.TimeOnly)
}

// FormatDate 格式化指定时间为日期字符串
//
// 参数:
//   - t: 要格式化的时间
//
// 返回值:
//   - string: 格式化后的日期，格式为 "2006-01-02"
//
// 说明:
//   - 将任意 time.Time 转换为日期字符串
//   - 使用 time.DateOnly 常量格式化
//
// 使用场景:
//   - 将时间戳转换为可读日期
//   - 统一不同时区的时间显示
//   - 日期比较和分组
//
// 示例:
//
//	t := time.Date(2024, 1, 15, 9, 30, 0, 0, time.Local)
//	date := common.FormatDate(t)  // 返回 "2024-01-15"
func FormatDate(t time.Time) string {
	return t.Format(time.DateOnly)
}

// FormatDateTime 格式化指定时间为日期时间字符串
//
// 参数:
//   - t: 要格式化的时间
//
// 返回值:
//   - string: 格式化后的日期时间，格式为 "2006-01-02 15:04:05"
//
// 说明:
//   - 将任意 time.Time 转换为完整的日期时间字符串
//   - 使用 time.DateTime 常量格式化
//
// 使用场景:
//   - 日志时间戳
//   - 消息标题
//   - 数据记录时间
//
// 示例:
//
//	t := time.Date(2024, 1, 15, 9, 30, 0, 0, time.Local)
//	datetime := common.FormatDateTime(t)  // 返回 "2024-01-15 09:30:00"
func FormatDateTime(t time.Time) string {
	return t.Format(time.DateTime)
}

// FormatTime 格式化指定时间为时间字符串
//
// 参数:
//   - t: 要格式化的时间
//
// 返回值:
//   - string: 格式化后的时间，格式为 "15:04:05"
//
// 说明:
//   - 只返回时分秒，不包含日期
//   - 适用于只需要时间的场景
//
// 使用场景:
//   - 显示执行时间
//   - 定时任务时间显示
//   - 时间间隔显示
//
// 示例:
//
//	t := time.Date(2024, 1, 15, 9, 30, 0, 0, time.Local)
//	timestr := common.FormatTime(t)  // 返回 "09:30:00"
func FormatTime(t time.Time) string {
	return t.Format(time.TimeOnly)
}

// AddDays 在指定日期上增加天数
//
// 参数:
//   - t: 基准时间
//   - days: 要增加的天数（可为负数）
//
// 返回值:
//   - time.Time: 增加天数后的时间
//
// 说明:
//   - 正数表示未来日期，负数表示过去日期
//   - 自动处理月份和年份的进位/借位
//
// 使用场景:
//   - 计算截止日期
//   - 获取历史数据的时间范围
//   - 定时任务的下次执行时间
//
// 示例:
//
//	now := time.Now()
//	tomorrow := common.AddDays(now, 1)      // 明天
//	yesterday := common.AddDays(now, -1)     // 昨天
//	nextWeek := common.AddDays(now, 7)       // 7天后
func AddDays(t time.Time, days int) time.Time {
	return t.AddDate(0, 0, days)
}

// AddHours 在指定时间上增加小时数
//
// 参数:
//   - t: 基准时间
//   - hours: 要增加的小时数（可为负数）
//
// 返回值:
//   - time.Time: 增加小时数后的时间
//
// 说明:
//   - 正数表示未来时间，负数表示过去时间
//   - 自动处理日期的进位/借位
//
// 使用场景:
//   - 计算任务截止时间
//   - 转换时区
//   - 计算时间偏移
//
// 示例:
//
//	now := time.Now()
//	inTwoHours := common.AddHours(now, 2)    // 2小时后
//	twoHoursAgo := common.AddHours(now, -2)  // 2小时前
func AddHours(t time.Time, hours int) time.Time {
	return t.Add(time.Duration(hours) * time.Hour)
}

// IsSameDay 判断两个时间是否在同一天
//
// 参数:
//   - t1: 第一个时间
//   - t2: 第二个时间
//
// 返回值:
//   - bool: 如果两个时间在同一天返回 true，否则返回 false
//
// 说明:
//   - 比较年、月、日是否相同
//   - 忽略时分秒的差异
//
// 使用场景:
//   - 检查消息是否为今天发送
//   - 判断数据是否为同一天
//   - 日期去重
//
// 示例:
//
//	t1 := time.Date(2024, 1, 15, 9, 0, 0, 0, time.Local)
//	t2 := time.Date(2024, 1, 15, 23, 59, 59, 0, time.Local)
//	same := common.IsSameDay(t1, t2)  // 返回 true
func IsSameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// IsToday 判断给定时间是否为今天
//
// 参数:
//   - t: 要判断的时间
//
// 返回值:
//   - bool: 如果是今天返回 true，否则返回 false
//
// 说明:
//   - 将给定时间与当前时间比较
//   - 只比较日期，忽略时分秒
//
// 使用场景:
//   - 检查数据是否为今天的
//   - 判断任务是否在今天执行
//   - 过滤今天的记录
//
// 示例:
//
//	now := time.Now()
//	isToday := common.IsToday(now)  // 返回 true
func IsToday(t time.Time) bool {
	return IsSameDay(t, time.Now())
}

// DaysBetween 计算两个时间之间的天数差
//
// 参数:
//   - t1: 开始时间
//   - t2: 结束时间
//
// 返回值:
//   - int: 天数差（t2 - t1）
//
// 说明:
//   - 只计算完整的天数差
//   - t2 > t1 返回正数，t2 < t1 返回负数
//
// 使用场景:
//   - 计算数据的天数跨度
//   - 计算距离某个日期还有多少天
//   - 统计活跃天数
//
// 示例:
//
//	t1 := time.Date(2024, 1, 10, 0, 0, 0, 0, time.Local)
//	t2 := time.Date(2024, 1, 15, 0, 0, 0, 0, time.Local)
//	days := common.DaysBetween(t1, t2)  // 返回 5
func DaysBetween(t1, t2 time.Time) int {
	return int(t2.Sub(t1).Hours() / 24)
}

// GetUTCTime 获取UTC时间
//
// 参数:
//   - customTimeStr: 自定义时间字符串（格式 "2006-01-02 15:04:05"），为空时使用当前时间
//
// 返回值:
//   - time.Time: UTC时间
//   - error: 时间字符串解析失败时返回错误
//
// 说明:
//   - customTimeStr 为空时直接返回当前时刻的UTC时间
//   - 传入自定义时间时，按东八区（UTC+8）语义解析并转换为UTC（固定减8小时）
//   - 注意：不处理夏令时等复杂时区规则，适用于固定东八区场景
//
// 示例:
//
//	utc, err := common.GetUTCTime("")                        // 当前UTC时间
//	utc, err = common.GetUTCTime("2024-01-15 09:30:00")      // 2024-01-15 01:30:00 UTC
func GetUTCTime(customTimeStr string) (time.Time, error) {
	if customTimeStr == "" {
		// 使用当前时间
		return time.Now().UTC(), nil
	}

	// 解析自定义时间
	customTime, err := time.Parse(time.DateTime, customTimeStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("时间解析失败: %v", err)
	}

	// 转换为UTC时间（东八区转UTC）
	return customTime.Add(-8 * time.Hour), nil
}

// CurrentPeriodKey 获取当前12小时周期key
//
// 返回值:
//   - string: 当前周期key，格式为 "2006-01-02-00" 或 "2006-01-02-12"
//
// 说明:
//   - 将一天分为两个12小时周期：
//     - 00:00-11:59 周期key为 "2006-01-02-00"
//     - 12:00-23:59 周期key为 "2006-01-02-12"
//   - 返回本地时区的当前周期
//
// 使用场景:
//   - 每12小时去重一次
//   - 按半天分组数据
//   - 半天周期的缓存键
//
// 示例:
//
//   // 早上 09:30 返回 "2024-01-15-00"
//   // 下午 15:30 返回 "2024-01-15-12"
//   periodKey := common.CurrentPeriodKey()
func CurrentPeriodKey() string {
	now := time.Now()
	hour := now.Hour()
	period := "00"
	if hour >= 12 {
		period = "12"
	}
	return now.Format("2006-01-02") + "-" + period
}
