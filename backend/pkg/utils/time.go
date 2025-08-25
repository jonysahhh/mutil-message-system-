package utils

import (
	"fmt"
	"time"
)

// TimeFormat 常用时间格式
const (
	DateTimeFormat = "2006-01-02 15:04:05"
	DateFormat     = "2006-01-02"
	TimeFormat     = "15:04:05"
	RFC3339Format  = time.RFC3339
	UnixFormat     = "1136239445"
)

// Now 获取当前时间
func Now() time.Time {
	return time.Now()
}

// NowUnix 获取当前Unix时间戳
func NowUnix() int64 {
	return time.Now().Unix()
}

// NowUnixMilli 获取当前毫秒时间戳
func NowUnixMilli() int64 {
	return time.Now().UnixMilli()
}

// FormatTime 格式化时间
func FormatTime(t time.Time, layout string) string {
	return t.Format(layout)
}

// FormatNow 格式化当前时间
func FormatNow(layout string) string {
	return time.Now().Format(layout)
}

// ParseTime 解析时间字符串
func ParseTime(layout, value string) (time.Time, error) {
	return time.Parse(layout, value)
}

// ParseTimeInLocation 在指定时区解析时间
func ParseTimeInLocation(layout, value string, loc *time.Location) (time.Time, error) {
	return time.ParseInLocation(layout, value, loc)
}

// UnixToTime Unix时间戳转时间
func UnixToTime(unix int64) time.Time {
	return time.Unix(unix, 0)
}

// UnixMilliToTime 毫秒时间戳转时间
func UnixMilliToTime(unixMilli int64) time.Time {
	return time.UnixMilli(unixMilli)
}

// TimeToUnix 时间转Unix时间戳
func TimeToUnix(t time.Time) int64 {
	return t.Unix()
}

// TimeToUnixMilli 时间转毫秒时间戳
func TimeToUnixMilli(t time.Time) int64 {
	return t.UnixMilli()
}

// IsToday 检查是否为今天
func IsToday(t time.Time) bool {
	now := time.Now()
	return t.Year() == now.Year() && t.YearDay() == now.YearDay()
}

// IsYesterday 检查是否为昨天
func IsYesterday(t time.Time) bool {
	yesterday := time.Now().AddDate(0, 0, -1)
	return t.Year() == yesterday.Year() && t.YearDay() == yesterday.YearDay()
}

// IsTomorrow 检查是否为明天
func IsTomorrow(t time.Time) bool {
	tomorrow := time.Now().AddDate(0, 0, 1)
	return t.Year() == tomorrow.Year() && t.YearDay() == tomorrow.YearDay()
}

// IsThisWeek 检查是否为本周
func IsThisWeek(t time.Time) bool {
	now := time.Now()
	_, week1 := t.ISOWeek()
	_, week2 := now.ISOWeek()
	return t.Year() == now.Year() && week1 == week2
}

// IsThisMonth 检查是否为本月
func IsThisMonth(t time.Time) bool {
	now := time.Now()
	return t.Year() == now.Year() && t.Month() == now.Month()
}

// IsThisYear 检查是否为今年
func IsThisYear(t time.Time) bool {
	return t.Year() == time.Now().Year()
}

// StartOfDay 获取一天的开始时间
func StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// EndOfDay 获取一天的结束时间
func EndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

// StartOfWeek 获取一周的开始时间（周一）
func StartOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7 // 周日为7
	}
	return StartOfDay(t.AddDate(0, 0, 1-weekday))
}

// EndOfWeek 获取一周的结束时间（周日）
func EndOfWeek(t time.Time) time.Time {
	return EndOfDay(StartOfWeek(t).AddDate(0, 0, 6))
}

// StartOfMonth 获取一月的开始时间
func StartOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// EndOfMonth 获取一月的结束时间
func EndOfMonth(t time.Time) time.Time {
	return EndOfDay(StartOfMonth(t).AddDate(0, 1, -1))
}

// StartOfYear 获取一年的开始时间
func StartOfYear(t time.Time) time.Time {
	return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
}

// EndOfYear 获取一年的结束时间
func EndOfYear(t time.Time) time.Time {
	return EndOfDay(time.Date(t.Year(), 12, 31, 0, 0, 0, 0, t.Location()))
}

// AddDays 添加天数
func AddDays(t time.Time, days int) time.Time {
	return t.AddDate(0, 0, days)
}

// AddWeeks 添加周数
func AddWeeks(t time.Time, weeks int) time.Time {
	return t.AddDate(0, 0, weeks*7)
}

// AddMonths 添加月数
func AddMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}

// AddYears 添加年数
func AddYears(t time.Time, years int) time.Time {
	return t.AddDate(years, 0, 0)
}

// DiffDays 计算两个时间相差的天数
func DiffDays(t1, t2 time.Time) int {
	if t1.After(t2) {
		t1, t2 = t2, t1
	}
	return int(t2.Sub(t1).Hours() / 24)
}

// DiffHours 计算两个时间相差的小时数
func DiffHours(t1, t2 time.Time) int {
	if t1.After(t2) {
		t1, t2 = t2, t1
	}
	return int(t2.Sub(t1).Hours())
}

// DiffMinutes 计算两个时间相差的分钟数
func DiffMinutes(t1, t2 time.Time) int {
	if t1.After(t2) {
		t1, t2 = t2, t1
	}
	return int(t2.Sub(t1).Minutes())
}

// DiffSeconds 计算两个时间相差的秒数
func DiffSeconds(t1, t2 time.Time) int {
	if t1.After(t2) {
		t1, t2 = t2, t1
	}
	return int(t2.Sub(t1).Seconds())
}

// Age 计算年龄
func Age(birthDate time.Time) int {
	now := time.Now()
	age := now.Year() - birthDate.Year()
	
	// 如果还没到生日，年龄减1
	if now.Month() < birthDate.Month() || 
		(now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		age--
	}
	
	return age
}

// IsLeapYear 检查是否为闰年
func IsLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// DaysInMonth 获取指定月份的天数
func DaysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// WeekOfYear 获取一年中的第几周
func WeekOfYear(t time.Time) int {
	_, week := t.ISOWeek()
	return week
}

// DayOfYear 获取一年中的第几天
func DayOfYear(t time.Time) int {
	return t.YearDay()
}

// Quarter 获取季度
func Quarter(t time.Time) int {
	month := int(t.Month())
	return (month-1)/3 + 1
}

// StartOfQuarter 获取季度开始时间
func StartOfQuarter(t time.Time) time.Time {
	quarter := Quarter(t)
	month := time.Month((quarter-1)*3 + 1)
	return time.Date(t.Year(), month, 1, 0, 0, 0, 0, t.Location())
}

// EndOfQuarter 获取季度结束时间
func EndOfQuarter(t time.Time) time.Time {
	return EndOfMonth(StartOfQuarter(t).AddDate(0, 2, 0))
}

// FormatDuration 格式化时间间隔
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.0fs", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.0fm", d.Minutes())
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%.1fh", d.Hours())
	}
	return fmt.Sprintf("%.1fd", d.Hours()/24)
}

// HumanizeDuration 人性化时间间隔
func HumanizeDuration(d time.Duration) string {
	if d < time.Second {
		return "刚刚"
	}
	if d < time.Minute {
		return fmt.Sprintf("%.0f秒前", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.0f分钟前", d.Minutes())
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%.0f小时前", d.Hours())
	}
	if d < 30*24*time.Hour {
		return fmt.Sprintf("%.0f天前", d.Hours()/24)
	}
	if d < 365*24*time.Hour {
		return fmt.Sprintf("%.0f个月前", d.Hours()/(24*30))
	}
	return fmt.Sprintf("%.0f年前", d.Hours()/(24*365))
}

// TimeAgo 多久之前
func TimeAgo(t time.Time) string {
	return HumanizeDuration(time.Since(t))
}

// Sleep 休眠
func Sleep(d time.Duration) {
	time.Sleep(d)
}

// Timeout 超时执行
func Timeout(d time.Duration, fn func()) bool {
	done := make(chan bool, 1)
	go func() {
		fn()
		done <- true
	}()
	
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false
	}
}
